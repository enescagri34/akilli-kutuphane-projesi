// SmartLibrary PWA shell. Never cache /api: stale desk availability is unsafe.
const CACHE = 'smartlibrary-shell-v1'
self.addEventListener('install', event => {
  event.waitUntil(caches.open(CACHE).then(cache => cache.addAll(['/','/manifest.webmanifest','/pwa-icon.svg'])))
  self.skipWaiting()
})
self.addEventListener('activate', event => {
  event.waitUntil(
    caches.keys().then(keys => Promise.all(keys.filter(key => key !== CACHE).map(key => caches.delete(key))))
      .then(() => self.clients.claim())
  )
})
self.addEventListener('fetch', event => {
  const req = event.request
  const url = new URL(req.url)
  if (req.method !== 'GET' || url.origin !== self.location.origin || url.pathname.startsWith('/api')) return
  event.respondWith(
    fetch(req).then(response => {
      if (response.ok && (req.mode === 'navigate' || ['script','style','image','font'].includes(req.destination))) {
        const clone = response.clone()
        void caches.open(CACHE).then(cache => cache.put(req,clone))
      }
      return response
    }).catch(async () => (await caches.match(req)) || (req.mode === 'navigate' ? caches.match('/') : Response.error()))
  )
})
