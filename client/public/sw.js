// Service worker for the evening reminder only. It caches nothing, so no health
// data is ever stored by it.

self.addEventListener('install', () => self.skipWaiting());
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()));

self.addEventListener('push', (event) => {
  let data = {};
  try {
    data = event.data?.json() ?? {};
  } catch {
    // Fall back to the discreet default below.
  }
  event.waitUntil(
    self.registration.showNotification(data.title || 'LunaPulse', {
      body: data.body || 'Mèo nhớ bạn rồi, ghé chơi 5 giây nhé.',
      icon: '/icons/icon-192.png',
      tag: 'lunapulse-reminder',
    }),
  );
});

self.addEventListener('notificationclick', (event) => {
  event.notification.close();
  event.waitUntil(
    self.clients
      .matchAll({ type: 'window', includeUncontrolled: true })
      .then((windows) => (windows.length ? windows[0].focus() : self.clients.openWindow('/'))),
  );
});
