import type { Desk, StudySession } from '../types/desk'

// Her masa için hep aynı sonucu veren basit rastgele sayı üreteci
function seeded(seed: number) {
  let s = seed
  return () => {
    s = (s * 9301 + 49297) % 233280
    return s / 233280
  }
}

// Bugün saat 09:00'dan şu ana kadar sahte çalışma oturumları üretir
export function getMockSessions(desk: Desk): StudySession[] {
  const r = seeded(desk.id)
  const now = Date.now()
  const sessions: StudySession[] = []
  const dayStart = new Date()
  dayStart.setHours(9, 0, 0, 0)
  let t = dayStart.getTime()
  let id = 1

  for (;;) {
    t += Math.round(r() * 60 + 10) * 60_000 // iki oturum arası boşluk
    const duration = Math.round(r() * 100 + 20)
    const end = t + duration * 60_000
    if (end > now) break
    sessions.push({
      id: id++,
      desk_id: desk.id,
      started_at: new Date(t).toISOString(),
      ended_at: new Date(end).toISOString(),
      duration_minutes: duration,
    })
    t = end
  }

  // Masa doluysa son oturum hâlâ devam ediyordur
  if (desk.status !== 'empty') {
    const lastEnd = sessions.length
      ? new Date(sessions[sessions.length - 1].ended_at!).getTime()
      : now - 120 * 60_000
    const start = Math.max(lastEnd, now - Math.round(r() * 50 + 10) * 60_000)
    sessions.push({
      id: id++,
      desk_id: desk.id,
      started_at: new Date(start).toISOString(),
      ended_at: null,
      duration_minutes: Math.round((now - start) / 60_000),
    })
  }

  return sessions.reverse() // en yeni oturum en üstte
}
