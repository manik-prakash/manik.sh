#!/usr/bin/env bash
# One-time VPS provisioning notes for the SSH TUI portfolio.
# Not meant to be run blindly end-to-end — read each step, since some
# (firewall provider, domain registrar) depend on choices made outside this
# script. Run as root/sudo on a fresh Ubuntu 24.04 box.
set -euo pipefail

# 1. Dedicated, non-root, non-login service user for the app.
useradd --system --create-home --shell /usr/sbin/nologin portfolio || true

# 2. Directories for the binary and the persistent host key.
mkdir -p /opt/portfolio/bin /etc/portfolio
chown -R portfolio:portfolio /opt/portfolio /etc/portfolio

# 3. Firewall: allow admin SSH (22) and the portfolio app (23234) only.
ufw allow 22/tcp
ufw allow 23234/tcp
ufw --force enable

# 4. Generate the host key once, if it doesn't already exist. NEVER
#    regenerate this after the first deploy - back it up immediately.
if [ ! -f /etc/portfolio/ssh_host_ed25519_key ]; then
  ssh-keygen -t ed25519 -f /etc/portfolio/ssh_host_ed25519_key -N ""
  chown portfolio:portfolio /etc/portfolio/ssh_host_ed25519_key*
  chmod 600 /etc/portfolio/ssh_host_ed25519_key
fi
echo "Host key fingerprint (publish this on manik-prakash.tech for visitors to verify):"
ssh-keygen -lf /etc/portfolio/ssh_host_ed25519_key.pub

# 5. GitHub token for the Activity section (optional - the section falls
#    back gracefully without it). Create /etc/portfolio/env manually with:
#      GITHUB_TOKEN=ghp_xxxxxxxxxxxx
#    then: chmod 600 /etc/portfolio/env && chown portfolio:portfolio /etc/portfolio/env

# 6. Install the systemd unit (copy deploy/portfolio.service to the VPS first).
cp portfolio.service /etc/systemd/system/portfolio.service
systemctl daemon-reload
systemctl enable --now portfolio

echo "Done. Check status with: systemctl status portfolio"
echo "Check logs with:         journalctl -u portfolio -f"
