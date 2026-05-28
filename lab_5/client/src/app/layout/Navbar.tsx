import { Link, NavLink } from 'react-router-dom'

const getNavLinkClassName = ({ isActive }: { isActive: boolean }) =>
  isActive ? 'nav__link nav__link--active' : 'nav__link'

export function Navbar() {
  return (
    <nav className="nav">
      <Link to="/tmp-mainpage" className="nav__brand">
        ISIT-Инвентарь
      </Link>
      <div className="nav__links">
        <NavLink to="/auth" className={getNavLinkClassName}>
          Авторизация
        </NavLink>
      </div>
    </nav>
  )
}

