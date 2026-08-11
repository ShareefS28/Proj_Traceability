import { useState, FormEvent } from 'react'
import { Navigate } from 'react-router-dom'
import { useAuth } from '../auth/AuthContext'
import { useToast } from '../lib/useToast'
import { useI18n } from '../i18n'
import { Input } from '../components/atoms'
import { getErrorKey } from '../lib/api'

export function LoginPage() {
  const { user, login } = useAuth()
  const { showToast } = useToast()
  const { t, lang, setLang } = useI18n()
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const [isSubmitting, setIsSubmitting] = useState(false)

  if (user) return <Navigate to="/" replace />

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault()
    setIsSubmitting(true)
    const err = await login(email, password)
    if (err) {
      const key = getErrorKey(err.code)
      showToast(t[key as keyof typeof t] || err.message, 'error')
    }
    setIsSubmitting(false)
  }

  return (
    <div className="login-page">
      <div style={{ position: 'absolute', top: 20, right: 20 }}>
        <button className="btn btn-outline" style={{ background: 'white', fontSize: 12 }} onClick={() => setLang(lang === 'en' ? 'th' : 'en')}>
          {lang === 'en' ? '🇹🇭 TH' : '🇬🇧 EN'}
        </button>
      </div>
      <div className="login-card">
        <div className="login-logo">
          <svg width="56" height="56" viewBox="0 0 36 36" fill="none" aria-hidden="true">
            <circle cx="18" cy="18" r="18" fill="#1B5E20"/>
            <path d="M18 8c-2 4-6 6-6 12a6 6 0 0012 0c0-6-4-8-6-12z" fill="#4CAF50"/>
            <path d="M18 12c-1 3-3 4-3 8a3 3 0 006 0c0-4-2-5-3-8z" fill="#A5D6A7"/>
          </svg>
          <h1>{t.loginTitle}</h1>
          <p>{t.loginSubtitle}</p>
        </div>
        <form onSubmit={handleSubmit}>
          <Input id="email" label={t.email} type="email" value={email} onChange={e => setEmail(e.target.value)} placeholder={t.emailPlaceholder} required />
          <Input id="password" label={t.password} type="password" value={password} onChange={e => setPassword(e.target.value)} placeholder={t.passwordPlaceholder} required />
          <button type="submit" className="login-btn" disabled={isSubmitting}>
            {isSubmitting ? t.signingIn : t.signIn}
          </button>
        </form>
      </div>
    </div>
  )
}
