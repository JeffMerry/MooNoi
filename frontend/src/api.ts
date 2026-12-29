const API_URL = import.meta.env.VITE_API_URL

// removed = ออกจากห้องแล้ว เก็บไว้ให้ประวัติมีชื่อ
export type Member = {
  id: number
  name: string
  removed: boolean
  tone: number // สีเหรียญ นับตามลำดับในห้อง App ใส่ให้ตอนโหลด
}

export type RoomInfo = { id: number; name: string; inviteCode: string; members: Member[] }

// from ค้าง to อยู่ amountSatang
export type Balance = { fromId: number; toId: number; amountSatang: number }

export type Share = {
  memberId: number
  amountSatang: number
  participating: boolean
  payment: '' | 'UNPAID' | 'PENDING' | 'PAID' // ว่าง = ไม่ต้องคืนใคร
  payable: boolean // จ่ายแยกรายการนี้ได้
}

export type Expense = {
  id: number
  title: string
  amountSatang: number
  payerId: number
  createdAt: string
  // คนจ่ายมีส่วนหารเสมอ (รับเศษ) participating บอกว่าร่วมหารจริงไหม
  shares: Share[]
}

export type Settlement = {
  id: number
  fromId: number
  toId: number
  amountSatang: number
  status: 'PENDING' | 'CONFIRMED' | 'REJECTED'
  createdAt: string
  expenseIds: number[] // รายการที่การโอนนี้จ่าย
}

export type Recurring = {
  id: number
  title: string
  amountSatang: number | null // null = ยอดเปลี่ยนทุกเดือน
  payerId: number
  dayOfMonth: number
  missingPeriods: string[] // เดือนที่ถึงกำหนดแล้วแต่ยังไม่ได้กรอกยอด
}

// token ของห้องที่เปิดอยู่ในแท็บนี้
let token = ''
export function setToken(value: string) {
  token = value
}

// รหัสห้องถูกเปลี่ยน เครื่องนี้ต้องใส่รหัสใหม่
export class RoomExpired extends Error {}

export async function api<T>(path: string, init: RequestInit = {}): Promise<T> {
  const sent = token
  let res: Response
  try {
    res = await fetch(API_URL + path, {
      ...init,
      headers: { 'Content-Type': 'application/json', 'X-Room-Token': sent },
    })
  } catch {
    // fetch จะ throw เมื่อเน็ตหลุดหรือ server ไม่ตอบ
    throw new Error('เชื่อมต่อไม่ได้ เช็กอินเทอร์เน็ตแล้วลองใหม่')
  }
  // ถ้าคำตอบไม่ใช่ JSON (เช่น server ยังเป็นรุ่นเก่า) ให้ได้ null แทน
  const data = await res.json().catch(() => null)
  // ถ้า token เปลี่ยนไประหว่างรอคำตอบ แปลว่าเครื่องนี้เองที่เปลี่ยนรหัส ไม่ถือว่าหลุด
  if (res.status === 401 && sent === token) throw new RoomExpired(data?.error)
  if (!res.ok || data === null) {
    throw new Error(data?.error ?? 'เซิร์ฟเวอร์ตอบผิดปกติ ลองใหม่อีกครั้ง')
  }
  return data
}
