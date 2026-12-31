import { useEffect, useState, type ReactNode } from 'react'
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { useSearchParams, useNavigate } from 'react-router-dom'
import { Trans, useTranslation } from 'react-i18next'
import {
  getUserInfo,
  getAppConfig,
  disconnectMisskey,
  disconnectTwitter,
  generateHeaderToken,
  disableHeaderToken,
  regenerateAPIURLToken,
  logout,
} from '../api'
import MisskeyDialog from '../components/MisskeyDialog'
import { AppMark, Loading, SettingsToolbar } from '../components/SettingsChrome'

function AccountRow({
  service,
  title,
  detail,
  instanceUrl,
  avatar,
  action,
}: {
  service: 'spotify' | 'misskey' | 'twitter'
  title: string
  detail?: string
  instanceUrl?: string
  avatar?: string
  action?: ReactNode
}) {
  return (
    <li className="account-row">
      <AppMark service={service} />
      <div className="account-info">
        <h3>{title}</h3>
        {detail && (
          <div className="account-detail">
            {avatar && <img src={avatar} width="18" height="18" alt="" />}
            <span>{detail}</span>
          </div>
        )}
        {instanceUrl && <code className="instance-url">{instanceUrl}</code>}
      </div>
      {action && <div className="account-action">{action}</div>}
    </li>
  )
}

function Dashboard() {
  const { t } = useTranslation()
  const [searchParams] = useSearchParams()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const [notice, setNotice] = useState<{ kind: 'success' | 'error'; text: string } | null>(() => {
    const error = searchParams.get('error')
    if (error) return { kind: 'error', text: `${t('messages.error')}: ${error.replace(/_/g, ' ')}` }
    const success = searchParams.get('success')
    if (!success) return null
    const message =
      success === 'misskey_connected'
        ? 'messages.misskeyConnected'
        : success === 'twitter_connected'
          ? 'messages.twitterConnected'
          : 'messages.operationSuccess'
    return { kind: 'success', text: t(message) }
  })
  const [generatedToken, setGeneratedToken] = useState<string | null>(null)

  const { data: userInfo, isLoading } = useQuery({
    queryKey: ['userInfo'],
    queryFn: getUserInfo,
  })
  const { data: appConfig, isLoading: isConfigLoading } = useQuery({
    queryKey: ['appConfig'],
    queryFn: getAppConfig,
  })

  useEffect(() => {
    if (searchParams.get('success') || searchParams.get('error')) {
      navigate('/dashboard', { replace: true })
    }
  }, [searchParams, navigate])

  const notify = (kind: 'success' | 'error', message: string) =>
    setNotice({ kind, text: t(message) })
  const notifyError = () => notify('error', 'messages.operationFailed')
  const refreshUser = () => queryClient.invalidateQueries({ queryKey: ['userInfo'] })

  const disconnectMisskeyMutation = useMutation({
    mutationFn: disconnectMisskey,
    onSuccess: async () => {
      await Promise.all([refreshUser(), queryClient.invalidateQueries({ queryKey: ['appConfig'] })])
      notify('success', 'messages.misskeyDisconnected')
    },
    onError: notifyError,
  })
  const disconnectTwitterMutation = useMutation({
    mutationFn: disconnectTwitter,
    onSuccess: async () => {
      await refreshUser()
      notify('success', 'messages.twitterDisconnected')
    },
    onError: notifyError,
  })
  const generateTokenMutation = useMutation({
    mutationFn: async () => (await generateHeaderToken()).token,
    gcTime: 0,
    onSuccess: async (token) => {
      setGeneratedToken(token)
      await refreshUser()
    },
    onError: notifyError,
  })
  const disableTokenMutation = useMutation({
    mutationFn: disableHeaderToken,
    onSuccess: async () => {
      setGeneratedToken(null)
      await refreshUser()
      notify('success', 'messages.headerTokenDisabled')
    },
    onError: notifyError,
  })
  const regenerateURLMutation = useMutation({
    mutationFn: regenerateAPIURLToken,
    onSuccess: async () => {
      await refreshUser()
      notify('success', 'messages.apiUrlTokenRegenerated')
    },
    onError: notifyError,
  })
  const logoutMutation = useMutation({
    mutationFn: logout,
    onSuccess: () => {
      queryClient.clear()
      window.location.href = '/login'
    },
    onError: notifyError,
  })

  const copyToClipboard = async (text: string) => {
    try {
      await navigator.clipboard.writeText(text)
      notify('success', 'messages.copiedToClipboard')
    } catch {
      notify('error', 'messages.clipboardError')
    }
  }

  if (isLoading || isConfigLoading) return <Loading />

  const logoutButton = (
    <button
      type="button"
      className="push-button"
      onClick={() => logoutMutation.mutate()}
      disabled={logoutMutation.isPending}
    >
      {t('app.logout')}
    </button>
  )

  if (!userInfo) {
    return (
      <>
        <SettingsToolbar>{logoutButton}</SettingsToolbar>
        <main className="settings">
          <p className="notice error" role="alert">
            {notice?.text || t('messages.errorLoadingUserInfo')}
          </p>
        </main>
      </>
    )
  }

  const apiPostUrl = `${window.location.origin}/api/post/${userInfo.api_url_token}`
  const headerEnabled = userInfo.api_header_token_enabled || Boolean(generatedToken)
  const tokenBusy = generateTokenMutation.isPending || disableTokenMutation.isPending
  const twitter = !appConfig?.twitter_available
    ? { detail: t('twitter.notAvailable') }
    : userInfo.twitter_connected
      ? {
          detail: userInfo.twitter_username
            ? `@${userInfo.twitter_username}`
            : t('status.connected'),
          avatar: userInfo.twitter_avatar_url,
          action: (
            <button
              type="button"
              className="push-button"
              onClick={() => disconnectTwitterMutation.mutate()}
              disabled={disconnectTwitterMutation.isPending}
              aria-label={t('twitter.disconnectLabel')}
            >
              {t('actions.disconnect')}
            </button>
          ),
        }
      : appConfig.twitter_eligibility?.eligible
        ? {
            detail: t('status.notConnected'),
            action: (
              <a
                className="push-button primary"
                href="/api/twitter/start"
                aria-label={t('twitter.connectLabel')}
              >
                {t('actions.connect')}
              </a>
            ),
          }
        : {
            detail: appConfig.twitter_eligibility?.reason || t('twitter.connectionNotAvailable'),
          }

  return (
    <>
      <SettingsToolbar>{logoutButton}</SettingsToolbar>
      <main className="settings">
        <div className="page-heading">
          <h1>{t('settings.title')}</h1>
          <p>{t('app.description')}</p>
        </div>

        {notice && (
          <div className={`notice ${notice.kind}`}>
            <p role={notice.kind === 'error' ? 'alert' : 'status'}>{notice.text}</p>
            <button
              type="button"
              className="dismiss-button"
              aria-label={t('actions.dismiss')}
              onClick={() => setNotice(null)}
            >
              ×
            </button>
          </div>
        )}

        <section className="settings-group" aria-labelledby="accounts-title">
          <h2 id="accounts-title">{t('settings.accounts')}</h2>
          <ul className="settings-sheet accounts">
            <AccountRow
              service="spotify"
              title="Spotify"
              detail={userInfo.spotify_display_name || userInfo.spotify_user_id}
              avatar={userInfo.spotify_image_url}
              action={<span className="connected-status">{t('status.connected')}</span>}
            />
            <AccountRow
              service="misskey"
              title="Misskey"
              detail={
                userInfo.misskey_connected
                  ? `${userInfo.misskey_username || t('misskey.unknown')}${userInfo.misskey_host ? `@${userInfo.misskey_host}` : ''}`
                  : t('status.notConnected')
              }
              avatar={userInfo.misskey_connected ? userInfo.misskey_avatar_url : undefined}
              instanceUrl={userInfo.misskey_connected ? userInfo.misskey_instance_url : undefined}
              action={
                userInfo.misskey_connected ? (
                  <button
                    type="button"
                    className="push-button"
                    onClick={() => disconnectMisskeyMutation.mutate()}
                    disabled={disconnectMisskeyMutation.isPending}
                    aria-label={t('misskey.disconnectLabel')}
                  >
                    {t('actions.disconnect')}
                  </button>
                ) : (
                  <MisskeyDialog />
                )
              }
            />
            <AccountRow service="twitter" title="X (Twitter)" {...twitter} />
          </ul>
        </section>

        <section className="settings-group" aria-labelledby="api-title">
          <h2 id="api-title">{t('api.title')}</h2>
          <div className="settings-sheet api-sheet">
            <div className="api-row">
              <h3>{t('api.urlToken.title')}</h3>
              <div className="value-line">
                <code className="code-field">{apiPostUrl}</code>
                <div className="button-row">
                  <button
                    type="button"
                    className="push-button"
                    onClick={() => void copyToClipboard(apiPostUrl)}
                    disabled={regenerateURLMutation.isPending}
                  >
                    {t('actions.copy')}
                  </button>
                  <button
                    type="button"
                    className="push-button"
                    onClick={() => regenerateURLMutation.mutate()}
                    disabled={regenerateURLMutation.isPending}
                    aria-label={t('api.urlToken.regenerateLabel')}
                  >
                    {t('api.urlToken.regenerate')}
                  </button>
                </div>
              </div>
            </div>
            <div className="api-row">
              <div className="token-line">
                <div>
                  <h3>{t('api.headerToken.title')}</h3>
                  <p className="row-caption">
                    {headerEnabled ? t('api.headerToken.enabled') : t('api.headerToken.disabled')}
                  </p>
                </div>
                <div className="button-row">
                  <button
                    type="button"
                    className="push-button"
                    onClick={() =>
                      generateTokenMutation.mutate(undefined, {
                        onSettled: () => generateTokenMutation.reset(),
                      })
                    }
                    disabled={tokenBusy}
                  >
                    {headerEnabled
                      ? t('api.headerToken.regenerate')
                      : t('api.headerToken.generate')}
                  </button>
                  {headerEnabled && (
                    <button
                      type="button"
                      className="push-button"
                      onClick={() => disableTokenMutation.mutate()}
                      disabled={tokenBusy}
                    >
                      {t('api.headerToken.disable')}
                    </button>
                  )}
                </div>
              </div>
              {generatedToken && (
                <div className="generated-token">
                  <p role="status">{t('api.headerToken.warning')}</p>
                  <div className="value-line">
                    <code className="code-field">{generatedToken}</code>
                    <div className="button-row">
                      <button
                        type="button"
                        className="push-button"
                        onClick={() => void copyToClipboard(generatedToken)}
                      >
                        {t('api.headerToken.copyToken')}
                      </button>
                      <button
                        type="button"
                        className="push-button"
                        onClick={() => setGeneratedToken(null)}
                      >
                        {t('actions.done')}
                      </button>
                    </div>
                  </div>
                </div>
              )}
            </div>
            <div className="api-row target-line">
              <h3>{t('api.target.title')}</h3>
              <div className="target-values">
                <code>?target=misskey</code>
                <span aria-hidden="true">/</span>
                <code>?target=twitter</code>
              </div>
            </div>
          </div>
          <p className="group-note">
            <Trans i18nKey="api.headerToken.description" components={{ code: <code /> }} />
          </p>
          <details className="api-examples">
            <summary>{t('api.examples.title')}</summary>
            <p>{t('api.examples.description')}</p>
            <dl>
              {(
                [
                  ['basic', ''],
                  ['misskeyOnly', '?target=misskey'],
                  ['twitterOnly', '?target=twitter'],
                ] as const
              ).map(([example, target]) => (
                <div key={example}>
                  <dt>{t(`api.examples.${example}`)}</dt>
                  <dd>
                    <code className="code-field">
                      {`curl -H "Authorization: Bearer YOUR_TOKEN" "${apiPostUrl}${target}"`}
                    </code>
                  </dd>
                </div>
              ))}
            </dl>
          </details>
        </section>
      </main>
    </>
  )
}

export default Dashboard
