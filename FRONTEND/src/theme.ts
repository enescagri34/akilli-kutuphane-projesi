import { createTheme } from '@mui/material/styles'

export const theme = createTheme({
  palette: {
    mode: 'light',
    primary: { main: '#1565c0' },
    success: { main: '#2e7d32' }, // boş masa
    error: { main: '#c62828' },   // dolu masa
    warning: { main: '#f9a825' }, // şüpheli kullanım
    background: { default: '#f5f7fa' },
  },
  shape: { borderRadius: 10 },
  typography: {
    fontFamily: 'Roboto, Arial, sans-serif',
  },
})
