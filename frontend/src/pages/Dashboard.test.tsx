import { describe, it, expect, vi, beforeEach } from 'vitest'
import { fireEvent, render, screen, waitFor, within } from '../test/test-utils'
import Dashboard from './Dashboard'
import * as api from '../api'

// Mock the API module
vi.mock('../api', () => ({
  getUserInfo: vi.fn(),
  getAppConfig: vi.fn(),
  startMiAuth: vi.fn(),
  disconnectMisskey: vi.fn(),
  disconnectTwitter: vi.fn(),
  generateHeaderToken: vi.fn(),
  disableHeaderToken: vi.fn(),
  regenerateAPIURLToken: vi.fn(),
  logout: vi.fn(),
}))

const mockUserInfo: api.UserInfo = {
  id: 'user-123',
  spotify_user_id: 'spotify-456',
  spotify_display_name: 'Test User',
  spotify_image_url: 'https://example.com/avatar.jpg',
  misskey_connected: false,
  twitter_connected: false,
  api_url_token: 'test-token-abc',
  api_header_token_enabled: false,
}

const mockAppConfig: api.AppConfig = {
  twitter_available: true,
  twitter_eligibility: {
    eligible: true,
  },
}

beforeEach(() => {
  vi.clearAllMocks()
  vi.mocked(api.getUserInfo).mockResolvedValue(mockUserInfo)
  vi.mocked(api.getAppConfig).mockResolvedValue(mockAppConfig)
})

describe('Dashboard', () => {
  it('shows loading spinner initially', () => {
    // Make the API call hang
    vi.mocked(api.getUserInfo).mockImplementation(() => new Promise(() => {}))

    render(<Dashboard />)

    expect(document.querySelector('.spinner')).toBeInTheDocument()
  })

  it('renders dashboard after loading', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('Spotify NowPlaying')).toBeInTheDocument()
    })
  })

  it('displays Spotify user info', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('Test User')).toBeInTheDocument()
    })
  })

  it('shows Spotify profile image when available', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      const img = screen.getByAltText('')
      expect(img).toHaveAttribute('src', 'https://example.com/avatar.jpg')
    })
  })

  it('shows logout button', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'app.logout' })).toBeInTheDocument()
    })
  })

  it('shows language switcher buttons', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('日本語')).toBeInTheDocument()
      expect(screen.getByText('EN')).toBeInTheDocument()
    })
  })
})

describe('Dashboard - Misskey Integration', () => {
  it('opens the Misskey form and requires a hostname before starting MiAuth', async () => {
    render(<Dashboard />)

    const trigger = await screen.findByRole('button', { name: 'misskey.connectLabel' })
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
    fireEvent.click(trigger)
    const dialog = screen.getByRole('dialog', { name: 'misskey.dialogTitle' })
    const input = within(dialog).getByRole('textbox', { name: 'misskey.instance' })
    const submit = within(dialog).getByRole('button', { name: 'misskey.continue' })
    fireEvent.click(submit)
    expect(within(dialog).getByRole('alert')).toHaveTextContent('messages.enterMisskeyInstance')
    expect(api.startMiAuth).not.toHaveBeenCalled()

    vi.mocked(api.startMiAuth).mockRejectedValue(new Error('Instance unavailable'))
    fireEvent.change(input, { target: { value: '  misskey.tld  ' } })
    fireEvent.click(submit)
    expect(await within(dialog).findByRole('alert')).toHaveTextContent('Instance unavailable')
    expect(api.startMiAuth).toHaveBeenCalledWith('misskey.tld', expect.anything())

    fireEvent.click(within(dialog).getByRole('button', { name: 'actions.cancel' }))
    expect(screen.queryByRole('dialog')).not.toBeInTheDocument()
  })

  it('shows disconnect button when Misskey connected', async () => {
    vi.mocked(api.getUserInfo).mockResolvedValue({
      ...mockUserInfo,
      misskey_connected: true,
      misskey_username: 'testuser',
      misskey_instance_url: 'https://misskey.tld',
      misskey_avatar_url: 'https://misskey.tld/avatar.jpg',
      misskey_host: 'misskey.tld',
    })

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('testuser@misskey.tld')).toBeInTheDocument()
      expect(screen.getByText('https://misskey.tld')).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'misskey.disconnectLabel' })).toBeInTheDocument()
    })
  })
})

describe('Dashboard - Twitter Integration', () => {
  it('shows one status and an OAuth link when Twitter is available and eligible', async () => {
    render(<Dashboard />)

    const link = await screen.findByRole('link', { name: 'twitter.connectLabel' })
    expect(link).toHaveAttribute('href', '/api/twitter/start')
    const row = screen.getByRole('heading', { name: 'X (Twitter)' }).closest('li')!
    expect(within(row).getByText('status.notConnected')).toBeInTheDocument()
  })

  it('shows not available message when Twitter not available', async () => {
    vi.mocked(api.getAppConfig).mockResolvedValue({
      twitter_available: false,
      twitter_eligibility: { eligible: false },
    })

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('twitter.notAvailable')).toBeInTheDocument()
    })
  })

  it('shows disconnect button when Twitter connected', async () => {
    vi.mocked(api.getUserInfo).mockResolvedValue({
      ...mockUserInfo,
      twitter_connected: true,
      twitter_username: 'twitteruser',
      twitter_avatar_url: 'https://twitter.com/avatar.jpg',
    })

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('@twitteruser', { exact: false })).toBeInTheDocument()
      expect(screen.getByRole('button', { name: 'twitter.disconnectLabel' })).toBeInTheDocument()
    })
  })

  it('shows eligibility reason when not eligible', async () => {
    vi.mocked(api.getAppConfig).mockResolvedValue({
      twitter_available: true,
      twitter_eligibility: {
        eligible: false,
        reason: 'Misskey connection required',
      },
    })

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('Misskey connection required')).toBeInTheDocument()
      expect(screen.queryByRole('link', { name: 'twitter.connectLabel' })).not.toBeInTheDocument()
    })
  })
})

describe('Dashboard - API Settings', () => {
  it('shows API URL with token', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      const codeBlocks = screen.getAllByText(/test-token-abc/)
      expect(codeBlocks.length).toBeGreaterThan(0)
    })
  })

  it('shows copy button for API URL', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'actions.copy' })).toBeInTheDocument()
    })
  })

  it('shows regenerate button for API URL', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(
        screen.getByRole('button', { name: 'api.urlToken.regenerateLabel' }),
      ).toBeInTheDocument()
    })
  })

  it('shows header token status as disabled by default', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('api.headerToken.disabled')).toBeInTheDocument()
    })
  })

  it('shows generate button when header token disabled', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'api.headerToken.generate' })).toBeInTheDocument()
    })
  })

  it('shows disable button when header token enabled', async () => {
    vi.mocked(api.getUserInfo).mockResolvedValue({
      ...mockUserInfo,
      api_header_token_enabled: true,
    })

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByRole('button', { name: 'api.headerToken.disable' })).toBeInTheDocument()
      expect(
        screen.queryByRole('button', { name: 'api.headerToken.copyToken' }),
      ).not.toBeInTheDocument()
    })
  })

  it('shows a newly issued token only until the notice is closed', async () => {
    vi.mocked(api.getUserInfo).mockResolvedValue({
      ...mockUserInfo,
      api_header_token_enabled: true,
    })
    vi.mocked(api.generateHeaderToken).mockResolvedValue({ token: 'new-test-token', message: '' })

    render(<Dashboard />)
    const reissue = await screen.findByRole('button', { name: 'api.headerToken.regenerate' })
    expect(screen.queryByText('new-test-token')).not.toBeInTheDocument()
    fireEvent.click(reissue)
    expect(await screen.findByText('new-test-token')).toBeVisible()

    fireEvent.click(screen.getByRole('button', { name: 'api.headerToken.copyToken' }))
    expect(await screen.findByText('messages.copiedToClipboard')).toBeInTheDocument()
    expect(navigator.clipboard.writeText).toHaveBeenCalledWith('new-test-token')
    fireEvent.click(screen.getByRole('button', { name: 'actions.done' }))

    expect(screen.queryByText('new-test-token')).not.toBeInTheDocument()
    expect(
      screen.queryByRole('button', { name: 'api.headerToken.copyToken' }),
    ).not.toBeInTheDocument()
    expect(screen.getByText('api.headerToken.enabled')).toBeInTheDocument()
  })
})

describe('Dashboard - Usage Examples', () => {
  it('shows curl examples with token', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      const curlExamples = screen.getAllByText(/curl.*test-token-abc/)
      expect(curlExamples.length).toBe(3) // basic, misskey, twitter
    })
  })

  it('shows target parameter examples', async () => {
    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getByText('?target=misskey')).toBeVisible()
      expect(screen.getByText('?target=twitter')).toBeVisible()
    })
  })

  it('shows header token example when enabled', async () => {
    vi.mocked(api.getUserInfo).mockResolvedValue({
      ...mockUserInfo,
      api_header_token_enabled: true,
    })

    render(<Dashboard />)

    await waitFor(() => {
      expect(screen.getAllByText(/Authorization: Bearer YOUR_TOKEN/).length).toBeGreaterThan(0)
    })
  })
})
