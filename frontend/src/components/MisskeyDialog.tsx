import { useRef, useState, type FormEvent } from 'react'
import { useMutation } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { startMiAuth } from '../api'

export default function MisskeyDialog() {
  const { t } = useTranslation()
  const dialog = useRef<HTMLDialogElement>(null)
  const [instance, setInstance] = useState('')
  const [error, setError] = useState('')
  const miAuth = useMutation({
    mutationFn: startMiAuth,
    onSuccess: (data) => {
      window.location.href = data.auth_url
    },
    onError: (error) => setError(error.message),
  })

  const connect = (event: FormEvent<HTMLFormElement>) => {
    event.preventDefault()
    if (!instance.trim()) {
      setError(t('messages.enterMisskeyInstance'))
      return
    }
    setError('')
    miAuth.mutate(instance.trim())
  }

  return (
    <>
      <button
        type="button"
        className="push-button primary"
        aria-label={t('misskey.connectLabel')}
        aria-haspopup="dialog"
        onClick={() => {
          setInstance('')
          setError('')
          dialog.current?.showModal()
        }}
      >
        {t('actions.connect')}
      </button>
      <dialog
        ref={dialog}
        className="settings-dialog"
        aria-labelledby="misskey-dialog-title"
        aria-describedby="misskey-dialog-description"
        onCancel={(event) => {
          if (miAuth.isPending) event.preventDefault()
        }}
      >
        <form onSubmit={connect}>
          <h2 id="misskey-dialog-title">{t('misskey.dialogTitle')}</h2>
          <p id="misskey-dialog-description">{t('misskey.dialogDescription')}</p>
          <label htmlFor="misskey-instance">{t('misskey.instance')}</label>
          <input
            id="misskey-instance"
            type="text"
            inputMode="url"
            autoCapitalize="none"
            autoComplete="url"
            spellCheck={false}
            placeholder="misskey.tld"
            value={instance}
            readOnly={miAuth.isPending}
            aria-invalid={Boolean(error)}
            aria-describedby={error ? 'misskey-dialog-error' : undefined}
            onChange={(event) => {
              setInstance(event.target.value)
              setError('')
            }}
          />
          {error && (
            <p id="misskey-dialog-error" className="field-error" role="alert">
              {error}
            </p>
          )}
          <div className="button-row dialog-actions">
            <button
              type="button"
              className="push-button"
              onClick={() => dialog.current?.close()}
              disabled={miAuth.isPending}
            >
              {t('actions.cancel')}
            </button>
            <button type="submit" className="push-button primary" disabled={miAuth.isPending}>
              {miAuth.isPending ? t('misskey.connecting') : t('misskey.continue')}
            </button>
          </div>
        </form>
      </dialog>
    </>
  )
}
