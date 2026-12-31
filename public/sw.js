"use strict";
const cacheName = "folheia-public-v2";
const paths = [
  "/",
  "/index.html",
  "/icon.svg",
  "/icon.png",
  "/manifest.webmanifest",
  "/style.css",
  "/app.js",
  "/mare.svg",
  "/lua.svg",
  "/k",
  "/i",
  "/dupla.js",
  "/dupla.css",
  "/stories.js",
  "/leitor.webmanifest",
];
self.addEventListener("install", (event) =>
  event.waitUntil(
    caches
      .open(cacheName)
      .then((cache) => cache.addAll(paths))
      .then(() => self.skipWaiting()),
  ),
);
self.addEventListener("activate", (event) =>
  event.waitUntil(
    (async () => {
      for (const name of await caches.keys())
        if (name.startsWith("folheia-public-") && name !== cacheName) await caches.delete(name);
      await self.clients.claim();
    })(),
  ),
);
self.addEventListener("fetch", (event) => {
  const req = event.request,
    u = new URL(req.url);
  if (req.method !== "GET" || u.origin !== self.location.origin || !paths.includes(u.pathname)) return;
  event.respondWith(
    (async () => {
      const cache = await caches.open(cacheName);
      try {
        const res = await fetch(req);
        if (res.ok && !res.redirected) await cache.put(u.pathname, res.clone()).catch(() => {});
        return res;
      } catch {
        return (await cache.match(u.pathname)) || Response.error();
      }
    })(),
  );
});
