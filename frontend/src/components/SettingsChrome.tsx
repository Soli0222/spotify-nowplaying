import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

export function AppMark({ service }: { service: 'app' | 'spotify' | 'misskey' | 'twitter' }) {
  return (
    <span className={`app-mark app-mark--${service}`} aria-hidden="true">
      <svg viewBox="0 0 24 24" fill="none">
        {service === 'app' && (
          <path
            d="M9 17V6.5l10-2V15M9 10l10-2M9 16.5c0 1.4-1.2 2.5-2.7 2.5S4 18.3 4 17.3s1.2-1.8 2.7-1.8c.9 0 1.7.4 2.3 1Zm10-2c0 1.4-1.2 2.5-2.7 2.5s-2.3-.7-2.3-1.7 1.2-1.8 2.7-1.8c.9 0 1.7.4 2.3 1Z"
            stroke="currentColor"
            strokeWidth="1.6"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        )}
        {service === 'spotify' && (
          <>
            <circle cx="12" cy="12" r="10" fill="currentColor" />
            <path
              className="spotify-waves"
              d="M6.5 10c3.8-1 7.7-.6 11 1.3m-10 1.4c3-.8 6.1-.5 8.8 1m-7.9 1.5c2.3-.5 4.7-.3 6.8.9"
              strokeWidth="1.45"
              strokeLinecap="round"
            />
          </>
        )}
        {service === 'misskey' && (
          <path
            d="M3 17v-6.5a2.8 2.8 0 0 1 5.6 0V17m0-6.5a2.8 2.8 0 0 1 5.6 0V17m0-4 6-5m-4.3 3.7 4.8 5.3"
            stroke="currentColor"
            strokeWidth="2"
            strokeLinecap="round"
            strokeLinejoin="round"
          />
        )}
        {service === 'twitter' && (
          <path d="M5 4h4.5L20 20h-4.5L5 4Zm14.5 0L5 20" stroke="currentColor" strokeWidth="1.4" />
        )}
      </svg>
    </span>
  )
}

export function SettingsToolbar({ children }: { children?: ReactNode }) {
  const { t, i18n } = useTranslation()

  return (
    <header className="toolbar">
      <div className="toolbar-brand">
        <AppMark service="app" />
        <span>Spotify NowPlaying</span>
      </div>
      <div className="toolbar-actions">
        <div className="language-segment" role="group" aria-label={t('language.label')}>
          <button
            type="button"
            lang="ja"
            aria-pressed={i18n.language === 'ja'}
            onClick={() => void i18n.changeLanguage('ja')}
          >
            日本語
          </button>
          <button
            type="button"
            lang="en"
            aria-label="English"
            aria-pressed={i18n.language === 'en'}
            onClick={() => void i18n.changeLanguage('en')}
          >
            EN
          </button>
        </div>
        {children}
      </div>
    </header>
  )
}

export function Loading() {
  const { t } = useTranslation()

  return (
    <div className="screen-center" role="status">
      <span className="spinner" aria-hidden="true" />
      <span className="visually-hidden">{t('messages.loading')}</span>
    </div>
  )
}
