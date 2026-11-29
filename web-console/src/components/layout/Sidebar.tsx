import { NavLink } from 'react-router-dom'
import { useTranslation } from 'react-i18next'
import {
  LayoutDashboard,
  Folder,
  Users,
  ShieldCheck,
  ScrollText,
  KeyRound,
  Settings,
} from 'lucide-react'

const routes = [
  { path: '/dashboard', icon: LayoutDashboard, label: 'nav.dashboard' },
  { path: '/buckets', icon: Folder, label: 'nav.buckets' },
  { path: '/users', icon: Users, label: 'nav.users' },
  { path: '/groups', icon: ShieldCheck, label: 'nav.groups' },
  { path: '/policies', icon: ScrollText, label: 'nav.policies' },
  { path: '/access-keys', icon: KeyRound, label: 'nav.accessKeys' },
  { path: '/settings', icon: Settings, label: 'nav.settings' },
]

export function Sidebar() {
  const { t } = useTranslation()

  return (
    <aside className="sidebar">
      <div className="sidebar-header">
        <h1 className="sidebar-logo">MinIO Yu</h1>
      </div>
      <nav className="sidebar-nav">
        {routes.map((r) => (
          <NavLink key={r.path} to={r.path} className="sidebar-link">
            <r.icon className="sidebar-icon" />
            {t(r.label)}
          </NavLink>
        ))}
      </nav>
    </aside>
  )
}
