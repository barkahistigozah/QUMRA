import { useState } from 'react'
import { useMutation } from '@tanstack/react-query'
import { LogIn } from 'lucide-react'
import { useNavigate } from 'react-router-dom'

import { Button } from '../../components/ui/button'
import { Input } from '../../components/ui/input'
import { useAdminAuth } from '../../hooks/useAdminAuth'
import { loginAdmin } from '../../lib/api'

export function AdminLoginPage() {
  const navigate = useNavigate()
  const auth = useAdminAuth()
  const [email, setEmail] = useState('admin@qumra.local')
  const [password, setPassword] = useState('')
  const mutation = useMutation({
    mutationFn: () => loginAdmin(email, password),
    onSuccess: (result) => {
      auth.login(result.token, result.user)
      navigate('/admin')
    },
  })

  return (
    <main className="admin-login-shell">
      <section className="admin-login-card">
        <NavBrand />
        <div>
          <p className="admin-login-label">Admin login</p>
          <h1>Masuk QUMRA Admin</h1>
          <p className="admin-login-copy">Kelola order, katalog, laporan, dan pengaturan toko dari satu dashboard.</p>
        </div>
        <form
          className="admin-form"
          onSubmit={(event) => {
            event.preventDefault()
            mutation.mutate()
          }}
        >
          <div className="field">
            <label htmlFor="admin-email">Email</label>
            <Input id="admin-email" value={email} onChange={(event) => setEmail(event.target.value)} />
          </div>
          <div className="field">
            <label htmlFor="admin-password">Password</label>
            <Input
              id="admin-password"
              type="password"
              value={password}
              onChange={(event) => setPassword(event.target.value)}
            />
          </div>
          {mutation.error ? (
            <div className="admin-error">
              {mutation.error instanceof Error ? mutation.error.message : 'Login gagal.'}
            </div>
          ) : null}
          <Button disabled={mutation.isPending || password.length === 0}>
            <LogIn data-icon="inline-start" />
            {mutation.isPending ? 'Masuk...' : 'Login'}
          </Button>
        </form>
      </section>
    </main>
  )
}

function NavBrand() {
  return (
    <div className="brand-lockup">
      <span className="brand-mark">Q</span>
      <span className="brand-text">
        <span className="brand-name">QUMRA</span>
        <span className="brand-tagline">Admin Console</span>
      </span>
    </div>
  )
}
