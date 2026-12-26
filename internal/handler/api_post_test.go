package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Soli0222/spotify-nowplaying/internal/spotify"
	"github.com/Soli0222/spotify-nowplaying/internal/store"
	"github.com/labstack/echo/v4"
	"github.com/stretchr/testify/require"
)

func TestPostNowPlayingRejectsInvalidURLToken(t *testing.T) {
	e := echo.New()
	e.GET("/api/post", (&APIPostHandler{}).PostNowPlaying)
	e.GET("/api/post/:token", (&APIPostHandler{}).PostNowPlaying)

	for _, tc := range []struct {
		path string
		body string
	}{
		{"/api/post", `{"success":false,"message":"missing token"}`},
		{"/api/post/not-a-uuid", `{"success":false,"message":"invalid token"}`},
	} {
		t.Run(tc.path, func(t *testing.T) {
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, tc.path, nil))
			require.Equal(t, http.StatusBadRequest, rec.Code)
			require.JSONEq(t, tc.body, rec.Body.String())
		})
	}
}

func TestPublishNowPlayingFormatsTrackAndEpisode(t *testing.T) {
	h := &APIPostHandler{}
	track := &spotify.PlayerResponse{CurrentlyPlayingType: "track"}
	track.Item.Name = "Song"
	track.Item.Artists = []spotify.Artist{{Name: "Artist"}}
	track.Item.ExternalUrls.Spotify = "https://open.spotify.com/track/track"
	episode := &spotify.PlayerResponse{CurrentlyPlayingType: "episode"}
	episode.Item.Name = "Episode"
	episode.Item.Show.Name = "Show"
	episode.Item.ExternalUrls.Spotify = "https://open.spotify.com/episode/episode"

	for _, tc := range []struct {
		name   string
		query  string
		player *spotify.PlayerResponse
		want   PostResponse
	}{
		{"track with default target", "", track, PostResponse{
			Message: "Song / Artist\n#NowPlaying #PsrPlaying\nhttps://open.spotify.com/track/track",
			Results: map[string]string{"misskey": "not connected", "twitter": "not connected"},
		}},
		{"episode with case-insensitive target", "TwItTeR", episode, PostResponse{
			Message: "Episode / Show\n#NowPlaying\nhttps://open.spotify.com/episode/episode",
			Results: map[string]string{"twitter": "not connected"},
		}},
		{"no playback", "misskey", nil, PostResponse{Message: "nothing is playing"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			status, got := h.publishNowPlaying(t.Context(), &store.User{}, requestedPostTarget(tc.query), tc.player)
			require.Equal(t, http.StatusOK, status)
			require.Equal(t, tc.want, got)
		})
	}
}
