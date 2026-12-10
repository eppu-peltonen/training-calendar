#!/bin/bash
# Tests install.sh, training-calendar-deploy, the sudo rule and the deploy key's forced command
# through a real sshd, with fake systemctl, journalctl and curl. It rewrites /usr/local,
# /etc/sudoers.d, /var/lib/training-calendar and the deploy account, so only on a throwaway
# Ubuntu machine or container with openssh-server, sudo and sqlite3, as root:
#
#   TC_THROWAWAY=yes bash deploy/server/test.sh
set -euo pipefail

[ "${TC_THROWAWAY:-}" = yes ] || { echo "only on a throwaway machine: TC_THROWAWAY=yes bash $0" >&2; exit 2; }
[ "$(id -u)" -eq 0 ] || { echo "run as root" >&2; exit 2; }
HERE="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
TOOL=/usr/local/sbin/training-calendar-deploy
BASE=/usr/local/lib/training-calendar
FAKES=(systemctl journalctl curl sleep)
work="$(mktemp -d)"
fails=0

cleanup() {
  local f
  for f in "${FAKES[@]}"; do rm -f "/usr/local/bin/$f"; done
  [ -f "$work/sshd.pid" ] && kill "$(cat "$work/sshd.pid")" 2>/dev/null || true
  rm -rf "$work"
}
trap cleanup EXIT

ok() { echo "ok   $*"; }
bad() { echo "FAIL $*"; fails=$((fails + 1)); }
check() { local what="$1"; shift; if "$@"; then ok "$what"; else bad "$what"; fi; }

# Fakes that every PATH sudo keeps reaches. The app is "up" when its binary says good.
cat >/usr/local/bin/systemctl <<'EOF'
#!/bin/sh
echo "systemctl $*" >>/tmp/tc-test-systemctl.log
exit 0
EOF
cat >/usr/local/bin/journalctl <<'EOF'
#!/bin/sh
echo "fake journal"
EOF
cat >/usr/local/bin/curl <<'EOF'
#!/bin/sh
if grep -q good /usr/local/bin/training-calendar 2>/dev/null; then printf 200; else printf 000; fi
EOF
printf '#!/bin/sh\nexit 0\n' >/usr/local/bin/sleep
chmod 755 /usr/local/bin/{systemctl,journalctl,curl,sleep}

binary() { # binary <file> <good|bad> <n>: an ELF-looking file
  printf '\x7fELF %s %s\n' "$2" "$3" >"$1"
}

# A clean start: the app installed the old way.
rm -rf "$BASE" /var/lib/training-calendar /var/backups/training-calendar /etc/sudoers.d/training-calendar
userdel -r tc-deploy 2>/dev/null || true
id aiuser >/dev/null 2>&1 || useradd -m aiuser
id tester >/dev/null 2>&1 || useradd -m tester
rm -f /home/tester/training-calendar-deploy.*
install -d /etc/training-calendar /var/lib/training-calendar
printf 'ADDR=127.0.0.1:3010\n' >/etc/training-calendar/env
sqlite3 /var/lib/training-calendar/training-calendar.db 'create table t(x); insert into t values (1);'
rm -f /usr/local/bin/training-calendar
binary /usr/local/bin/training-calendar good 0
[ -f /etc/ssh/ssh_host_ed25519_key.pub ] || ssh-keygen -A >/dev/null

echo "# install.sh"
check "refuses without an address" bash -c "! SUDO_USER=tester bash '$HERE/install.sh' >/dev/null 2>&1"
check "refuses to run as root without sudo" bash -c "! env -u SUDO_USER bash '$HERE/install.sh' 127.0.0.1 >/dev/null 2>&1"
SUDO_USER=tester bash "$HERE/install.sh" 127.0.0.1 >"$work/install.out" 2>&1
check "moves the running binary into releases/initial" grep -q good "$BASE/releases/initial/training-calendar"
check "the binary's path is a link into current" test "$(readlink /usr/local/bin/training-calendar)" = "$BASE/current/training-calendar"
check "the sudo rule is valid" visudo -cf /etc/sudoers.d/training-calendar
check "the key can only run ci" grep -q '^restrict,command="sudo -n /usr/local/sbin/training-calendar-deploy ci \\"\$SSH_ORIGINAL_COMMAND\\"" ssh-ed25519 ' /var/lib/tc-deploy/.ssh/authorized_keys
check "never prints the private key" bash -c "! grep -q 'PRIVATE KEY' '$work/install.out'"
check "leaves the key for the person who ran sudo" test "$(stat -c '%U %a' /home/tester/training-calendar-deploy.key)" = "tester 600"
check "and the pinned host key" grep -q '^127.0.0.1 ssh-ed25519 ' /home/tester/training-calendar-deploy.known_hosts
# What the person's machine does: CRLF line ends, as PowerShell 5 pipes them, then the workflow's tr.
sed 's/$/\r/' /home/tester/training-calendar-deploy.key | tr -d '\r' >"$work/key"
rm /home/tester/training-calendar-deploy.key
chmod 600 "$work/key"
keyline="$(sed -n 4p "$work/key")"
check "keeps no other copy of the private key" bash -c "! grep -rlsF --exclude-dir='$(basename "$work")' -e '$keyline' /var/lib/tc-deploy /root /home /etc/ssh /tmp /var/tmp | grep ."
SUDO_USER=tester bash "$HERE/install.sh" 127.0.0.1 >"$work/install2.out"
check "a second run keeps the key" bash -c "grep -q 'Keeping the deploy key' '$work/install2.out' && test ! -e /home/tester/training-calendar-deploy.key"
check "a second run keeps releases/initial current" test "$(readlink "$BASE/current")" = releases/initial

echo "# the deploy key through sshd"
mkdir -p /run/sshd
/usr/sbin/sshd -p 2222 -o PidFile="$work/sshd.pid" -o PasswordAuthentication=no -o UsePAM=yes
printf '[127.0.0.1]:2222 %s\n' "$(cut -d' ' -f1,2 /etc/ssh/ssh_host_ed25519_key.pub)" >"$work/known_hosts"
# deploy-ssh <remote command> < binary: what the workflow runs.
deploy_ssh="$work/deploy-ssh"
cat >"$deploy_ssh" <<SCRIPT
#!/bin/sh
exec ssh -p 2222 -i "$work/key" -o BatchMode=yes -o StrictHostKeyChecking=yes -o IdentitiesOnly=yes \\
  -o UserKnownHostsFile="$work/known_hosts" tc-deploy@127.0.0.1 "\$1"
SCRIPT
chmod 755 "$deploy_ssh"
c1=1111111111111111111111111111111111111111
binary "$work/b1" good 1
sum1="$(sha256sum "$work/b1" | cut -d' ' -f1)"
check "a good build deploys" "$deploy_ssh" "$c1 $sum1" <"$work/b1"
cur="$(basename "$(readlink "$BASE/current")")"
check "current is the new release" bash -c "[[ '$cur' =~ ^[0-9]{8}T[0-9]{6}Z-1111111$ ]]"
check "previous is the initial release" test "$(readlink "$BASE/previous")" = releases/initial
check "the release records its commit" grep -qx "$c1" "$BASE/current/commit"
check "the app runs the new build" grep -q 'good 1' /usr/local/bin/training-calendar
check "the database was copied first" test -s "/var/backups/training-calendar/before-$cur.db"
check "the copy is a database" test "$(sqlite3 "/var/backups/training-calendar/before-$cur.db" 'select x from t')" = 1

/bin/sleep 1
binary "$work/b2" bad 2
sum2="$(sha256sum "$work/b2" | cut -d' ' -f1)"
check "a build that doesn't answer fails" bash -c "! '$deploy_ssh' '2222222222222222222222222222222222222222 $sum2' <'$work/b2' >/dev/null 2>&1"
check "and the build before runs again" grep -q 'good 1' /usr/local/bin/training-calendar
check "with current back on it" test "$(basename "$(readlink "$BASE/current")")" = "$cur"

check "a wrong checksum is refused" bash -c "! '$deploy_ssh' '3333333333333333333333333333333333333333 $sum1' <'$work/b2' >/dev/null 2>&1"
check "a shell command is refused" bash -c "! '$deploy_ssh' 'id; touch /tmp/tc-pwned' </dev/null >/dev/null 2>&1"
check "and runs nothing" test ! -e /tmp/tc-pwned
check "the key can't open a shell" bash -c "! ssh -p 2222 -i '$work/key' -o BatchMode=yes -o UserKnownHostsFile='$work/known_hosts' -o IdentitiesOnly=yes -tt tc-deploy@127.0.0.1 </dev/null 2>&1 | grep -q '\\$ '"
printf hi >"$work/t"
check "a non-binary is refused" bash -c "! '$deploy_ssh' '4444444444444444444444444444444444444444 $(sha256sum "$work/t" | cut -d' ' -f1)' <'$work/t' >/dev/null 2>&1"

echo "# who may run what"
check "the deploy account can't roll back" bash -c "! sudo -u tc-deploy sudo -n '$TOOL' rollback >/dev/null 2>&1"
check "servu's account can't install a build" bash -c "! sudo -u aiuser sudo -n '$TOOL' ci '$c1 $sum1' <'$work/b1' >/dev/null 2>&1"
check "servu's account reads status" bash -c "sudo -u aiuser sudo -n '$TOOL' status | grep -q 'App: answers'"
check "servu's account can't run anything else as root" bash -c "! sudo -u aiuser sudo -n id >/dev/null 2>&1"

echo "# rollback, switch, prune"
"$TOOL" rollback >/dev/null
check "rollback goes back to initial" test "$(readlink "$BASE/current")" = releases/initial
"$TOOL" switch "$cur" >/dev/null
check "switch goes to a named release" test "$(basename "$(readlink "$BASE/current")")" = "$cur"
check "switch refuses a path" bash -c "! '$TOOL' switch ../../etc >/dev/null 2>&1"
for n in 5 6 7 8 9 a; do
  /bin/sleep 1
  binary "$work/b$n" good "$n"
  printf '%s %s' "${n}${c1:1}" "$(sha256sum "$work/b$n" | cut -d' ' -f1)" >"$work/spec"
  "$TOOL" ci "$(cat "$work/spec")" <"$work/b$n" >/dev/null
done
check "keeps five releases plus previous" test "$(ls -1 "$BASE/releases" | wc -l)" -le 6
check "keeps five database copies" test "$(ls -1 /var/backups/training-calendar | wc -l)" -eq 5
check "the newest runs" grep -q 'good a' /usr/local/bin/training-calendar

echo "# a binary copied over by hand"
cp --remove-destination "$work/b1" /usr/local/bin/training-calendar
check "deploys stop until install.sh runs again" bash -c "'$TOOL' restart 2>&1 | grep -q 'install.sh again'"
SUDO_USER=tester bash "$HERE/install.sh" 127.0.0.1 >/dev/null
check "install.sh makes it a release again" test "$(readlink "$BASE/current")" = releases/initial

echo
if [ "$fails" -eq 0 ]; then echo "all passed"; else echo "$fails failed"; exit 1; fi
