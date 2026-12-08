import { NavLink, Outlet } from 'react-router'
import AppBar from '@mui/material/AppBar'
import Toolbar from '@mui/material/Toolbar'
import Typography from '@mui/material/Typography'
import Button from '@mui/material/Button'
import Container from '@mui/material/Container'
import Box from '@mui/material/Box'
import LocalLibraryIcon from '@mui/icons-material/LocalLibrary'

const navButtonSx = {
  color: 'inherit',
  '&.active': { bgcolor: 'rgba(255,255,255,0.18)' },
}

export default function Layout() {
  return (
    <Box sx={{ minHeight: '100vh' }}>
      <AppBar position="sticky" elevation={0}>
        <Toolbar sx={{ gap: 1 }}>
          <LocalLibraryIcon />
          <Typography variant="h6" sx={{ flexGrow: 1, fontWeight: 700 }}>
            Akıllı Kütüphane
          </Typography>
          <Button component={NavLink} to="/" end sx={navButtonSx}>
            Öğrenci Paneli
          </Button>
          <Button component={NavLink} to="/yonetici" sx={navButtonSx}>
            Yönetici Paneli
          </Button>
        </Toolbar>
      </AppBar>
      <Container maxWidth="lg" sx={{ py: 4 }}>
        <Outlet />
      </Container>
    </Box>
  )
}
