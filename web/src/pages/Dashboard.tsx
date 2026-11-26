import { useTranslation } from 'react-i18next';
import { useSession } from '../session';
import { StatusBadge } from '../components/StatusBadge';

export function Dashboard() {
  const { t } = useTranslation();
  const { session, refresh } = useSession();
  const user = session.user!;
  return <>
    <div className="page-heading"><div><h1>{t('nav.dashboard')}</h1><p>{t('dashboard.intro')}</p></div>
      <button onClick={() => void refresh()}>{t('dashboard.refresh')}</button>
    </div>
    <div className="dashboard-grid">
      <section className="panel account-panel"><h2>{t('dashboard.account')}</h2>
        <div className="account-name"><span className="avatar" aria-hidden="true">{user.username.slice(0, 1).toUpperCase()}</span><strong>{user.username}</strong></div>
        <dl className="details-list">
          <div><dt>{t('dashboard.id')}</dt><dd>{user.id}</dd></div>
          <div><dt>{t('dashboard.email')}</dt><dd>{user.email}</dd></div>
          <div><dt>{t('dashboard.status')}</dt><dd><StatusBadge status={user.status} /></dd></div>
        </dl>
      </section>
      <section className="panel"><h2>{t('dashboard.permissions')}</h2>
        {session.permissions.length ? <ul className="permission-list">{session.permissions.map(permission => <li key={permission}>
          <span className="permission-mark" aria-hidden="true">✓</span>{permission === '*' ? t('dashboard.all') : permission}
        </li>)}</ul> : <p className="muted">{t('dashboard.none')}</p>}
      </section>
    </div>
  </>;
}
