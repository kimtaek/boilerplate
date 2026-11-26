import { Link } from 'react-router-dom';
import { useTranslation } from 'react-i18next';

export function RouteMessage({ kind }: { kind: 'forbidden' | 'notFound' }) {
  const { t } = useTranslation();
  return <section className="route-message"><span className="route-code" aria-hidden="true">{kind === 'forbidden' ? '403' : '404'}</span>
    <h1>{t(`${kind}.title`)}</h1><p>{t(`${kind}.body`)}</p><Link className="button primary" to="/dashboard">{t('app.back')}</Link>
  </section>;
}
