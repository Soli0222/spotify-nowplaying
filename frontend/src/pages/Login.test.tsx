import { describe, it, expect } from 'vitest'
import { render, screen } from '../test/test-utils'
import Login from './Login'

describe('Login', () => {
  it('renders the Spotify NowPlaying title', () => {
    render(<Login />)

    expect(
      screen.getByRole('heading', { name: 'Spotify NowPlaying', level: 1 }),
    ).toBeInTheDocument()
  })

  it('offers a language selector before login', () => {
    render(<Login />)

    const language = screen.getByRole('group', { name: 'language.label' })
    expect(language).toBeInTheDocument()
    expect(screen.getByRole('button', { name: '日本語' })).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button', { name: 'English' })).toHaveAttribute('aria-pressed', 'false')
  })

  it('renders the description text', () => {
    render(<Login />)

    // The translation key is returned as-is due to mocking
    expect(screen.getByText('app.description')).toBeInTheDocument()
  })

  it('links to Spotify auth', () => {
    render(<Login />)

    const link = screen.getByRole('link', { name: 'app.loginWithSpotify' })
    expect(link).toHaveAttribute('href', '/api/auth/spotify')
  })
})
