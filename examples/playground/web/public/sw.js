const root = new URL("preview/", self.registration.scope).href;

const respond = async (request) => {
  const cache = await caches.open("goreact-preview");
  return (await cache.match(request, { ignoreSearch: true })) ?? fetch(request);
};

self.addEventListener("install", () => self.skipWaiting());
self.addEventListener("activate", (event) => event.waitUntil(self.clients.claim()));
self.addEventListener("fetch", (event) => {
  if (event.request.url.startsWith(root)) event.respondWith(respond(event.request));
});
