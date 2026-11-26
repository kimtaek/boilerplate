import { Navigate, NavLink, Outlet, Route, Routes, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { hasPermission } from './permissions';
import { useSession } from './session';
import { Dashboard } from './pages/Dashboard';
import { Login } from './pages/Login';
import { Users } from './pages/Users';
import { RouteMessage } from './pages/RouteMessage';

function ProtectedSession() {
  const { session } = useSession();
  return session.user ? <Outlet /> : <Navigate to="/login" replace />;
}
function PermissionRoute({ permission }: { permission: string }) {
  const { session } = useSession();
  return hasPermission(session.permissions, permission) ? <Outlet /> : <Navigate to="/forbidden" replace />;
}
function Layout() {
  const { t } = useTranslation();
  const { session, signOut } = useSession();
  const navigate = useNavigate();
  async function logout() {
    try { await signOut(); } catch { /* Local credentials are cleared even if the network is unavailable. */ }
    navigate('/login', { replace: true });
  }
  return <div className="app-layout">
    <a className="skip-link" href="#content">{t('app.workspace')}</a>
    <aside className="sidebar">
      <span className="brand"><span className="brand-symbol" aria-hidden="true">b</span>{t('app.name')}</span>
      <nav aria-label={t('app.navigation')}>
        {hasPermission(session.permissions, 'rbac.context') && <NavLink to="/dashboard"><span aria-hidden="true">▦</span><span>{t('nav.dashboard')}</span></NavLink>}
        {hasPermission(session.permissions, 'users.read') && <NavLink to="/users"><span aria-hidden="true">☷</span><span>{t('nav.users')}</span></NavLink>}
      </nav>
      <div className="sidebar-footer">{t('app.workspace')}</div>
    </aside>
    <div className="workspace">
      <header className="topbar"><span className="workspace-label">{t('app.workspace')}</span><div className="topbar-actions">
        <span className="user-identity"><strong>{session.user?.username}</strong><small>{session.user?.email}</small></span>
        <button type="button" onClick={() => void logout()}>{t('app.logout')}</button>
      </div></header>
      <main id="content" className="main-content"><Outlet /></main>
    </div>
  </div>;
}
export function App() {
  const { session, refresh, signOut } = useSession();
  const { t } = useTranslation();
  if (session.loading) return <main className="centered-state" role="status">{t('app.loading')}</main>;
  if (session.failed) return <main className="centered-state"><p role="alert">{t('errors.session')}</p>
    <button onClick={() => void refresh()}>{t('app.retry')}</button>
    <button onClick={() => void signOut().catch(() => {})}>{t('app.logout')}</button></main>;
  return <Routes>
    <Route path="/login" element={<Login />} />
    <Route element={<ProtectedSession />}><Route element={<Layout />}>
      <Route index element={<Navigate to="/dashboard" replace />} />
      <Route element={<PermissionRoute permission="rbac.context" />}><Route path="/dashboard" element={<Dashboard />} /></Route>
      <Route element={<PermissionRoute permission="users.read" />}><Route path="/users" element={<Users />} /></Route>
      <Route path="/forbidden" element={<RouteMessage kind="forbidden" />} />
      <Route path="*" element={<RouteMessage kind="notFound" />} />
    </Route></Route>
  </Routes>;
}
