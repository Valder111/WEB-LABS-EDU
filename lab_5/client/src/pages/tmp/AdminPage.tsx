import { useEffect, useState } from 'react'
import { ApiError } from '../../shared/api/http'
import { usersApi, type UserListItem } from '../../shared/api/users'

export function AdminPage() {
  const [pending, setPending] = useState(true)
  const [error, setError] = useState<string | null>(null)
  const [users, setUsers] = useState<UserListItem[] | null>(null)

  useEffect(() => {
    let cancelled = false
    async function run() {
      setPending(true)
      setError(null)
      try {
        const list = await usersApi.list()
        if (!cancelled) setUsers(list)
      } catch (err) {
        if (!cancelled) setError(err instanceof ApiError ? err.message : 'Неизвестная ошибка')
      } finally {
        if (!cancelled) setPending(false)
      }
    }
    void run()
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <section className="card">
      <header className="card__header">
        <h1 className="h1">AdminPage</h1>
      </header>

      <div className="form">
        {pending && <div className="muted">Загрузка…</div>}
        {error && <div className="alert alert--error">{error}</div>}
        {!pending && !error && (
          <>
            <div className="muted">Всего: {users?.length ?? 0}</div>
            <pre className="code">{users ? JSON.stringify(users, null, 2) : '—'}</pre>
          </>
        )}
      </div>
    </section>
  )
}

