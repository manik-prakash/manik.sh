# manik.sh

Manik Prakash's portfolio, served as a terminal UI over SSH.

```
ssh -p 23234 manikprakash@ssh.manik-prakash.tech   # once deployed
```

Built with [wish](https://charm.land/wish), [bubbletea](https://charm.land/bubbletea),
[lipgloss](https://charm.land/lipgloss), [bubbles](https://charm.land/bubbles),
and [glamour](https://charm.land/glamour) (all v2).

## Local development

```sh
make dev     # starts the SSH server on :2222 with a throwaway dev host key
ssh -p 2222 localhost

make local   # or: go run . -local — runs the TUI directly in this terminal, no SSH
make lint    # gofmt + go vet + go test
```

Editing content (bio, a job, a project) means editing a markdown file under
`internal/content/content/` and rebuilding — no Go changes needed for content
updates.

## Command palette

Press `/` from anywhere to open a one-line command prompt, mirroring the
"press / for terminal" feature on manik-prakash.tech:

| Command | Effect |
|---|---|
| `whoami` | Jump to About |
| `cd <section>` | Jump to a section, fuzzy-matched (`cd exp`, `cd projects`) |
| `resume` / `contact` | Jump to Contact |
| `help` | Show the full keybinding help |
| `theme <name>` | Switch color theme, fuzzy-matched (`theme drac`, `theme matrix`) |
| `theme` / `theme list` | List available themes |
| `clear` / `menu` | Return to the menu |
| `exit` / `quit` | Quit the session |

`esc` closes the palette without acting on it.

## Themes

15 curated themes spanning dark to light — `teal` (default), `dracula`,
`matrix`, `nord`, `gruvbox`, `monokai`, `one-dark`, `tokyo-night`,
`catppuccin-mocha`, `amber`, `solarized-dark`, `solarized-light`,
`catppuccin-latte`, `paper`, `ascii` (a no-color, accessibility-friendly
option). Switch with `/ theme <name>`. Each theme pairs its accent colors
with a matching glamour markdown style, so rendered content stays coherent
with the chrome. The choice is session-only — reconnecting always starts
back on `teal`.

## GitHub Activity section

The Activity section renders a contribution heatmap fetched from GitHub's
GraphQL API. This needs a `GITHUB_TOKEN` environment variable (a classic
Personal Access Token with `read:user` scope — GitHub's contribution data has
no unauthenticated endpoint). One token is held server-side and its result is
cached in memory for an hour and shared across every visitor, so the server
makes at most one GitHub API call per hour regardless of traffic. Without
`GITHUB_TOKEN` set, the section shows a fallback message instead of crashing
the session.

```sh
export GITHUB_TOKEN=ghp_xxxxxxxxxxxx
make dev
```

## Verifying the host key

SSH has no certificate authority the way HTTPS does — the first time you
connect, your client will ask you to confirm the server's host key
fingerprint ("the authenticity of host ... can't be established"). This is
normal SSH trust-on-first-use behavior, not a sign of an untrusted server.

Once deployed, the production host key's fingerprint will be published here
and on https://manik-prakash.tech so you can cross-check it:

```
SHA256:REPLACE_WITH_PRODUCTION_HOST_KEY_FINGERPRINT
```

## Deployment

See `deploy/setup-vps.sh` for one-time VPS provisioning notes and
`deploy/portfolio.service` for the systemd unit. `.github/workflows/deploy.yml`
builds and deploys automatically on push to `main`, given these repo secrets:

- `DEPLOY_SSH_HOST`, `DEPLOY_SSH_USER`, `DEPLOY_SSH_KEY`, `DEPLOY_SSH_PORT`

The app's own host key (`/etc/portfolio/ssh_host_ed25519_key` on the VPS)
must be generated once and never regenerated — back it up outside the VPS,
since losing it forces every returning visitor to see a "host key changed"
warning.
