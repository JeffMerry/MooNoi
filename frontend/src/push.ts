import { api } from './api'

export type PushSupport =
  | 'ok'
  | 'needsInstall' // iPhone ต้องเพิ่มไปหน้าจอโฮมก่อน
  | 'none'

export function pushSupport(): PushSupport {
  if ('serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window)
    return 'ok'
  // iPad บอกว่าตัวเองเป็น Mac แต่ Mac ไม่มีจอสัมผัส
  const isApple =
    /iPhone|iPad|iPod/.test(navigator.userAgent) ||
    (navigator.userAgent.includes('Macintosh') && navigator.maxTouchPoints > 1)
  return isApple ? 'needsInstall' : 'none'
}

async function currentSubscription() {
  if (pushSupport() !== 'ok') return null
  const registration = await navigator.serviceWorker.getRegistration()
  return (await registration?.pushManager.getSubscription()) ?? null
}

// key ว่าง = server ยังไม่ได้เปิดใช้แจ้งเตือน
export async function pushStatus(memberId: number) {
  const endpoint = (await currentSubscription())?.endpoint ?? ''
  const status = await api<{ key: string; on: boolean }>('/api/push/status', {
    method: 'POST',
    body: JSON.stringify({ memberId, endpoint }),
  })
  return { key: status.key, on: status.on && Notification.permission === 'granted' }
}

// ต้องเรียกจากการกดปุ่มโดยตรง ไม่อย่างนั้นเบราว์เซอร์ไม่ให้ขออนุญาต
export async function turnPushOn(memberId: number, key: string) {
  const permission = await Notification.requestPermission()
  if (permission === 'denied') throw new Error('เครื่องนี้ปิดแจ้งเตือนของเว็บไว้')
  if (permission !== 'granted') throw new Error('ยังไม่ได้อนุญาต กดเปิดอีกครั้งแล้วเลือกอนุญาต')

  await navigator.serviceWorker.register('/sw.js')
  const registration = await navigator.serviceWorker.ready
  let subscription: PushSubscription
  try {
    subscription = await registration.pushManager.subscribe({
      userVisibleOnly: true,
      applicationServerKey: key,
    })
  } catch {
    throw new Error('เบราว์เซอร์นี้เปิดแจ้งเตือนไม่สำเร็จ ลองใหม่อีกครั้ง')
  }
  const { endpoint, keys } = subscription.toJSON()
  await api('/api/push/on', { method: 'POST', body: JSON.stringify({ memberId, endpoint, keys }) })
}

// ปิดเฉพาะห้องที่เปิดอยู่ ห้องอื่นในเครื่องนี้ยังรับต่อ
export async function turnPushOff() {
  const endpoint = (await currentSubscription())?.endpoint
  if (!endpoint) return
  await api('/api/push/off', { method: 'POST', body: JSON.stringify({ endpoint }) })
}
