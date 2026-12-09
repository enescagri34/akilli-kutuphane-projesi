import Typography from '@mui/material/Typography'
import Paper from '@mui/material/Paper'
import Box from '@mui/material/Box'
import Alert from '@mui/material/Alert'
import CircularProgress from '@mui/material/CircularProgress'
import LinearProgress from '@mui/material/LinearProgress'
import { useDesks } from '../api/desks'
import DeskMap from '../components/DeskMap'

function StatCard({ label, value, color }: { label: string; value: string | number; color?: string }) {
  return (
    <Paper sx={{ p: 2.5 }}>
      <Typography variant="body2" color="text.secondary">
        {label}
      </Typography>
      <Typography variant="h4" sx={{ fontWeight: 700, color }}>
        {value}
      </Typography>
    </Paper>
  )
}

export default function StudentPage() {
  const { data: desks, isLoading, isError } = useDesks()

  if (isLoading) return <CircularProgress />
  if (isError || !desks) return <Alert severity="error">Masa bilgileri alınamadı.</Alert>

  const total = desks.length
  const occupied = desks.filter((d) => d.status !== 'empty').length
  const empty = total - occupied
  const rate = Math.round((occupied / total) * 100)
  const zones = [...new Set(desks.map((d) => d.zone))]

  return (
    <>
      <Typography variant="h4" gutterBottom>
        Öğrenci Paneli
      </Typography>

      <Box
        sx={{
          display: 'grid',
          gap: 2,
          gridTemplateColumns: { xs: '1fr 1fr', md: 'repeat(4, 1fr)' },
          mb: 3,
        }}
      >
        <StatCard label="Toplam masa" value={total} />
        <StatCard label="Boş masa" value={empty} color="success.main" />
        <StatCard label="Dolu masa" value={occupied} color="error.main" />
        <StatCard label="Doluluk" value={`%${rate}`} />
      </Box>

      <Paper sx={{ p: 3 }}>
        <Typography variant="h6" gutterBottom>
          Bölgelere göre doluluk
        </Typography>
        {zones.map((zone) => {
          const zoneDesks = desks.filter((d) => d.zone === zone)
          const zoneBusy = zoneDesks.filter((d) => d.status !== 'empty').length
          const zoneRate = Math.round((zoneBusy / zoneDesks.length) * 100)
          return (
            <Box key={zone} sx={{ mb: 2 }}>
              <Box sx={{ display: 'flex', justifyContent: 'space-between', mb: 0.5 }}>
                <Typography>{zone} Bölgesi</Typography>
                <Typography color="text.secondary">
                  %{zoneRate} ({zoneDesks.length - zoneBusy} boş)
                </Typography>
              </Box>
              <LinearProgress
                variant="determinate"
                value={zoneRate}
                color={zoneRate > 80 ? 'error' : zoneRate > 50 ? 'warning' : 'success'}
                sx={{ height: 10, borderRadius: 5 }}
              />
            </Box>
          )
        })}
      </Paper>

      <Typography variant="h6" sx={{ mt: 4, mb: 2 }}>
        Kütüphane haritası
      </Typography>
      <DeskMap desks={desks} />
    </>
  )
}
