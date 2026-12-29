// ห้องที่เครื่องนี้เคยเข้า เก็บไว้ใน localStorage
export type SavedRoom = {
  id?: number // ห้องที่บันทึกไว้ก่อนมีช่องนี้จะไม่มีค่า
  token: string // กุญแจของห้องที่ใช้เรียก API
  name: string
  meId: number // 0 = ยังไม่ได้เลือกว่าเป็นใคร
}

export function savedRooms(): SavedRoom[] {
  try {
    return JSON.parse(localStorage.getItem('rooms') ?? '[]')
  } catch {
    return []
  }
}

export function lastRoom(): SavedRoom | null {
  const token = localStorage.getItem('lastRoom')
  return savedRooms().find((r) => r.token === token) ?? null
}

export const sameRoom = (a: { id?: number }, b: { id?: number }) =>
  a.id !== undefined && a.id === b.id

// บันทึกแล้วย้ายห้องนี้ขึ้นบนสุด
export function rememberRoom(room: SavedRoom) {
  // เทียบ id ด้วย เพราะเปลี่ยนรหัสแล้ว token จะไม่เหมือนเดิม
  const others = savedRooms().filter((r) => r.token !== room.token && !sameRoom(r, room))
  localStorage.setItem('rooms', JSON.stringify([room, ...others]))
  localStorage.setItem('lastRoom', room.token)
}

// อัปเดตชื่อห้องที่เก็บไว้ โดยไม่เปลี่ยนลำดับ
export function refreshRoom(token: string, id: number, name: string) {
  const rooms = savedRooms().map((r) => (r.token === token ? { ...r, id, name } : r))
  localStorage.setItem('rooms', JSON.stringify(rooms))
}

export function closeRoom() {
  localStorage.removeItem('lastRoom')
}

export function forgetRoom(token: string) {
  localStorage.setItem('rooms', JSON.stringify(savedRooms().filter((r) => r.token !== token)))
  closeRoom()
}

// แตะแจ้งเตือนแล้วเปิดมาที่ /#room=12 ให้เข้าห้องนั้นเลย ถ้าเครื่องนี้ยังมีห้องอยู่
export function takeRoomLink() {
  const id = Number(new URLSearchParams(location.hash.slice(1)).get('room'))
  if (!id) return
  history.replaceState(null, '', location.pathname)
  const room = savedRooms().find((r) => r.id === id)
  if (room) localStorage.setItem('lastRoom', room.token)
}

// ลิงก์ชวนเป็นแบบ /#join=ABCD2345 ส่วนหลัง # ไม่ถูกส่งไปที่ server
export function takeInviteCode(): string {
  const code = new URLSearchParams(location.hash.slice(1)).get('join') ?? ''
  if (code) history.replaceState({ view: { page: 'join' } }, '', location.pathname)
  return code
}

export const inviteLink = (code: string) => `${location.origin}/#join=${code}`
export const showCode = (code: string) => `${code.slice(0, 4)}-${code.slice(4)}`
