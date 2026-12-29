// วันที่ทั้งหมดในเว็บใช้เวลาไทย ไม่ขึ้นกับเวลาของเครื่อง
const dayMonth = new Intl.DateTimeFormat('th-TH', {
  timeZone: 'Asia/Bangkok',
  day: 'numeric',
  month: 'short',
})
const monthOnly = new Intl.DateTimeFormat('th-TH', { timeZone: 'Asia/Bangkok', month: 'short' })
const dayOnly = new Intl.DateTimeFormat('en-US', { timeZone: 'Asia/Bangkok', day: 'numeric' })

export const formatDay = (date: Date) => dayMonth.format(date)
export const isToday = (day: string) => day === formatDay(new Date())
export const formatMonth = (period: string) => monthOnly.format(new Date(period))
export const todayInMonth = () => Number(dayOnly.format(new Date()))
