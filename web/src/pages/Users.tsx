import { FormEvent, useEffect, useState } from 'react';
import { useTranslation } from 'react-i18next';
import { userClient, errorKey } from '../grpcweb';
import { hasPermission } from '../permissions';
import { useSession } from '../session';
import { UserStatus, type Metadata } from '../types/proto/api/v1/common';
import type { User } from '../types/proto/api/v1/user_service';
import { Dialog } from '../components/Dialog';
import { StatusBadge } from '../components/StatusBadge';

function UserForm({ user, writable, onClose, onSaved }: {
  user: User | null; writable: boolean; onClose: () => void; onSaved: () => void;
}) {
  const { t } = useTranslation();
  const [email, setEmail] = useState(user?.email ?? '');
  const [username, setUsername] = useState(user?.username ?? '');
  const [password, setPassword] = useState('');
  const [status, setStatus] = useState(user?.status ?? UserStatus.USER_STATUS_ACTIVE);
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  async function save(event: FormEvent) {
    event.preventDefault();
    if (!writable) return;
    setBusy(true); setError('');
    try {
      if (user) await userClient.updateUser({ id: user.id, username: username.trim(), status });
      else await userClient.createUser({ email: email.trim(), username: username.trim(), password });
      onSaved();
    } catch (error) { setError(errorKey(error)); }
    finally { setBusy(false); }
  }
  return <Dialog title={t(user ? 'users.details' : 'users.create')} busy={busy} onClose={onClose}>
    <form className="form-stack" onSubmit={save}>
      {user && <p className="muted">{t('dashboard.id')}: {user.id}</p>}
      <label>{t('dashboard.name')}<input name="username" required maxLength={100} readOnly={!writable} value={username} onChange={e => setUsername(e.target.value)} /></label>
      <label>{t('login.email')}<input name="email" type="email" required maxLength={254} readOnly={!!user || !writable} value={email} onChange={e => setEmail(e.target.value)} /></label>
      {user ? <>
        <small className="muted">{t('users.emailFixed')}</small>
        <label>{t('dashboard.status')}<select name="status" disabled={!writable} value={status} onChange={e => setStatus(e.target.value as UserStatus)}>
          <option value={UserStatus.USER_STATUS_ACTIVE}>{t('users.active')}</option><option value={UserStatus.USER_STATUS_DISABLED}>{t('users.disabled')}</option>
        </select></label>
      </> : <div><label>{t('login.password')}<input name="password" type="password" required minLength={12} autoComplete="new-password" aria-describedby="new-password-help" value={password} onChange={e => setPassword(e.target.value)} /></label><small id="new-password-help" className="muted">{t('users.passwordHelp')}</small></div>}
      {error && <p role="alert" className="error-message">{t(error)}</p>}
      <div className="dialog-actions"><button type="button" disabled={busy} onClick={onClose}>{t('app.cancel')}</button>
        {writable && <button type="submit" className="primary" disabled={busy}>{t(busy ? 'app.saving' : user ? 'app.save' : 'users.create')}</button>}
      </div>
    </form>
  </Dialog>;
}

export function Users() {
  const { t, i18n } = useTranslation();
  const { session } = useSession();
  const writable = hasPermission(session.permissions, 'users.write');
  const [page, setPage] = useState(1);
  const [limit, setLimit] = useState(10);
  const [rows, setRows] = useState<User[]>([]);
  const [meta, setMeta] = useState<Metadata>();
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState('');
  const [notice, setNotice] = useState('');
  const [revision, setRevision] = useState(0);
  const [editor, setEditor] = useState<{ user: User | null } | null>(null);
  const [opening, setOpening] = useState(false);
  const [deleting, setDeleting] = useState<User | null>(null);
  const [deleteBusy, setDeleteBusy] = useState(false);
  const [deleteError, setDeleteError] = useState('');
  useEffect(() => {
    const controller = new AbortController();
    setLoading(true); setError('');
    void userClient.listUsers({ page, limit }, { signal: controller.signal }).then(result => {
      if (!controller.signal.aborted) { setRows(result.data); setMeta(result.meta); }
    }).catch(error => {
      if (!controller.signal.aborted) setError(errorKey(error));
    }).finally(() => { if (!controller.signal.aborted) setLoading(false); });
    return () => controller.abort();
  }, [page, limit, revision]);
  async function open(user: User) {
    setOpening(true); setError(''); setNotice('');
    try {
      const response = await userClient.getUser({ id: user.id });
      if (!response.user) throw new Error('Missing user');
      setEditor({ user: response.user });
    } catch (error) { setError(errorKey(error)); }
    finally { setOpening(false); }
  }
  async function remove() {
    if (!deleting || !writable) return;
    setDeleteBusy(true); setDeleteError('');
    try {
      await userClient.deleteUser({ id: deleting.id });
      setDeleting(null); setNotice('users.deleted');
      if (rows.length === 1 && page > 1) setPage(page - 1);
      else setRevision(revision + 1);
    } catch (error) { setDeleteError(errorKey(error)); }
    finally { setDeleteBusy(false); }
  }
  return <>
    <div className="page-heading"><div><h1>{t('nav.users')}</h1><p>{t('users.intro')}</p></div>
      {writable && <button className="primary" onClick={() => { setEditor({ user: null }); setNotice(''); }}>{t('users.create')}</button>}
    </div>
    {!writable && <p className="muted">{t('users.readOnly')}</p>}
    {notice && <p className="success-message" role="status">{t(notice)}</p>}
    <section className="panel table-panel" aria-label={t('users.list')} aria-busy={loading}>
      <div className="table-toolbar"><h2>{t('users.list')}</h2><label className="page-size">{t('users.pageSize')}
        <select value={limit} disabled={loading} onChange={event => { setLimit(Number(event.target.value)); setPage(1); }}>{[10, 20, 50].map(n => <option key={n}>{n}</option>)}</select>
      </label></div>
      {error ? <div className="table-state"><p role="alert" className="error-message">{t(error)}</p><button onClick={() => setRevision(revision + 1)}>{t('app.retry')}</button></div>
        : loading ? <p className="table-state" role="status">{t('app.loading')}</p>
        : <div className="table-scroll"><table>
          <thead><tr><th scope="col">{t('dashboard.id')}</th><th scope="col">{t('dashboard.name')}</th><th scope="col">{t('dashboard.email')}</th><th scope="col">{t('dashboard.status')}</th><th scope="col">{t('users.created')}</th><th scope="col"><span className="sr-only">{t('users.details')}</span></th></tr></thead>
          <tbody>{rows.length ? rows.map(user => <tr key={user.id}>
            <td className="muted">{user.id}</td><td className="username-cell">{user.username}</td><td>{user.email}</td><td><StatusBadge status={user.status} /></td>
            <td>{new Intl.DateTimeFormat(i18n.language, { dateStyle: 'medium' }).format(new Date(user.createdTs * 1000))}</td>
            <td className="row-actions"><button disabled={opening} onClick={() => void open(user)}>{t('users.view')}</button>
              {writable && <button className="danger-quiet" onClick={() => { setDeleting(user); setDeleteError(''); }}>{t('users.delete')}</button>}
            </td>
          </tr>) : <tr><td colSpan={6} className="table-state">{t('users.empty')}</td></tr>}</tbody>
        </table></div>}
      <div className="pagination"><span>{meta && t('users.pagination', { page: meta.currentPage, pages: Math.max(1, meta.totalPage), total: meta.totalItem })}</span>
        <div><button disabled={loading || !!error || page <= 1} onClick={() => setPage(page - 1)}>{t('users.previous')}</button>
          <button disabled={loading || !!error || !meta || page >= meta.totalPage} onClick={() => setPage(page + 1)}>{t('users.next')}</button></div>
      </div>
    </section>
    {editor && <UserForm user={editor.user} writable={writable} onClose={() => setEditor(null)} onSaved={() => {
      const creating = !editor.user;
      setEditor(null); setNotice('users.saved');
      if (creating && page !== 1) setPage(1); else setRevision(revision + 1);
    }} />}
    {deleting && <Dialog title={t('users.deleteTitle')} busy={deleteBusy} onClose={() => setDeleting(null)}>
      <p>{t('users.deleteBody', { email: deleting.email })}</p>
      {deleteError && <p role="alert" className="error-message">{t(deleteError)}</p>}
      <div className="dialog-actions"><button disabled={deleteBusy} onClick={() => setDeleting(null)}>{t('app.cancel')}</button>
        <button className="danger" disabled={deleteBusy} onClick={() => void remove()}>{t(deleteBusy ? 'users.deleting' : 'users.deleteConfirm')}</button></div>
    </Dialog>}
  </>;
}
