import { useAuth } from '../../auth/AuthContext'
import { useI18n } from '../../i18n'
import { Button } from '../atoms'

interface HeaderProps {
  title: string
}

export function Header({ title }: HeaderProps) {
  const { user, logout } = useAuth()
  const { lang, setLang, t } = useI18n()

  return (
    <header className="header">
      <h1 className="header-title">{title}</h1>
      <div className="header-right">
        <button
          className="btn btn-outline"
          onClick={() => setLang(lang === 'en' ? 'th' : 'en')}
          style={{ fontSize: 12, padding: '6px 10px' }}
        >
          {lang === 'en' ? '🇹🇭 TH' : '🇬🇧 EN'}
        </button>
        <div className="header-user">
          <div className="header-avatar" aria-hidden="true">
            {user?.name?.charAt(0).toUpperCase()}
          </div>
          <div className="header-user-info">
            <div className="name">{user?.name}</div>
            <div className="role">{user?.role?.name}</div>
          </div>
        </div>
        <Button variant="outline" onClick={logout}>{t.logout}</Button>
      </div>
    </header>
  )
}
