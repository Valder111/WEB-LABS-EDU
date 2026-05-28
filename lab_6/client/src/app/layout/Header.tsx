import { useEffect, useRef, useState } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import type { MeResponse, UserRole } from '../../shared/api/auth'
import { inventoryEditPanelHome, laborantPanelHome } from '../../shared/auth/panelNav'
import '../../css/panel.css'

function UserAvatar({ username, imgUrl }: { username: string; imgUrl?: string }) {
  const initial = (username?.[0] ?? '?').toUpperCase()
  const [imgFailed, setImgFailed] = useState(false)
  const showPhoto = Boolean(imgUrl) && !imgFailed

  useEffect(() => {
    setImgFailed(false)
  }, [imgUrl])

  return (
    <span className="user-avatar-wrap">
      <span className={`user-avatar${showPhoto ? ' user-avatar--photo' : ''}`} data-initial={initial} aria-hidden>
        {showPhoto ? (
          <img className="user-avatar__img" src={imgUrl} alt="" onError={() => setImgFailed(true)} />
        ) : (
          <span className="user-avatar__letter">{initial}</span>
        )}
      </span>
      {showPhoto && (
        <span className="user-avatar__pop" aria-hidden>
          <img src={imgUrl} alt="" />
        </span>
      )}
    </span>
  )
}

export function Header({ me, onLogout }: { me: MeResponse | null; onLogout: () => Promise<void> }) {
  const location = useLocation()
  const navigate = useNavigate()
  const [open, setOpen] = useState(false)
  const [notifOpen, setNotifOpen] = useState(false)
  const ref = useRef<HTMLDivElement>(null)
  const notifRef = useRef<HTMLDivElement>(null)
  const menuId = 'app-nav-menu'

  const isAuth = location.pathname === '/auth' || location.pathname.startsWith('/auth/')

  useEffect(() => {
    function onDoc(e: MouseEvent) {
      if (!ref.current?.contains(e.target as Node)) setOpen(false)
      if (!notifRef.current?.contains(e.target as Node)) setNotifOpen(false)
    }
    document.addEventListener('mousedown', onDoc)
    return () => document.removeEventListener('mousedown', onDoc)
  }, [])

  const editPanelPath = me ? inventoryEditPanelHome(me.role) : null
  const laborantPath = me ? laborantPanelHome(me.role) : null
  // ВРЕМЕННО СКРЫТО ИЗ ОТОБРАЖЕНИЯ — пункт «Отчёты» в меню
  // const showReportsNav = me && ['admin', 'inventory_manager', 'laborant'].includes(me.role as UserRole)
  const showWriteOffsNav = me && ['admin', 'inventory_manager'].includes(me.role as UserRole)

  if (isAuth) {
    return (
      <header className="app-header">
        <Link to="/" className="app-header__brand">
          ISIT-Инвентарь
        </Link>
      </header>
    )
  }

  return (
    <header className="app-header">
      <Link to="/" className="app-header__brand">
        ISIT-Инвентарь
      </Link>

      <div className="dropdown" ref={ref}>
        <button
          type="button"
          className="dropdown__toggle"
          aria-expanded={open ? 'true' : 'false'}
          aria-haspopup="menu"
          aria-controls={menuId}
          onClick={() => setOpen((v) => !v)}
        >
          Навигация <span aria-hidden>▾</span>
        </button>
        {open && (
          <ul className="dropdown__menu" id={menuId}>
            <li>
              <Link className="dropdown__item" to="/equipment" onClick={() => setOpen(false)}>
                Оборудование
              </Link>
            </li>
            <li>
              <Link className="dropdown__item" to="/tickets" onClick={() => setOpen(false)}>
                Заявки
              </Link>
            </li>
            <li>
              <Link className="dropdown__item" to="/documents" onClick={() => setOpen(false)}>
                Документы
              </Link>
            </li>
            {/* ВРЕМЕННО СКРЫТО ИЗ ОТОБРАЖЕНИЯ — «Отчёты» в выпадающем меню
            {showReportsNav && (
              <li>
                <Link className="dropdown__item" to="/reports" onClick={() => setOpen(false)}>
                  Отчёты
                </Link>
              </li>
            )}
            */}
            {showWriteOffsNav && (
              <li>
                <Link className="dropdown__item" to="/writeoffs" onClick={() => setOpen(false)}>
                  Списание
                </Link>
              </li>
            )}
          </ul>
        )}
      </div>

      {editPanelPath && me && (
        <Link className="btn btn--secondary btn--sm" to={editPanelPath}>
          Режим редактирования
        </Link>
      )}
      {laborantPath && me && (
        <Link className="btn btn--secondary btn--sm" to={laborantPath}>
          Панель лаборанта
        </Link>
      )}

      <div className="app-header__spacer" />

      <div className="app-header__user">
        {me ? (
          <>
            <div className="header-bell" ref={notifRef}>
              <button
                type="button"
                className="btn btn--ghost btn--sm"
                aria-expanded={notifOpen}
                onClick={() => setNotifOpen((v) => !v)}
                title="Уведомления"
              >
                Уведомления <span aria-hidden>▾</span>
              </button>
              {notifOpen && (
                <div className="notif-dropdown">
                  <div className="notif-dropdown__title">Уведомления</div>
                  <p className="muted" style={{ margin: 0, fontSize: 14 }}>
                    Пока нет уведомлений. Здесь появятся события для вашего аккаунта.
                  </p>
                </div>
              )}
            </div>

            <button
              type="button"
              className="header-profile-trigger"
              onClick={() => navigate('/profile')}
              title="Профиль"
            >
              <UserAvatar username={me.username} imgUrl={me.img_url} />
              <span className="app-header__username">{me.username}</span>
            </button>
            <button type="button" className="btn btn--ghost btn--sm" onClick={() => void onLogout()}>
              Выйти
            </button>
          </>
        ) : (
          <Link className="btn btn--secondary btn--sm" to="/auth">
            Войти
          </Link>
        )}
      </div>
    </header>
  )
}
