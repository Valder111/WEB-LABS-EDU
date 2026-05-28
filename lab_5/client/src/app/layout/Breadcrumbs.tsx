import { Link, useLocation } from 'react-router-dom'

const LABELS: Record<string, string> = {
  '/auth': 'Авторизация',
  '/tmp-mainpage': 'Tmp главная',
  '/userpage': 'UserPage',
  '/adminpage': 'AdminPage',
}

type Crumb = { href: string; label: string }

function buildCrumbs(pathname: string): Crumb[] {
  const normalized = pathname.replace(/\/+$/, '') || '/'
  if (normalized === '/') {
    return [{ href: '/', label: 'Главная' }]
  }

  const parts = normalized.split('/').filter(Boolean)
  const crumbs: Crumb[] = [{ href: '/', label: 'Главная' }]

  let acc = ''
  for (const part of parts) {
    acc += `/${part}`
    crumbs.push({ href: acc, label: LABELS[acc] ?? part })
  }

  return crumbs
}

export function Breadcrumbs() {
  const location = useLocation()
  if (location.pathname.startsWith('/auth')) return null
  const crumbs = buildCrumbs(location.pathname)

  return (
    <div className="breadcrumbs" aria-label="breadcrumbs">
      {crumbs.map((c, idx) => {
        const isLast = idx === crumbs.length - 1
        return (
          <span key={c.href} className="breadcrumbs__item">
            {idx !== 0 && <span className="breadcrumbs__sep">/</span>}
            {isLast ? (
              <span className="breadcrumbs__current">{c.label}</span>
            ) : (
              <Link to={c.href} className="breadcrumbs__link">
                {c.label}
              </Link>
            )}
          </span>
        )
      })}
    </div>
  )
}

