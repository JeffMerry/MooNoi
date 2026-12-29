import { useEffect, useState } from 'react'

// หน้าที่เปิดอยู่ เก็บใน history ของเบราว์เซอร์ ปุ่มย้อนกลับของมือถือจึงใช้ได้
export type View =
  | { page: 'home' }
  | { page: 'create' }
  | { page: 'join' }
  | { page: 'room' }
  | { page: 'roomName' }
  | { page: 'member'; memberId: number }
  | { page: 'add' }
  | { page: 'history' }
  | { page: 'pair'; memberId: number }
  | { page: 'edit'; expenseId: number }
  | { page: 'recurring' }
  | { page: 'recurringForm'; recurringId?: number }

const home: View = { page: 'home' }

export function useView() {
  const [view, setView] = useState<View>(history.state?.view ?? home)

  useEffect(() => {
    function onPop(e: PopStateEvent) {
      setView(e.state?.view ?? home)
    }
    window.addEventListener('popstate', onPop)
    return () => window.removeEventListener('popstate', onPop)
  }, [])

  function open(next: View) {
    history.pushState({ view: next }, '')
    setView(next)
    window.scrollTo(0, 0)
  }

  // กลับหน้าแรกโดยไม่พึ่งประวัติ เพราะคนที่มาจากลิงก์ชวนไม่มีหน้าก่อนหน้า
  function reset() {
    history.replaceState(null, '')
    setView(home)
  }

  return { view, open, back: () => history.back(), reset }
}
