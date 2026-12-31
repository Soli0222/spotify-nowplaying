import { useTranslation } from 'react-i18next'
import { AppMark, SettingsToolbar } from '../components/SettingsChrome'

function Login() {
  const { t } = useTranslation()

  return (
    <>
      <SettingsToolbar />
      <main className="screen-center login">
        <section className="settings-sheet login-sheet" aria-labelledby="login-title">
          <AppMark service="app" />
          <h1 id="login-title">Spotify NowPlaying</h1>
          <p>{t('app.description')}</p>
          <a className="push-button primary" href="/api/auth/spotify">
            {t('app.loginWithSpotify')}
          </a>
        </section>
      </main>
    </>
  )
}

export default Login
