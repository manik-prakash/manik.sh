// Command portfolio serves Manik Prakash's terminal portfolio over SSH.
package main

import (
	"context"
	"errors"
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/ssh"

	"github.com/manik-prakash/manik.sh/internal/github"
	"github.com/manik-prakash/manik.sh/internal/server"
	"github.com/manik-prakash/manik.sh/internal/ui"
)

func main() {
	var cfg server.Config
	var local bool
	flag.StringVar(&cfg.Host, "host", "0.0.0.0", "address to listen on")
	flag.StringVar(&cfg.Port, "port", "23234", "port to listen on")
	flag.StringVar(&cfg.HostKeyPath, "host-key-path", ".dev/id_ed25519", "path to the SSH host key (created if missing)")
	flag.DurationVar(&cfg.IdleTimeout, "idle-timeout", 5*time.Minute, "disconnect sessions idle longer than this")
	flag.DurationVar(&cfg.MaxTimeout, "max-timeout", 30*time.Minute, "disconnect any session longer than this")
	flag.StringVar(&cfg.Banner, "banner", "Welcome to Manik Prakash's terminal portfolio.\r\n", "SSH pre-auth banner text")
	flag.StringVar(&cfg.GitHubUsername, "github-username", "manik-prakash", "GitHub username for the Activity section")
	flag.BoolVar(&local, "local", false, "run the TUI directly in this terminal instead of starting an SSH server")
	flag.Parse()

	cfg.GitHubToken = os.Getenv("GITHUB_TOKEN")

	if local {
		gh := github.NewClient(cfg.GitHubToken)
		if _, err := tea.NewProgram(ui.NewRootModel(0, 0, gh, cfg.GitHubUsername)).Run(); err != nil {
			log.Fatalf("local run error: %v", err)
		}
		return
	}

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("failed to create server: %v", err)
	}

	done := make(chan os.Signal, 1)
	signal.Notify(done, os.Interrupt, syscall.SIGTERM)

	go func() {
		log.Printf("starting SSH server on %s:%s", cfg.Host, cfg.Port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, ssh.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-done
	log.Println("stopping SSH server")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("failed to shut down gracefully: %v", err)
	}
}
