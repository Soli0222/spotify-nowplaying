package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/Soli0222/spotify-nowplaying/internal/store"
	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type browserAuthTestStore struct {
	*store.Store
	twitterState string
	miAuthID     uuid.UUID
	lookups      int
}

func (s *browserAuthTestStore) GetUserByID(context.Context, uuid.UUID) (*store.User, error) {
	return &store.User{}, nil
}

func (s *browserAuthTestStore) CreateTwitterPKCESession(_ context.Context, _ uuid.UUID, state, _ string) error {
	s.twitterState = state
	return nil
}

func (s *browserAuthTestStore) GetTwitterPKCESession(context.Context, string) (*store.TwitterPKCESession, error) {
	s.lookups++
	return nil, nil
}

func (s *browserAuthTestStore) CreateMiAuthSession(_ context.Context, _, sessionID uuid.UUID, _ string) error {
	s.miAuthID = sessionID
	return nil
}

func (s *browserAuthTestStore) GetMiAuthSession(context.Context, uuid.UUID) (*store.MiAuthSession, error) {
	s.lookups++
	return nil, nil
}

func TestTwitterAuthBindsCallbackToStartingBrowser(t *testing.T) {
	t.Setenv("BASE_URL", "https://app.example")
	t.Setenv("ENV", "production")
	t.Setenv("TWITTER_CLIENT_ID", "test-client")
	t.Setenv("TWITTER_CLIENT_SECRET", "test-secret")
	t.Setenv("TWITTER_ENABLED", "true")
	t.Setenv("TWITTER_REQUIRE_MISSKEY", "false")

	db := &browserAuthTestStore{}
	h := &TwitterAuthHandler{store: db}
	e := echo.New()
	req := httptest.NewRequest(http.MethodGet, "/api/twitter/start", nil)
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", uuid.New())
	require.NoError(t, h.StartTwitterAuth(c))
	require.Equal(t, http.StatusFound, rec.Code)

	providerURL, err := url.Parse(rec.Header().Get("Location"))
	require.NoError(t, err)
	state := providerURL.Query().Get("state")
	require.NotEmpty(t, state)
	require.Equal(t, db.twitterState, state)

	cookie := requireAuthStateCookie(t, rec, twitterOAuthStateCookie, state, 600)
	checkStateBoundCallback(t, e, h.CallbackTwitterAuth, db, cookie,
		"/api/twitter/callback?code=success&state="+url.QueryEscape(state), "invalid_state")

	// A provider denial consumes only a state that belongs to this browser.
	req = httptest.NewRequest(http.MethodGet, "/api/twitter/callback?error=access_denied&state="+url.QueryEscape(state), nil)
	req.AddCookie(cookie)
	rec = httptest.NewRecorder()
	require.NoError(t, h.CallbackTwitterAuth(e.NewContext(req, rec)))
	assert.Equal(t, "/dashboard?error=twitter_auth_denied", rec.Header().Get("Location"))
	requireAuthStateCookie(t, rec, twitterOAuthStateCookie, "", -1)
}

func TestMiAuthBindsCallbackToStartingBrowser(t *testing.T) {
	t.Setenv("BASE_URL", "https://app.example")
	t.Setenv("ENV", "production")

	db := &browserAuthTestStore{}
	h := &MiAuthHandler{store: db}
	e := echo.New()
	req := httptest.NewRequest(http.MethodPost, "/api/miauth/start", strings.NewReader(`{"instance_url":"8.8.8.8"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	c := e.NewContext(req, rec)
	c.Set("user_id", uuid.New())
	require.NoError(t, h.StartMiAuth(c))
	require.Equal(t, http.StatusOK, rec.Code)

	var start MiAuthStartResponse
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &start))
	providerURL, err := url.Parse(start.AuthURL)
	require.NoError(t, err)
	state := strings.TrimPrefix(providerURL.Path, "/miauth/")
	require.NotEqual(t, uuid.Nil, db.miAuthID)
	require.Equal(t, db.miAuthID.String(), state)

	cookie := requireAuthStateCookie(t, rec, miAuthStateCookie, state, 600)
	checkStateBoundCallback(t, e, h.CallbackMiAuth, db, cookie,
		"/api/miauth/callback?session="+url.QueryEscape(state), "invalid_session")
}

func checkStateBoundCallback(t *testing.T, e *echo.Echo, callback echo.HandlerFunc, db *browserAuthTestStore, cookie *http.Cookie, callbackURL, invalidError string) {
	t.Helper()
	for _, tc := range []struct {
		name   string
		cookie *http.Cookie
		want   string
	}{
		{"no state cookie", nil, invalidError},
		{"wrong cookie value", &http.Cookie{Name: cookie.Name, Value: strings.Repeat("0", len(cookie.Value))}, invalidError},
		{"wrong cookie name", &http.Cookie{Name: "other_oauth_state", Value: cookie.Value}, invalidError},
		{"starting browser", cookie, "session_not_found"},
		{"retry after cookie clearance", nil, invalidError},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, callbackURL, nil)
			if tc.cookie != nil {
				req.AddCookie(tc.cookie)
			}
			lookupsBefore := db.lookups
			rec := httptest.NewRecorder()
			require.NoError(t, callback(e.NewContext(req, rec)))
			assert.Equal(t, http.StatusFound, rec.Code)
			assert.Equal(t, "/dashboard?error="+tc.want, rec.Header().Get("Location"))
			if tc.cookie == cookie {
				requireAuthStateCookie(t, rec, cookie.Name, "", -1)
				assert.Equal(t, lookupsBefore+1, db.lookups)
			} else {
				assert.Empty(t, rec.Header().Values("Set-Cookie"))
				assert.Equal(t, lookupsBefore, db.lookups)
			}
		})
	}
}

func requireAuthStateCookie(t *testing.T, rec *httptest.ResponseRecorder, name, value string, maxAge int) *http.Cookie {
	t.Helper()
	cookies := rec.Result().Cookies()
	require.Len(t, cookies, 1)
	cookie := cookies[0]
	assert.Equal(t, name, cookie.Name)
	assert.Equal(t, value, cookie.Value)
	assert.Equal(t, "/", cookie.Path)
	assert.Equal(t, maxAge, cookie.MaxAge)
	assert.True(t, cookie.HttpOnly)
	assert.True(t, cookie.Secure)
	assert.Equal(t, http.SameSiteLaxMode, cookie.SameSite)
	return cookie
}
