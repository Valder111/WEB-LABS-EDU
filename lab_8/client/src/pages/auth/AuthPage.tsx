import { useState } from 'react'
import { useNavigate } from 'react-router-dom'
import '../../css/auth.css'
import { ApiError } from '../../shared/api/http'
import { useAppDispatch } from '../../shared/store/hooks'
import { login, logout as logoutThunk } from '../../shared/store/auth/authThunks'

export function AuthPage() {
  const navigate = useNavigate()
  const dispatch = useAppDispatch()

  const [loginValue, setLoginValue] = useState('')
  const [password, setPassword] = useState('')

  const [pending, setPending] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function handleSubmit(e: React.FormEvent) {
    e.preventDefault()
    setPending(true)
    setError(null)

    try {
      await dispatch(login({ login: loginValue, password })).unwrap()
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
              value={loginValue}
              onChange={(e) => setLoginValue(e.target.value)}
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
                  await dispatch(logoutThunk()).unwrap()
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
