#!/bin/bash
# shellcheck disable=SC2016  # $SSH_ORIGINAL_COMMAND is for sshd's shell, not this one
# Sets the server up for automatic deploys. Run as root from a checkout (or a copy of
# deploy/server/), giving the address GitHub's runners reach the server's SSH at:
#
#   sudo bash deploy/server/install.sh <server address> [--new-key]
#
# It installs training-calendar-deploy, the deploy account and its sudo rule, and moves the
# binary that runs now into the releases. It restarts nothing. The first time, and with
# --new-key, it makes the deploy key and prints the three repository secrets to add on GitHub.
# Run it again after a change to anything in deploy/server/: the server runs installed copies.
set -euo pipefail
umask 022

HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
BASE=/usr/local/lib/training-calendar
BIN_LINK=/usr/local/bin/training-calendar
TOOL=/usr/local/sbin/training-calendar-deploy
SUDOERS=/etc/sudoers.d/training-calendar
DEPLOY_USER=tc-deploy
DEPLOY_HOME=/var/lib/tc-deploy
HOST_KEY=/etc/ssh/ssh_host_ed25519_key.pub
SECRETS_URL=https://github.com/eppu-peltonen/training-calendar/settings/secrets/actions

die() { echo "install.sh: $*" >&2; exit 1; }
say() { echo "== $*"; }

host="${1:-}"
new_key="${2:-}"
[ "$(id -u)" -eq 0 ] || die "run it with sudo"
[[ "$host" =~ ^[A-Za-z0-9.:-]+$ ]] || die "usage: sudo bash $0 <server address> [--new-key], e.g. 51.68.138.156"
[ -z "$new_key" ] || [ "$new_key" = --new-key ] || die "the only option is --new-key"
[ -f "$HERE/training-calendar-deploy" ] || die "no training-calendar-deploy next to $0"
[ -f "$HOST_KEY" ] || die "no $HOST_KEY to pin the server's identity with"

say "The deploy tool"
install -m 0755 -o root -g root "$HERE/training-calendar-deploy" "$TOOL"

say "The deploy account ($DEPLOY_USER)"
if ! id "$DEPLOY_USER" >/dev/null 2>&1; then
  useradd --system --home-dir "$DEPLOY_HOME" --create-home --shell /bin/sh "$DEPLOY_USER"
fi
# No password, but not locked: sshd turns a locked account away even with a key.
usermod -p '*' "$DEPLOY_USER"
install -d -m 0755 -o root -g root "$DEPLOY_HOME/.ssh"

say "The sudo rule"
rule="$(mktemp)"
cat >"$rule" <<RULE
# Installed by training-calendar's deploy/server/install.sh. The tool checks its own arguments:
# $DEPLOY_USER may only install a build (ci); aiuser (servu) may do anything else, never ci.
$DEPLOY_USER ALL=(root) NOPASSWD: $TOOL
aiuser ALL=(root) NOPASSWD: $TOOL
RULE
visudo -cf "$rule" >/dev/null || { rm -f "$rule"; die "visudo rejected the sudo rule; nothing installed"; }
install -m 0440 -o root -g root "$rule" "$SUDOERS"
rm -f "$rule"

say "The releases"
install -d -m 0755 -o root -g root "$BASE" "$BASE/releases"
if [ -f "$BIN_LINK" ] && [ ! -L "$BIN_LINK" ]; then
  install -d -m 0755 "$BASE/releases/initial"
  install -m 0755 -o root -g root "$BIN_LINK" "$BASE/releases/initial/training-calendar"
  ln -sfn releases/initial "$BASE/current"
  ln -sfn "$BASE/current/training-calendar" "$BIN_LINK.new"
  mv -T "$BIN_LINK.new" "$BIN_LINK"
  echo "Moved the running binary to $BASE/releases/initial"
elif [ -L "$BIN_LINK" ]; then
  echo "$BIN_LINK already points into the releases"
else
  die "no binary at $BIN_LINK; install the app first (docs/deploy.md)"
fi

keys="$DEPLOY_HOME/.ssh/authorized_keys"
if [ -s "$keys" ] && [ -z "$new_key" ]; then
  say "Keeping the deploy key (--new-key makes a new one)"
  echo "DONE"
  exit 0
fi

say "A new deploy key"
dir="$(mktemp -d)"
trap 'rm -rf "$dir"' EXIT
ssh-keygen -q -t ed25519 -N '' -C training-calendar-deploy -f "$dir/key"
# The key can only run the deploy tool's ci, with no shell, forwarding or terminal.
printf 'restrict,command="sudo -n %s ci \\"$SSH_ORIGINAL_COMMAND\\"" %s\n' "$TOOL" "$(cat "$dir/key.pub")" >"$keys.new"
chmod 0644 "$keys.new"
mv -T "$keys.new" "$keys"

cat <<DONE

DONE. Add these three repository secrets at
  $SECRETS_URL
(New repository secret, name exactly as shown, value = everything between the lines.)

DEPLOY_HOST
================================================================
$host
================================================================

DEPLOY_KNOWN_HOSTS
================================================================
$host $(cut -d' ' -f1,2 "$HOST_KEY")
================================================================

DEPLOY_SSH_KEY
================================================================
$(cat "$dir/key")
================================================================

The private key is now deleted from this server; it exists only in what you copy.
DONE
