import { FormEvent, useState } from 'react';
import { Navigate, useNavigate } from 'react-router-dom';
import { useTranslation } from 'react-i18next';
import { errorKey } from '../grpcweb';
import { useSession } from '../session';

export function Login() {
  const { t } = useTranslation();
  const { session, signIn } = useSession();
  const navigate = useNavigate();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState('');
  if (session.user) return <Navigate to="/dashboard" replace />;
  async function submit(event: FormEvent) {
    event.preventDefault(); setBusy(true); setError('');
    try {
      if (await signIn(email.trim(), password)) navigate('/dashboard', { replace: true });
      else setError('errors.session');
    } catch (error) { setError(errorKey(error)); }
    finally { setBusy(false); }
  }
  return <main className="login-screen">
    <header className="login-header"><span className="brand"><span className="brand-symbol" aria-hidden="true">b</span>{t('app.name')}</span></header>
    <section className="login-panel">
      <div className="login-intro"><h1>{t('login.title')}</h1><p>{t('login.intro')}</p></div>
      <form onSubmit={submit} className="form-stack">
        <label>{t('login.email')}<input type="email" name="email" autoComplete="username" required maxLength={254} value={email} onChange={e => setEmail(e.target.value)} /></label>
        <label>{t('login.password')}<input type="password" name="password" autoComplete="current-password" required value={password} onChange={e => setPassword(e.target.value)} /></label>
        {error && <p role="alert" className="error-message">{t(error)}</p>}
        <button className="primary full-width" type="submit" disabled={busy}>{t(busy ? 'login.pending' : 'login.submit')}</button>
      </form>
    </section>
  </main>;
}
