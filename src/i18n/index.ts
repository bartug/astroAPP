import i18n from 'i18next';
import {initReactI18next} from 'react-i18next';
import {I18nManager} from 'react-native';

import en from './locales/en/common.json';
import tr from './locales/tr/common.json';
import es from './locales/es/common.json';
import de from './locales/de/common.json';
import fr from './locales/fr/common.json';
import it from './locales/it/common.json';
import ar from './locales/ar/common.json';
import fa from './locales/fa/common.json';

const resources = {
  en: {translation: en},
  tr: {translation: tr},
  es: {translation: es},
  de: {translation: de},
  fr: {translation: fr},
  it: {translation: it},
  ar: {translation: ar},
  fa: {translation: fa},
};

i18n.use(initReactI18next).init({
  resources,
  lng: 'en',
  fallbackLng: 'en',
  interpolation: {
    escapeValue: false,
  },
  react: {
    useSuspense: false,
  },
});

export const setLocale = (locale: string) => {
  i18n.changeLanguage(locale);
  const isRTL = locale === 'ar' || locale === 'fa';
  if (I18nManager.isRTL !== isRTL) {
    I18nManager.forceRTL(isRTL);
  }
};

export const supportedLocales = [
  {code: 'en', name: 'English', nativeName: 'English'},
  {code: 'tr', name: 'Turkish', nativeName: 'Türkçe'},
  {code: 'es', name: 'Spanish', nativeName: 'Español'},
  {code: 'de', name: 'German', nativeName: 'Deutsch'},
  {code: 'fr', name: 'French', nativeName: 'Français'},
  {code: 'it', name: 'Italian', nativeName: 'Italiano'},
  {code: 'ar', name: 'Arabic', nativeName: 'العربية', rtl: true},
  {code: 'fa', name: 'Persian', nativeName: 'فارسی', rtl: true},
];

export default i18n;
