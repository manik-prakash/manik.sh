# sshManik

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
