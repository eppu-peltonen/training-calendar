// The service worker, which lets the app install on a phone's home screen. It caches only the
// static files under /static/: pages, fragments and data always come from the server, so the
// synced data shown is never an old copy.
//
// A static file comes from the cache when it is there, and is fetched again behind it. Pages
// link each file with a hash of its content in the query (?v=...), so a deploy that changes a
// file changes its URL: the new version is fetched at once, and the old copies are dropped.
"use strict";

const staticCache = "static-v2";

self.addEventListener("install", () => self.skipWaiting());

self.addEventListener("activate", (e) => {
  e.waitUntil(
    caches
      .keys()
      .then((names) => Promise.all(names.filter((n) => n !== staticCache).map((n) => caches.delete(n))))
      .then(() => self.clients.claim()),
  );
});

self.addEventListener("fetch", (e) => {
  const url = new URL(e.request.url);
  if (e.request.method !== "GET" || url.origin !== self.location.origin || !url.pathname.startsWith("/static/")) {
    return; // the browser fetches it as if there were no service worker
  }
  e.respondWith(
    caches.open(staticCache).then(async (cache) => {
      const fresh = fetch(e.request).then((res) => {
        if (res.ok) {
          cache.put(e.request, res.clone());
          e.waitUntil(dropOtherVersions(cache, url));
        }
        return res;
      });
      const cached = await cache.match(e.request);
      if (cached) {
        e.waitUntil(fresh.catch(() => {}));
        return cached;
      }
      return fresh;
    }),
  );
});

// dropOtherVersions removes the cached copies of url's file under any other version.
async function dropOtherVersions(cache, url) {
  for (const req of await cache.keys()) {
    const old = new URL(req.url);
    if (old.pathname === url.pathname && old.search !== url.search) await cache.delete(req);
  }
}
