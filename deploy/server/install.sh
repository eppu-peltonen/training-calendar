#!/bin/bash
# shellcheck disable=SC2016  # $SSH_ORIGINAL_COMMAND is for sshd's shell, not this one
# Sets the server up for automatic deploys. Run as root from a checkout (or a copy of
# deploy/server/), giving the address GitHub's runners reach the server's SSH at:
#
#   sudo bash deploy/server/install.sh <server address> [--new-key]
#
# It installs training-calendar-deploy, the deploy account and its sudo rule, and moves the
# binary that runs now into the releases. It restarts nothing. The first time, and with
# --new-key, it makes the deploy key and leaves it in your home for `gh secret set`, never on screen.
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

die() { echo "install.sh: $*" >&2; exit 1; }
say() { echo "== $*"; }

host="${1:-}"
new_key="${2:-}"
[ "$(id -u)" -eq 0 ] || die "run it with sudo"
[[ "$host" =~ ^[A-Za-z0-9.:-]+$ ]] || die "usage: sudo bash $0 <server address> [--new-key], e.g. 51.68.138.156"
[ -z "$new_key" ] || [ "$new_key" = --new-key ] || die "the only option is --new-key"
[ -f "$HERE/training-calendar-deploy" ] || die "no training-calendar-deploy next to $0"
[ -f "$HOST_KEY" ] || die "no $HOST_KEY to pin the server's identity with"
# Whoever ran sudo receives the new key in their home, readable by them alone.
owner="${SUDO_USER:-}"
[ -n "$owner" ] && [ "$owner" != root ] || die "run it with sudo from your own account, not as root"
owner_home="$(getent passwd "$owner" | cut -d: -f6)"
owner_group="$(id -gn "$owner")"
[ -d "$owner_home" ] || die "no home directory for $owner"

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
# The private key goes to a file only the person running this can read, never to the screen:
# they pipe it into `gh secret set` from their own machine and delete it.
install -m 0600 -o "$owner" -g "$owner_group" "$dir/key" "$owner_home/training-calendar-deploy.key"
printf '%s %s\n' "$host" "$(cut -d' ' -f1,2 "$HOST_KEY")" >"$dir/known_hosts"
install -m 0644 -o "$owner" -g "$owner_group" "$dir/known_hosts" "$owner_home/training-calendar-deploy.known_hosts"

cat <<DONE

DONE. The deploy key and the server's pinned host key are in $owner's home:
  $owner_home/training-calendar-deploy.key          (private, mode 600)
  $owner_home/training-calendar-deploy.known_hosts
Pipe each into a repository secret from a machine where gh is signed in, without showing it,
then delete them here (deploy/server/README.md has the commands):
  DEPLOY_SSH_KEY      <- training-calendar-deploy.key
  DEPLOY_KNOWN_HOSTS  <- training-calendar-deploy.known_hosts
  DEPLOY_HOST         =  $host
DONE
