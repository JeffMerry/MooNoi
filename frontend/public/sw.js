// ทำงานเบื้องหลังแม้ปิดเว็บอยู่ มีหน้าที่แค่แสดงแจ้งเตือน ไม่เก็บไฟล์ไว้ใช้ออฟไลน์
self.addEventListener('install', () => self.skipWaiting())
self.addEventListener('activate', (event) => event.waitUntil(self.clients.claim()))

self.addEventListener('push', (event) => {
  const { title, body, roomId } = event.data.json()
  event.waitUntil(
    self.registration.showNotification(title, { body, icon: '/icon-192.png', data: { roomId } }),
  )
})

self.addEventListener('notificationclick', (event) => {
  event.notification.close()
  const { roomId } = event.notification.data
  event.waitUntil(openRoom(roomId))
})

// ถ้าเปิดเว็บค้างไว้ให้กลับไปหน้าต่างเดิม ไม่เปิดซ้อน
async function openRoom(roomId) {
  const [open] = await self.clients.matchAll({ type: 'window', includeUncontrolled: true })
  if (!open) return self.clients.openWindow(`/#room=${roomId}`)
  open.postMessage({ roomId })
  return open.focus()
}
