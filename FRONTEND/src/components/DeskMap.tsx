import { Link } from 'react-router'
import Box from '@mui/material/Box'
import Paper from '@mui/material/Paper'
import Tooltip from '@mui/material/Tooltip'
import Typography from '@mui/material/Typography'
import type { Desk, DeskStatus } from '../types/desk'

const STATUS_INFO: Record<DeskStatus, { label: string; bg: string; text: string }> = {
  empty: { label: 'Boş', bg: 'success.main', text: 'common.white' },
  occupied: { label: 'Dolu', bg: 'error.main', text: 'common.white' },
  grace: { label: 'Kısa süreli ayrıldı', bg: 'warning.main', text: 'rgba(0,0,0,0.87)' },
}

const displayValue = (value: number | null) => (value === null ? '—' : String(value))

function DeskTile({ desk }: { desk: Desk }) {
  const info = STATUS_INFO[desk.status]
  return (
    <Tooltip
      arrow
      title={
        <Box sx={{ p: 0.5 }}>
          <Typography variant="subtitle2">
            Masa {desk.desk_number} · {info.label}
          </Typography>
          <Typography variant="body2">Sıcaklık: {desk.temperature === null ? '—' : `${desk.temperature} °C`}</Typography>
          <Typography variant="body2">Nem: {desk.humidity === null ? '—' : `%${desk.humidity}`}</Typography>
          <Typography variant="body2">Işık (ham): {displayValue(desk.light_raw)}</Typography>
          <Typography variant="caption">Detay için tıkla</Typography>
        </Box>
      }
    >
      <Box
        component={Link}
        to={`/masa/${desk.id}`}
        sx={{
          bgcolor: info.bg,
          color: info.text,
          borderRadius: 2,
          aspectRatio: '1 / 1',
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
          fontWeight: 700,
          fontSize: 14,
          textDecoration: 'none',
          cursor: 'pointer',
          transition: 'background-color 0.4s, transform 0.15s',
          '&:hover': { transform: 'scale(1.08)' },
        }}
      >
        {desk.desk_number}
      </Box>
    </Tooltip>
  )
}

function Legend() {
  return (
    <Box sx={{ display: 'flex', gap: 3, flexWrap: 'wrap', mb: 2 }}>
      {Object.values(STATUS_INFO).map((s) => (
        <Box key={s.label} sx={{ display: 'flex', alignItems: 'center', gap: 1 }}>
          <Box sx={{ width: 14, height: 14, borderRadius: '50%', bgcolor: s.bg }} />
          <Typography variant="body2">{s.label}</Typography>
        </Box>
      ))}
    </Box>
  )
}

export default function DeskMap({ desks }: { desks: Desk[] }) {
  const zones = [...new Set(desks.map((d) => d.zone))]
  return (
    <>
      <Legend />
      <Box sx={{ display: 'grid', gap: 2, gridTemplateColumns: { xs: '1fr', md: 'repeat(3, 1fr)' } }}>
        {zones.map((zone) => (
          <Paper key={zone} sx={{ p: 2 }}>
            <Typography variant="subtitle1" sx={{ fontWeight: 700, mb: 1.5 }}>
              {zone} Bölgesi
            </Typography>
            <Box sx={{ display: 'grid', gap: 1, gridTemplateColumns: 'repeat(5, 1fr)' }}>
              {desks
                .filter((d) => d.zone === zone)
                .map((desk) => (
                  <DeskTile key={desk.id} desk={desk} />
                ))}
            </Box>
          </Paper>
        ))}
      </Box>
    </>
  )
}
