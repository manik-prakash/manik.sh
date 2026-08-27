// Package server wires up the SSH server that serves the portfolio TUI.
package server

import (
	"net"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"
	"charm.land/wish/v2"
	"charm.land/wish/v2/activeterm"
	"charm.land/wish/v2/bubbletea"
	"charm.land/wish/v2/logging"
	"charm.land/wish/v2/ratelimiter"
	"golang.org/x/time/rate"

	"github.com/manik-prakash/sshManik/internal/github"
	"github.com/manik-prakash/sshManik/internal/ui"
)

// Config controls how the SSH server binds and behaves.
type Config struct {
	Host        string
	Port        string
	HostKeyPath string
	IdleTimeout time.Duration
	MaxTimeout  time.Duration
	Banner      string

	GitHubToken    string
	GitHubUsername string
}

// goodbyeMiddleware prints a short on-brand line to the session right after
// the TUI exits (alt-screen already torn down) but before the SSH channel
// closes — placed directly around bubbletea's middleware in the stack so it
// runs immediately after program.Run() returns.
func goodbyeMiddleware() wish.Middleware {
	return func(next ssh.Handler) ssh.Handler {
		return func(sess ssh.Session) {
			next(sess)
			wish.Println(sess, "Thanks for stopping by — reach me at manikprakash74@gmail.com.")
		}
	}
}

// New builds the wish SSH server. Not calling WithPasswordAuth/WithPublicKeyAuth
// leaves both handlers nil, which makes charm.land/ssh set NoClientAuth=true —
// visitors connect with zero prompts, no keypair required.
func New(cfg Config) (*ssh.Server, error) {
	// One shared client for the whole server: its cache is keyed by nothing
	// but time, so every session benefits from the same cached fetch.
	gh := github.NewClient(cfg.GitHubToken)

	teaHandler := func(sess ssh.Session) (tea.Model, []tea.ProgramOption) {
		pty, _, ok := sess.Pty()
		width, height := 80, 24
		if ok {
			width, height = pty.Window.Width, pty.Window.Height
		}
		m := ui.NewRootModel(width, height, gh, cfg.GitHubUsername)
		return m, nil
	}

	limiter := ratelimiter.NewRateLimiter(rate.Every(time.Second), 5, 1024)

	return wish.NewServer(
		wish.WithAddress(net.JoinHostPort(cfg.Host, cfg.Port)),
		wish.WithHostKeyPath(cfg.HostKeyPath),
		wish.WithBanner(cfg.Banner),
		wish.WithIdleTimeout(cfg.IdleTimeout),
		wish.WithMaxTimeout(cfg.MaxTimeout),
		wish.WithMiddleware(
			// Composed first-to-last, executed last-to-first: ratelimiter runs
			// outermost (first), bubbletea runs innermost (last, closest to the app).
			// goodbyeMiddleware sits directly around bubbletea so it runs right
			// after the TUI program exits, before the SSH channel closes.
			bubbletea.Middleware(teaHandler),
			goodbyeMiddleware(),
			activeterm.Middleware(),
			logging.Middleware(),
			ratelimiter.Middleware(limiter),
		),
	)
}
