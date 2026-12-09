import Paper from '@mui/material/Paper'
import Typography from '@mui/material/Typography'

interface Props {
  label: string
  value: string | number
  color?: string
  hint?: string
}

export default function StatCard({ label, value, color, hint }: Props) {
  return (
    <Paper sx={{ p: 2.5 }}>
      <Typography variant="body2" color="text.secondary">
        {label}
      </Typography>
      <Typography variant="h5" sx={{ fontWeight: 700, color }}>
        {value}
      </Typography>
      {hint && (
        <Typography variant="caption" color="text.secondary">
          {hint}
        </Typography>
      )}
    </Paper>
  )
}
