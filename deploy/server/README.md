# Automatic deploys

Every push to `main` deploys: the **Deploy** workflow (`.github/workflows/deploy.yml`) tests the
commit, builds the Linux binary and sends it over SSH to the server, where
`training-calendar-deploy` makes it live:

1. checks the binary's sha256 and that it is a Linux binary;
2. puts it in `/usr/local/lib/training-calendar/releases/<UTC time>-<commit>/`;
3. copies the database with `sqlite3 .backup` to `/var/backups/training-calendar/` (five kept);
4. points `current` at the release and restarts the service;
5. waits until `http://127.0.0.1:<port>/login` answers 200 and still does 5 seconds later,
   within 30 seconds;
6. if it doesn't, points `current` back at the release before, restarts that and fails the
   workflow.

It keeps the five newest releases, and always the current and previous ones. A rollback swaps
the binary, not the database: a release that migrated the schema leaves a database the one
before may not expect. The copy from step 3 is there for that.

**Run workflow** on the Actions tab deploys the newest `main` again, or any earlier commit of
`main` given as `commit`. Commits that are not on `main` never deploy.

## Look, roll back, restart

On the server:

```sh
sudo training-calendar-deploy status             # releases, the service, whether the app answers
sudo training-calendar-deploy logs 200
sudo training-calendar-deploy rollback           # back to the previous release
sudo training-calendar-deploy switch <release>   # any release status lists
sudo training-calendar-deploy restart            # after a change to /etc/training-calendar/env
```

## Who may do what

The workflow logs in as `tc-deploy` with a key whose `authorized_keys` entry is
`restrict,command="sudo -n /usr/local/sbin/training-calendar-deploy ci ..."`: no shell, no
forwarding, nothing but handing over a binary. `/etc/sudoers.d/training-calendar` lets
`tc-deploy` and servu's account (`aiuser`) run the tool as root and nothing else; the tool
lets `tc-deploy` only run `ci`, and `aiuser` everything but `ci`.

The repository holds three secrets: `DEPLOY_HOST` (the server's address), `DEPLOY_KNOWN_HOSTS`
(its pinned SSH host key) and `DEPLOY_SSH_KEY` (the deploy key). The server keeps only the
public half.

## Setting the server up

Once, from a checkout or a copy of this folder, with the address GitHub's runners reach SSH at,
run with sudo from your own account:

```sh
sudo bash deploy/server/install.sh <server address>
```

It installs the tool in `/usr/local/sbin`, the `tc-deploy` account and its key, the sudo rule
(checked with `visudo` first), and moves the binary that runs now into `releases/initial`,
leaving `/usr/local/bin/training-calendar` a link into `current`. It restarts nothing.

The first time, and with `--new-key`, it makes a new deploy key and leaves the private half in
`~/training-calendar-deploy.key` (yours, mode 600) and the pinned host key in
`~/training-calendar-deploy.known_hosts`. It never prints the key. Pipe both into the
repository's secrets from a machine where `gh` is signed in, then delete them on the server.
From PowerShell:

```powershell
$s = "ubuntu@<server address>"
ssh $s "cat ~/training-calendar-deploy.key" | gh secret set DEPLOY_SSH_KEY -R eppu-peltonen/training-calendar
ssh $s "cat ~/training-calendar-deploy.known_hosts" | gh secret set DEPLOY_KNOWN_HOSTS -R eppu-peltonen/training-calendar
gh secret set DEPLOY_HOST -R eppu-peltonen/training-calendar --body <server address>
ssh $s "rm ~/training-calendar-deploy.key ~/training-calendar-deploy.known_hosts"
```

The workflow drops the CR that a Windows pipe can add to each line.

Run it again after a change to anything in this folder: the server runs the installed copies.
If a binary was copied over `/usr/local/bin/training-calendar` by hand, deploys stop and say
so until `install.sh` runs again and makes that binary `releases/initial`.

## Testing

`test.sh` runs `install.sh`, the tool, the sudo rule and the key's forced command through a
real `sshd`, with fake `systemctl`, `journalctl` and `curl`. It rewrites `/usr/local`,
`/etc/sudoers.d` and `/var/lib/training-calendar`, so only on a throwaway Ubuntu machine or
container with `openssh-server`, `sudo` and `sqlite3`, as root:

```sh
TC_THROWAWAY=yes bash deploy/server/test.sh
```
