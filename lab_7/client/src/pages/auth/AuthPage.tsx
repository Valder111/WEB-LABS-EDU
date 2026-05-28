import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import '../../css/auth.css'
import { ApiError } from '../../shared/api/http'
import { authApi } from '../../shared/api/auth'

export function AuthPage({ refreshMe }: { refreshMe: () => Promise<unknown> }) {
  const navigate = useNavigate()

  const [login, setLogin] = useState('')
  const [password, setPassword] = useState('')

  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setPending(true)
    setError(null)

    try {
      await authApi.login({ login, password })
      await refreshMe()
      navigate('/', { replace: true })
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
    <div className="auth-page">
      <section className="auth-card">
        <header className="auth-card__header">
          <h1 className="auth-card__title">Вход</h1>
        </header>

        <form className="auth-card__form" onSubmit={handleSubmit}>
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

          {error && <div className="alert alert--error">{error}</div>}

          <div className="actions-row">
            <button className="btn" type="submit" disabled={pending}>
              {pending ? 'Отправка…' : 'Войти'}
            </button>
            <button
              className="btn btn--secondary"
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
    </div>
  )
}
