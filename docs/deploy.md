# Deploying to the VPS

The app is one binary that serves HTTPS itself, with certificates from Let's Encrypt, and runs
under systemd. These steps assume a Linux VPS in the EU with systemd, a DNS name pointing at
it, and ports 80 and 443 open in the provider's firewall.

## Install

1. Build on any machine and copy the binary over:

   ```sh
   CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o training-calendar .
   scp training-calendar root@<server>:/usr/local/bin/training-calendar
   ```

2. On the server, make the password hash. Typing the password after `read -rs` keeps it out of
   the shell history and the screen:

   ```sh
   read -rs pw && printf '%s\n' "$pw" | training-calendar hash-password; unset pw
   ```

   The password must have at least 16 characters.

3. Write the settings from [`deploy/env.example`](../deploy/env.example) to
   `/etc/training-calendar/env`, with the domain, the hash from step 2, the Garmin key and the
   date Garmin Connect shows for its expiry. Then `chmod 600 /etc/training-calendar/env`.

4. Install and start the service:

   ```sh
   cp deploy/training-calendar.service /etc/systemd/system/
   systemctl daemon-reload
   systemctl enable --now training-calendar
   journalctl -u training-calendar -f
   ```

   The first HTTPS request fetches the certificate; open `https://<domain>` and log in. The
   log shows each failed scheduled sync and snapshot.

5. **Turn on the VPS provider's daily backup** in its control panel. The app writes one
   snapshot of the database a day to `/var/lib/training-calendar/snapshots` and keeps 30; the
   provider's backup is what copies them off the host.

To update by hand, copy the new binary over the old one and run `systemctl restart
training-calendar`.

## Automatic deploys

Once the server is set up with [`deploy/server/install.sh`](../deploy/server/README.md), every
push to `main` deploys itself: the Deploy workflow tests and builds the commit, and the server's
`training-calendar-deploy` makes it live, checks that it answers and goes back to the release
before if it doesn't. [`deploy/server/README.md`](../deploy/server/README.md) has the details,
the secrets it needs, and how to roll back by hand.

## Behind a reverse proxy

When another web server on the machine already owns ports 80 and 443, leave `DOMAIN` unset,
set `ADDR=127.0.0.1:<port>` and let that server terminate TLS and forward to the app. For
Caddy:

```
calendar.example.org {
	reverse_proxy 127.0.0.1:<port>
}
```

The app trusts `X-Forwarded-Proto` and `X-Forwarded-For` only from a loopback address, so
it marks its cookies Secure and limits login attempts per client, not per proxy. It takes
the client from the last `X-Forwarded-For` entry, the one the proxy wrote.

If a CDN such as Cloudflare sits in front of the proxy, the proxy sees the CDN's addresses.
Tell the proxy to trust the CDN's address ranges and read the client from the CDN's header,
and pass that client on, so the login limit counts real clients. For Caddy, in the global
options block and the site:

```
{
	servers {
		trusted_proxies static <the CDN's published IP ranges>
		client_ip_headers CF-Connecting-IP
	}
}

calendar.example.org {
	reverse_proxy 127.0.0.1:<port> {
		header_up X-Forwarded-For {client_ip}
	}
}
```

## When the Garmin key expires

From 14 days before the date in `GARMIN_KEY_EXPIRES`, the app shows a warning. Create a new
key in Garmin Connect's settings, put it and its expiry date in `/etc/training-calendar/env`,
and restart the service.

## Restoring a snapshot

Snapshots are complete SQLite databases named `training-calendar-<UTC time>.db`. To go back
to one:

```sh
systemctl stop training-calendar
cd /var/lib/training-calendar
mv training-calendar.db training-calendar.db.broken
rm -f training-calendar.db-wal training-calendar.db-shm
cp snapshots/training-calendar-<UTC time>.db training-calendar.db
chown --reference=snapshots training-calendar.db
systemctl start training-calendar
```

The app starts from the snapshot and the next sync fetches the last 14 days of activities
again. Plans and notes made after the snapshot are lost. If the whole server is lost, restore
the provider's backup first, then do the same with the newest snapshot in it.
