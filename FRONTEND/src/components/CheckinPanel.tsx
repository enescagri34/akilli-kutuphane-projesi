import { useState } from 'react'
import { useQuery, useQueryClient } from '@tanstack/react-query'
import Alert from '@mui/material/Alert'
import Box from '@mui/material/Box'
import Button from '@mui/material/Button'
import CircularProgress from '@mui/material/CircularProgress'
import Divider from '@mui/material/Divider'
import Paper from '@mui/material/Paper'
import Stack from '@mui/material/Stack'
import TextField from '@mui/material/TextField'
import Typography from '@mui/material/Typography'
import type { Desk } from '../types/desk'
import { authRequest, AUTH_KEY, currentToken, type PersonalCheckin } from '../api/auth'
import { USE_MOCK } from '../api/config'

type AuthToken = { token: string }

export default function CheckinPanel({ desk }: { desk: Desk }) {
  const client = useQueryClient()
  const [token, setToken] = useState(currentToken)
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [isRegister, setIsRegister] = useState(false)
  const [busy, setBusy] = useState(false)
  const [message, setMessage] = useState('')
  const [error, setError] = useState('')

  const { data: session, isLoading, isError: sessionError } = useQuery({
    queryKey: ['user', 'checkin', token],
    enabled: !!token && !USE_MOCK,
    queryFn: () => authRequest<PersonalCheckin | null>('/api/me/checkin', 'GET', undefined, token),
    refetchInterval: 10_000,
    retry: false,
  })

  function refresh() {
    void client.invalidateQueries({ queryKey: ['desks'] })
    void client.invalidateQueries({ queryKey: ['user', 'checkin'] })
  }

  async function action(task: () => Promise<void>) {
    setBusy(true); setError(''); setMessage('')
    try { await task(); refresh() }
    catch (e) { setError(e instanceof Error ? e.message : 'İşlem başarısız') }
    finally { setBusy(false) }
  }

  async function signIn() {
    const endpoint = isRegister ? '/api/auth/register' : '/api/auth/login'
    const { token: next } = await authRequest<AuthToken>(endpoint, 'POST', { username, password }, '')
    sessionStorage.setItem(AUTH_KEY, next)
    setToken(next); setPassword(''); setMessage('Oturum açıldı. Masayı kullanmak için sensör doğrulamasını bekleyin.')
  }

  async function signOut() {
    // Expired bearer token: local sign-out must still work.
    try { await authRequest<void>('/api/auth/logout', 'POST', undefined, token) }
    finally {
      sessionStorage.removeItem(AUTH_KEY)
      setToken(''); setMessage('Çıkış yapıldı.')
    }
  }

  async function checkIn() {
    await authRequest<PersonalCheckin>(`/api/desks/${desk.id}/checkin`, 'POST', undefined, token)
    setMessage('Masa kullanımı doğrulandı. LED bir sonraki veri senkronunda kırmızıya dönecek.')
  }

  async function checkOut() {
    await authRequest<void>(`/api/desks/${desk.id}/checkout`, 'POST', undefined, token)
    setMessage('Masa kullanımınız sonlandırıldı.')
  }

  if (USE_MOCK) return <Alert severity="info" sx={{ mt: 3 }}>Check-in yalnızca gerçek Go backend ile kullanılabilir.</Alert>
  if (desk.is_simulated) return <Alert severity="info" sx={{ mt: 3 }}>Bu masa simüle ediliyor. Kimlikli check-in yalnızca gerçek A-1 masasında etkindir.</Alert>

  const canCheckIn = desk.presence && desk.status === 'occupied' &&
    desk.display_status !== 'offline' && !desk.checkin_active
  const mine = session?.desk_id === desk.id

  return (
    <Paper sx={{ p: 3, mt: 3 }}>
      <Typography variant="h6" gutterBottom>QR masa girişi ve öğrenci oturumu</Typography>
      <Typography variant="body2" color="text.secondary" sx={{ mb: 2 }}>
        Bu sayfa masanın QR koduyla açılır. Kimlikli giriş için sensörün önce 30 saniye insan varlığını doğrulaması gerekir.
        QR bağlantısı tek başına fiziksel konum kanıtı değildir.
      </Typography>
      <Stack spacing={2}>
        {error && <Alert severity="error">{error}</Alert>}
        {message && <Alert severity="success">{message}</Alert>}
        {!token ? (
          <>
            <TextField label="Kullanıcı adı" size="small" value={username}
              onChange={event => setUsername(event.target.value)} autoComplete="username" />
            <TextField label="Şifre (en az 8 karakter)" size="small" type="password" value={password}
              onChange={event => setPassword(event.target.value)} autoComplete={isRegister ? 'new-password' : 'current-password'} />
            <Box sx={{ display: 'flex', gap: 1, flexWrap: 'wrap' }}>
              <Button variant="contained" disabled={busy || !username || !password} onClick={() => void action(signIn)}>
                {isRegister ? 'Hesap oluştur' : 'Giriş yap'}
              </Button>
              <Button disabled={busy} onClick={() => setIsRegister(value => !value)}>
                {isRegister ? 'Hesabım var' : 'Yeni hesap oluştur'}
              </Button>
            </Box>
          </>
        ) : (
          <>
            {isLoading && <CircularProgress size={22} />}
            {sessionError && <Alert severity="warning">
              Oturum doğrulanamadı. Hesaptan çıkıp tekrar giriş yapabilirsiniz.
            </Alert>}
            {session && (
              <Alert severity={session.absence_warning ? 'warning' : 'success'}>
                {session.absence_warning
                  ? 'Yaklaşık 30 dakika veya daha uzun süredir masadan uzaktasınız. Lütfen geri dönün ya da oturumu sonlandırın.'
                  : session.absent_since
                    ? 'Masadan ayrıldığınız algılandı. Oturumunuz açık, uyarı süresi takip ediliyor.'
                    : `Aktif öğrenci oturumu: Masa ${session.desk_number}`}
              </Alert>
            )}
            {session && !mine && (
              <Alert severity="info">Önce Masa {session.desk_number} üzerindeki mevcut oturumunuzu sonlandırın.</Alert>
            )}
            {!session && !canCheckIn && !sessionError && (
              <Alert severity="info">
                {desk.checkin_active
                  ? 'Bu masada başka bir kullanıcının aktif girişi var.'
                  : 'Yeni check-in için bu gerçek masanın 30 saniyelik sensör onayı tamamlanmalıdır.'}
              </Alert>
            )}
            {!session && (
              <Button variant="contained" color="success" disabled={busy || !canCheckIn || sessionError} onClick={() => void action(checkIn)}>
                Masayı kullanmaya başla
              </Button>
            )}
            {mine && (
              <Button variant="contained" color="warning" disabled={busy} onClick={() => void action(checkOut)}>
                Masadan çıkış yap
              </Button>
            )}
            <Divider />
            <Button disabled={busy} variant="outlined" sx={{ alignSelf: 'flex-start' }} onClick={() => void action(signOut)}>
              Hesaptan çık
            </Button>
          </>
        )}
      </Stack>
    </Paper>
  )
}
