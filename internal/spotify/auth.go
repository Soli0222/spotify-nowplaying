// Package spotify provides OAuth and playback API clients for Spotify.
package spotify

// Tokens はSpotify OAuthトークンレスポンス
type Tokens struct {
	AccessToken  string `json:"access_token"`
	TokenType    string `json:"token_type"`
	Scope        string `json:"scope"`
	ExpiresIn    int    `json:"expires_in"`
	RefreshToken string `json:"refresh_token"`
}
