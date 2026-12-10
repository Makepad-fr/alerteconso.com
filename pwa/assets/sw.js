const CACHE = 'alerteconso-offline-v1';
const OFFLINE = '/pwa/offline.html';
self.addEventListener('install', event => {
  event.waitUntil(caches.open(CACHE).then(cache => cache.add(OFFLINE)));
});
self.addEventListener('activate', event => {
  event.waitUntil(caches.keys().then(keys => Promise.all(keys
    .filter(key => key.startsWith('alerteconso-offline-') && key !== CACHE)
    .map(key => caches.delete(key)))).then(() => self.clients.claim()));
});
// Never cache recall pages or API responses: safety information must be current.
self.addEventListener('fetch', event => {
  if (event.request.method !== 'GET' || event.request.mode !== 'navigate' ||
      !event.request.headers.get('accept')?.includes('text/html')) return;
  event.respondWith(fetch(event.request).catch(() => caches.match(OFFLINE)));
});
