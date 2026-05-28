import { Link } from 'react-router-dom'
import { useAuth } from '../../shared/auth/AuthProvider'

export function TmpSelectPage() {
  const { me } = useAuth()

  return (
    <section className="card">
      <header className="card__header">
        <h1 className="h1">Tmp: выбор страницы</h1>
      </header>

      <div className="form">
        <div className="muted">
          Вы вошли как <b>{me?.username}</b> ({me?.role})
        </div>
        <div className="actions">
          <Link className="btn" to="/userpage">
            UserPage (auth)
          </Link>
          <Link className="btn btn--ghost" to="/adminpage">
            AdminPage (admin / inventory_manager)
          </Link>
        </div>
      </div>
    </section>
  )
}

