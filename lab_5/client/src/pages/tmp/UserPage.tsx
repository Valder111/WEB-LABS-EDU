import { useAuth } from '../../shared/auth/AuthProvider'

export function UserPage() {
  const { me } = useAuth()

  return (
    <section className="card">
      <header className="card__header">
        <h1 className="h1">UserPage</h1>
      </header>
      <div className="form">
        <div className="muted">Текущий пользователь:</div>
        <pre className="code">{me ? JSON.stringify(me, null, 2) : '—'}</pre>
      </div>
    </section>
  )
}

