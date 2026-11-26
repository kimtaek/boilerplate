import i18n from 'i18next';
import { initReactI18next } from 'react-i18next';
import en from './locales/en.json';

export const resources = { en: { translation: en } };
void i18n.use(initReactI18next).init({
  resources, lng: 'en', supportedLngs: ['en'], fallbackLng: 'en',
  interpolation: { escapeValue: false }, initImmediate: false,
});
i18n.on('languageChanged', language => { document.documentElement.lang = language; });
document.documentElement.lang = i18n.language;
export default i18n;
