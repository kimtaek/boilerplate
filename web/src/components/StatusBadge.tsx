import { useTranslation } from 'react-i18next';
import { UserStatus } from '../types/proto/api/v1/common';

export function StatusBadge({ status }: { status: UserStatus }) {
  const { t } = useTranslation();
  const active = status === UserStatus.USER_STATUS_ACTIVE;
  return <span className={`status-badge ${active ? 'active' : ''}`}>
    {t(active ? 'users.active' : status === UserStatus.USER_STATUS_DISABLED ? 'users.disabled' : 'users.unknown')}
  </span>;
}
