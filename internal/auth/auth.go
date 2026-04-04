package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"google.golang.org/api/drive/v3"
)

// Config holds the OAuth2 client credentials.
type Config struct {
	ClientID     string
	ClientSecret string
}

func oauthConfig(cfg Config) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     cfg.ClientID,
		ClientSecret: cfg.ClientSecret,
		Scopes:       []string{drive.DriveScope},
		Endpoint:     google.Endpoint,
	}
}

// tokenPath returns the path to the cached token file for the given profile.
func tokenPath(profile string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "md2g", profile, "token.json"), nil
}

// loadToken reads a cached token from disk.
func loadToken(path string) (*oauth2.Token, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var tok oauth2.Token
	if err := json.NewDecoder(f).Decode(&tok); err != nil {
		return nil, err
	}
	return &tok, nil
}

// saveToken writes a token to disk, creating parent directories as needed.
func saveToken(path string, tok *oauth2.Token) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(tok)
}

// openBrowser attempts to open a URL in the default browser.
func openBrowser(url string) {
	var cmd string
	var args []string
	switch runtime.GOOS {
	case "darwin":
		cmd = "open"
		args = []string{url}
	case "windows":
		cmd = "rundll32"
		args = []string{"url.dll,FileProtocolHandler", url}
	default:
		cmd = "xdg-open"
		args = []string{url}
	}
	_ = exec.Command(cmd, args...).Start()
}

// NewHTTPClient returns an authenticated *http.Client for the given profile.
// On first use it runs the OAuth2 browser flow and caches the token.
// On subsequent calls it loads and auto-refreshes the cached token.
func NewHTTPClient(ctx context.Context, cfg Config, profile string) (*http.Client, error) {
	oauthCfg := oauthConfig(cfg)

	tokPath, err := tokenPath(profile)
	if err != nil {
		return nil, fmt.Errorf("resolving token path: %w", err)
	}

	tok, err := loadToken(tokPath)
	if err != nil {
		// No cached token — run the browser flow.
		tok, err = runBrowserFlow(ctx, oauthCfg)
		if err != nil {
			return nil, fmt.Errorf("authentication failed: %w", err)
		}
		if err := saveToken(tokPath, tok); err != nil {
			return nil, fmt.Errorf("saving token: %w", err)
		}
	}

	// TokenSource handles silent refresh when the access token expires.
	// If the cached token is already expired, refresh it now and persist the
	// new token so the next run doesn't need to hit the network again.
	ts := oauthCfg.TokenSource(ctx, tok)
	if !tok.Valid() {
		newTok, err := ts.Token()
		if err != nil {
			return nil, fmt.Errorf("refreshing token: %w", err)
		}
		if err := saveToken(tokPath, newTok); err != nil {
			return nil, fmt.Errorf("saving refreshed token: %w", err)
		}
	}

	return oauth2.NewClient(ctx, ts), nil
}

// runBrowserFlow starts a local HTTP server, opens the browser to the consent
// URL, waits for the redirect with the auth code, and exchanges it for a token.
func runBrowserFlow(ctx context.Context, cfg *oauth2.Config) (*oauth2.Token, error) {
	// Pick a random free port.
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, fmt.Errorf("starting local server: %w", err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	redirectURL := fmt.Sprintf("http://127.0.0.1:%d/callback", port)
	cfg.RedirectURL = redirectURL

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	srv := &http.Server{Handler: mux}

	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		code := r.URL.Query().Get("code")
		if code == "" {
			errMsg := r.URL.Query().Get("error")
			http.Error(w, "Authorization failed: "+errMsg, http.StatusBadRequest)
			errCh <- fmt.Errorf("authorization denied: %s", errMsg)
			return
		}
		fmt.Fprintln(w, "<html><body><p>Authorization successful. You can close this tab.</p></body></html>")
		codeCh <- code
	})

	go func() {
		if err := srv.Serve(listener); err != nil && err != http.ErrServerClosed {
			errCh <- err
		}
	}()
	defer srv.Shutdown(ctx)

	authURL := cfg.AuthCodeURL("state", oauth2.AccessTypeOffline)
	fmt.Printf("Opening browser for Google authorization...\nIf the browser does not open, visit:\n\n  %s\n\n", authURL)
	openBrowser(authURL)

	select {
	case code := <-codeCh:
		tok, err := cfg.Exchange(ctx, code)
		if err != nil {
			return nil, fmt.Errorf("exchanging auth code: %w", err)
		}
		return tok, nil
	case err := <-errCh:
		return nil, err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}
