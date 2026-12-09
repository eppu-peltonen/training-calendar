// Registers the service worker, which lets the app install on a phone's home screen.
"use strict";

if ("serviceWorker" in navigator) {
  navigator.serviceWorker.register("/sw.js").catch((err) => console.warn("service worker:", err));
}
