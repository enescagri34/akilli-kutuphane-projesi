import type { ReactNode } from 'react'
import { Link, useParams } from 'react-router'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import Chip from '@mui/material/Chip'
import Paper from '@mui/material/Paper'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
import Alert from '@mui/material/Alert'
import CircularProgress from '@mui/material/CircularProgress'
import LinearProgress from '@mui/material/LinearProgress'
import Table from '@mui/material/Table'
import TableHead from '@mui/material/TableHead'
import TableBody from '@mui/material/TableBody'
import TableRow from '@mui/material/TableRow'
import TableCell from '@mui/material/TableCell'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import ThermostatIcon from '@mui/icons-material/Thermostat'
import WaterDropIcon from '@mui/icons-material/WaterDrop'
import LightModeIcon from '@mui/icons-material/LightMode'
import { useDesk, useDeskSessions } from '../api/desks'
import { getScoreParts, getStudyScore, hasMeasurements } from '../utils/score'
import { DISPLAY_STATUS_INFO } from '../utils/deskAvailability'
import CheckinPanel from '../components/CheckinPanel'

const formatTime = (iso: string | null) =>
  iso ? new Date(iso).toLocaleTimeString('tr-TR', { hour: '2-digit', minute: '2-digit' }) : '—'

const displayValue = (value: number | null) => (value === null ? '—' : String(value))

function formatDuration(minutes: number) {
  const h = Math.floor(minutes / 60)
  const m = minutes % 60
  return h > 0 ? `${h} sa ${m} dk` : `${m} dk`
}

const scoreColor = (score: number) => (score >= 75 ? 'success' : score >= 50 ? 'warning' : 'error')

function SensorCard({ icon, label, value, score }: { icon: ReactNode; label: string; value: string; score: number | null }) {
  return (
    <Paper sx={{ p: 2.5 }}>
      <Box sx={{ display: 'flex', alignItems: 'center', gap: 1, color: 'text.secondary', mb: 1 }}>
        {icon}
        <Typography variant="body2">{label}</Typography>
      </Box>
      <Typography variant="h5" sx={{ fontWeight: 700, mb: 1 }}>
        {value}
      </Typography>
      <LinearProgress variant="determinate" value={score ?? 0} color={score === null ? 'inherit' : scoreColor(score)} sx={{ height: 6, borderRadius: 3 }} />
      <Typography variant="caption" color="text.secondary">
        Uygunluk: {score === null ? 'Ölçüm bekleniyor' : `${score}/100`}
      </Typography>
    </Paper>
  )
}

function BackButton() {
  return (
    <Button component={Link} to="/" startIcon={<ArrowBackIcon />} sx={{ mb: 2 }}>
      Haritaya dön
    </Button>
  )
}

export default function DeskDetailPage() {
  const { id } = useParams()
  const deskId = Number(id)
  const { data: desk, isLoading, isError } = useDesk(deskId)
  const { data: sessions = [] } = useDeskSessions(deskId)

  if (isLoading) return <CircularProgress />
  if (isError || !desk)
    return (
      <>
        <BackButton />
        <Alert severity="error">Masa bulunamadı.</Alert>
      </>
    )

  const chip = DISPLAY_STATUS_INFO[desk.display_status]
  const parts = getScoreParts(desk)
  const score = hasMeasurements(desk) ? getStudyScore(desk) : null
  const totalMinutes = sessions.reduce((sum, s) => sum + s.duration_minutes, 0)
  const qrLink = new URL(`/masa/${desk.id}`, window.location.origin).toString()
  const showDemoQr = desk.id === 1 && window.location.host === '172.20.10.3:5173'

  return (
    <>
      <BackButton />

      <Box sx={{ display: 'flex', alignItems: 'center', gap: 2, mb: 3, flexWrap: 'wrap' }}>
        <Typography variant="h4">Masa {desk.desk_number}</Typography>
        <Chip label={chip.label} color={chip.chip} />
        <Chip label={desk.is_simulated ? 'Simüle masa' : 'Gerçek ESP32'} variant="outlined" size="small" />
        <Typography color="text.secondary" sx={{ ml: 'auto' }}>
          Son veri: {formatTime(desk.last_seen)}
        </Typography>
      </Box>

      {desk.display_status === 'pending' && (
        <Alert severity="warning" sx={{ mb: 2 }}>
          {desk.status === 'occupied'
            ? 'Sensör doluluğu doğrulandı; kırmızıya geçmek için QR üzerinden kullanıcı check-in işlemi bekleniyor.'
            : 'Sensör kişi algıladı. Yaklaşık 30 saniyelik fiziksel doluluk doğrulaması bekleniyor.'}
        </Alert>
      )}

      <Box
        sx={{
          display: 'grid',
          gap: 2,
          gridTemplateColumns: { xs: '1fr', sm: '1fr 1fr', md: 'repeat(4, 1fr)' },
          mb: 3,
        }}
      >
        <Paper sx={{ p: 2.5 }}>
          <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
            Çalışma Puanı
          </Typography>
          <Typography variant="h3" sx={{ fontWeight: 700, color: score === null ? 'text.secondary' : `${scoreColor(score)}.main` }}>
            {score ?? '—'}
            <Typography component="span" variant="h6" color="text.secondary">
              /100
            </Typography>
          </Typography>
        </Paper>
        <SensorCard icon={<ThermostatIcon />} label="Sıcaklık" value={desk.temperature === null ? '—' : `${desk.temperature} °C`} score={desk.temperature === null ? null : parts.temperature} />
        <SensorCard icon={<WaterDropIcon />} label="Nem" value={desk.humidity === null ? '—' : `%${desk.humidity}`} score={desk.humidity === null ? null : parts.humidity} />
        <SensorCard icon={<LightModeIcon />} label="Işık (ham değer)" value={displayValue(desk.light_raw)} score={desk.light_raw === null ? null : parts.light} />
      </Box>

      <Paper sx={{ p: 3, mb: 3 }}>
        <Typography variant="h6" gutterBottom>Masa bağlantısı (QR)</Typography>
        <Typography variant="body2" color="text.secondary" sx={{ mb: 1 }}>
          Yazdırılacak QR kod bu adrese yönlendirir. IP adresi değişirse QR'ı yeniden üretin.
        </Typography>
        <TextField fullWidth size="small" value={qrLink}
          slotProps={{ htmlInput: { readOnly: true, onFocus: (event: { target: HTMLInputElement }) => event.target.select() } }}
        />
        {showDemoQr && (
          <Box component="img" src="/qr/masa-1-demo.svg"
            alt="SmartLibrary A-1 masa detayına yönlendiren QR kod"
            sx={{ width: 210, height: 210, display: 'block', mt: 2, border: 1, borderColor: 'divider' }} />
        )}
        {!showDemoQr && <Alert severity="info" sx={{ mt: 1 }}>
          Hazır demo QR'ı yalnızca 172.20.10.3:5173 adresini gösterir.
          Bu ağ için QR kodu tools/generate_qr.py ile yeniden üretin.
        </Alert>}
      </Paper>

      <CheckinPanel desk={desk} />

      <Paper sx={{ p: 3, mt: 3 }}>
        <Box sx={{ display: 'flex', justifyContent: 'space-between', alignItems: 'center', mb: 1, flexWrap: 'wrap', gap: 1 }}>
          <Typography variant="h6">Bugünkü çalışma oturumları</Typography>
          <Typography color="text.secondary">Toplam kullanım: {formatDuration(totalMinutes)}</Typography>
        </Box>
        {sessions.length === 0 ? (
          <Typography color="text.secondary">Bugün henüz oturum yok.</Typography>
        ) : (
          <Table size="small">
            <TableHead>
              <TableRow>
                <TableCell>Başlangıç</TableCell>
                <TableCell>Bitiş</TableCell>
                <TableCell>Süre</TableCell>
              </TableRow>
            </TableHead>
            <TableBody>
              {sessions.map((s) => (
                <TableRow key={s.id}>
                  <TableCell>{formatTime(s.started_at)}</TableCell>
                  <TableCell>
                    {s.ended_at ? (
                      formatTime(s.ended_at)
                    ) : (
                      <Chip size="small" label="Devam ediyor" color="error" variant="outlined" />
                    )}
                  </TableCell>
                  <TableCell>{formatDuration(s.duration_minutes)}</TableCell>
                </TableRow>
              ))}
            </TableBody>
          </Table>
        )}
      </Paper>
    </>
  )
}
