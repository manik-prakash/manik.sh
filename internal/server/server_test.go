package server

import (
	"io"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"charm.land/wish/v2/testsession"
	gossh "golang.org/x/crypto/ssh"
)

// streamReader continuously drains r on a single long-lived goroutine and
// makes chunks available via readFor. This avoids a subtle race where a
// short-lived read-goroutine that times out is left orphaned, still blocked
// on r.Read - if it later "wins" a subsequent Read() against a freshly
// spawned one, it silently steals bytes meant for that later read.
type streamReader struct {
	chunks chan []byte
}

func newStreamReader(r io.Reader) *streamReader {
	sr := &streamReader{chunks: make(chan []byte, 256)}
	go func() {
		buf := make([]byte, 64*1024)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				chunk := make([]byte, n)
				copy(chunk, buf[:n])
				sr.chunks <- chunk
			}
			if err != nil {
				close(sr.chunks)
				return
			}
		}
	}()
	return sr
}

// readFor collects whatever chunks arrive within d.
func (sr *streamReader) readFor(d time.Duration) []byte {
	got := make([]byte, 0, 4096)
	deadline := time.After(d)
	for {
		select {
		case chunk, ok := <-sr.chunks:
			if !ok {
				return got
			}
			got = append(got, chunk...)
		case <-deadline:
			return got
		}
	}
}

func TestSSHSessionRendersVisibleContent(t *testing.T) {
	cfg := Config{
		HostKeyPath:    filepath.Join(t.TempDir(), "id_ed25519"),
		IdleTimeout:    time.Minute,
		MaxTimeout:     time.Minute,
		Banner:         "",
		GitHubUsername: "manik-prakash",
	}
	srv, err := New(cfg)
	if err != nil {
		t.Fatalf("failed to build server: %v", err)
	}

	sess := testsession.New(t, srv, &gossh.ClientConfig{
		User:            "visitor",
		Auth:            nil,                           // no auth methods offered - relies on the server's NoClientAuth
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), //nolint:gosec
	})

	// A real visitor's terminal always has a real, non-zero size.
	if err := sess.RequestPty("xterm-256color", 30, 100, gossh.TerminalModes{}); err != nil {
		t.Fatalf("RequestPty failed: %v", err)
	}

	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe failed: %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell failed: %v", err)
	}

	sr := newStreamReader(stdout)
	out := string(sr.readFor(2 * time.Second))

	// The very first frame rendered is the boot sequence's first line. If
	// the TUI never draws anything (e.g. because the terminal's real size
	// was never communicated to the bubbletea Program), none of this text
	// will ever reach the wire, no matter how long we wait.
	if !strings.Contains(out, "Establishing session") &&
		!strings.Contains(out, "Manik Prakash") &&
		!strings.Contains(out, "About") {
		t.Fatalf("expected the SSH session to render visible TUI content within 2s, got %d raw bytes: %q", len(out), out)
	}
}

// newTestSession opens a fresh no-auth SSH session against a fresh server
// instance and requests a realistically-sized PTY, matching what any real
// visitor's terminal provides.
func newTestSession(t *testing.T) *gossh.Session {
	t.Helper()
	cfg := Config{
		HostKeyPath:    filepath.Join(t.TempDir(), "id_ed25519"),
		IdleTimeout:    time.Minute,
		MaxTimeout:     time.Minute,
		GitHubUsername: "manik-prakash",
	}
	srv, err := New(cfg)
	if err != nil {
		t.Fatalf("failed to build server: %v", err)
	}
	sess := testsession.New(t, srv, &gossh.ClientConfig{
		User:            "visitor",
		Auth:            nil,
		HostKeyCallback: gossh.InsecureIgnoreHostKey(), //nolint:gosec
	})
	if err := sess.RequestPty("xterm-256color", 30, 100, gossh.TerminalModes{}); err != nil {
		t.Fatalf("RequestPty failed: %v", err)
	}
	return sess
}

// TestLoneEnterOnEmptyPaletteClosesIt isolates whether a raw Enter byte
// (0x0D) is recognized as the Enter key at all, independent of anything
// about typing text first. An empty command palette closes on Enter
// (parseCommand("") -> actionNone -> Close()), which re-shows the big
// "MANIK PRAKASH" banner - an easy, unambiguous signal to check for.
func TestLoneEnterOnEmptyPaletteClosesIt(t *testing.T) {
	sess := newTestSession(t)
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe failed: %v", err)
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe failed: %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell failed: %v", err)
	}
	sr := newStreamReader(stdout)

	time.Sleep(200 * time.Millisecond)
	if _, err := io.WriteString(stdin, "/"); err != nil {
		t.Fatalf("write '/' failed: %v", err)
	}
	time.Sleep(100 * time.Millisecond)
	if _, err := io.WriteString(stdin, "\r"); err != nil {
		t.Fatalf("write '\\r' failed: %v", err)
	}

	out := string(sr.readFor(2 * time.Second))

	if !strings.Contains(out, "MANIK PRAKASH") {
		t.Fatalf("expected the banner ('MANIK PRAKASH') to reappear after Enter closes an empty palette, got %d raw bytes: %q", len(out), out)
	}
}

// TestEnterAfterOneCharacter checks whether Enter still works after typing
// just a single character first, to narrow down whether any preceding
// keystroke breaks Enter, or only specific ones / a certain amount of text.
func TestEnterAfterOneCharacter(t *testing.T) {
	sess := newTestSession(t)
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe failed: %v", err)
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe failed: %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell failed: %v", err)
	}
	sr := newStreamReader(stdout)

	time.Sleep(200 * time.Millisecond)
	for _, r := range "/t" {
		if _, err := io.WriteString(stdin, string(r)); err != nil {
			t.Fatalf("write failed: %v", err)
		}
		time.Sleep(30 * time.Millisecond)
	}
	_ = sr.readFor(300 * time.Millisecond)

	if _, err := io.WriteString(stdin, "\r"); err != nil {
		t.Fatalf("write '\\r' failed: %v", err)
	}
	afterEnter := string(sr.readFor(2 * time.Second))
	t.Logf("after Enter (following '/t'): %d bytes: %q", len(afterEnter), afterEnter)

	if !strings.Contains(afterEnter, "command not found") {
		t.Fatalf("expected the 'command not found' feedback to actually render after Enter, got %d bytes: %q", len(afterEnter), afterEnter)
	}
}

// TestSSHThemeListCommandEndToEnd reproduces the exact user report: typing
// "/theme list" right after connecting appears to do nothing.
func TestSSHThemeListCommandEndToEnd(t *testing.T) {
	sess := newTestSession(t)
	stdin, err := sess.StdinPipe()
	if err != nil {
		t.Fatalf("StdinPipe failed: %v", err)
	}
	stdout, err := sess.StdoutPipe()
	if err != nil {
		t.Fatalf("StdoutPipe failed: %v", err)
	}
	if err := sess.Shell(); err != nil {
		t.Fatalf("Shell failed: %v", err)
	}
	sr := newStreamReader(stdout)

	// Give the boot sequence a moment to start, exactly like a real user
	// would before typing, then type "/theme list" one character at a time
	// with small delays, like real human typing.
	time.Sleep(200 * time.Millisecond)
	for _, r := range "/theme list" {
		if _, err := io.WriteString(stdin, string(r)); err != nil {
			t.Fatalf("write to stdin failed: %v", err)
		}
		time.Sleep(30 * time.Millisecond)
	}

	beforeEnter := string(sr.readFor(500 * time.Millisecond))
	t.Logf("before Enter: %d bytes: %q", len(beforeEnter), beforeEnter)

	if _, err := io.WriteString(stdin, "\r"); err != nil {
		t.Fatalf("write '\\r' failed: %v", err)
	}
	afterEnter := string(sr.readFor(2 * time.Second))
	t.Logf("after Enter: %d bytes: %q", len(afterEnter), afterEnter)

	if len(afterEnter) == 0 {
		t.Fatalf("Enter produced zero bytes of new output after typing '/theme list' - the keypress had no effect at all")
	}
	if !strings.Contains(afterEnter, "available themes") {
		t.Fatalf("expected 'available themes' feedback after Enter, got: %q", afterEnter)
	}
}
