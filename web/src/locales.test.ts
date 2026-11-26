import { createInstance } from 'i18next';
import { expect, it } from 'vitest';
import en from './locales/en.json';

it('renders English messages with their interpolation values', () => {
  const i18n = createInstance();
  void i18n.init({
    resources: { en: { translation: en } }, lng: 'en', initImmediate: false,
    interpolation: { escapeValue: false },
  });
  expect(i18n.t('users.pagination', { page: 2, pages: 4, total: 34 }))
    .toBe('Page 2 of 4 · 34 users');
  expect(i18n.t('users.deleteBody', { email: 'user@example.test' }))
    .toBe('Delete user@example.test? This also revokes their access tokens. This action cannot be undone.');
});
