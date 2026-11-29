import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import zh from './zh.json'
import zhIam from './zh-iam.json'
import en from './en.json'
import enIam from './en-iam.json'

const resources = {
  zh: { translation: { ...zh, ...zhIam } },
  en: { translation: { ...en, ...enIam } },
}

i18n.use(initReactI18next).init({
  resources,
  lng: 'zh',
  fallbackLng: 'en',
  interpolation: { escapeValue: false },
})

export default i18n
