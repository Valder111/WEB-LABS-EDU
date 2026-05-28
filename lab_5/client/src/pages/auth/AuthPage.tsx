import { useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import { ApiError } from '../../shared/api/http'
import { authApi, type UserRole } from '../../shared/api/auth'
import { useAuth } from '../../shared/auth/AuthProvider'

type Mode = 'login' | 'register'

export function AuthPage() {
  const [mode, setMode] = useState<Mode>('login')
  const navigate = useNavigate()
  const { refreshMe } = useAuth()

  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')

  const [username, setUsername] = useState('')
  const [email, setEmail] = useState('')
  const [role, setRole] = useState<UserRole>('user')

  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const title = useMemo(() => (mode === 'login' ? 'Вход' : 'Регистрация'), [mode])

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setPending(true)
    setError(null)

    try {
      if (mode === 'login') {
        await authApi.login({ login, password })
      } else {
        await authApi.register({ username, email, password, role })
      }
      await refreshMe()
      navigate('/tmp-mainpage', { replace: true })
    } catch (err) {
      if (err instanceof ApiError) {
        setError(err.field ? `${err.message} (поле: ${err.field})` : err.message)
      } else {
        setError('Неизвестная ошибка')
      }
    } finally {
      setPending(false)
    }
  }

  return (
    <section className="card">
      <header className="card__header">
        <h1 className="h1">{title}</h1>
        <div className="segmented">
          <button
            type="button"
            className={mode === 'login' ? 'segmented__btn segmented__btn--active' : 'segmented__btn'}
            onClick={() => setMode('login')}
          >
            Вход
          </button>
          <button
            type="button"
            className={
              mode === 'register' ? 'segmented__btn segmented__btn--active' : 'segmented__btn'
            }
            onClick={() => setMode('register')}
          >
            Регистрация
          </button>
        </div>
      </header>

      <form className="form" onSubmit={handleSubmit}>
        {mode === 'login' ? (
          <>
            <label className="field">
              <div className="field__label">Логин (email или username)</div>
              <input
                className="input"
                value={login}
                onChange={(e) => setLogin(e.target.value)}
                autoComplete="username"
                required
              />
            </label>
            <label className="field">
              <div className="field__label">Пароль</div>
              <input
                className="input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="current-password"
                required
              />
            </label>
          </>
        ) : (
          <>
            <label className="field">
              <div className="field__label">Username</div>
              <input
                className="input"
                value={username}
                onChange={(e) => setUsername(e.target.value)}
                autoComplete="username"
                required
                minLength={3}
              />
            </label>
            <label className="field">
              <div className="field__label">Email</div>
              <input
                className="input"
                type="email"
                value={email}
                onChange={(e) => setEmail(e.target.value)}
                autoComplete="email"
                required
              />
            </label>
            <label className="field">
              <div className="field__label">Пароль</div>
              <input
                className="input"
                type="password"
                value={password}
                onChange={(e) => setPassword(e.target.value)}
                autoComplete="new-password"
                required
                minLength={6}
              />
            </label>
            <label className="field">
              <div className="field__label">Роль</div>
              <select className="input" value={role} onChange={(e) => setRole(e.target.value as UserRole)}>
                <option value="user">user</option>
                <option value="laborant">laborant</option>
                <option value="inventory_manager">inventory_manager</option>
                <option value="admin">admin</option>
              </select>
            </label>
          </>
        )}

        {error && <div className="alert alert--error">{error}</div>}

        <div className="actions">
          <button className="btn" type="submit" disabled={pending}>
            {pending ? 'Отправка…' : mode === 'login' ? 'Войти' : 'Зарегистрироваться'}
          </button>
          <button
            className="btn btn--ghost"
            type="button"
            disabled={pending}
            onClick={async () => {
              setPending(true)
              setError(null)
              try {
                await authApi.logout()
                await refreshMe()
              } catch (err) {
                setError(err instanceof ApiError ? err.message : 'Неизвестная ошибка')
              } finally {
                setPending(false)
              }
            }}
          >
            Выйти
          </button>
        </div>
      </form>
    </section>
  )
}

