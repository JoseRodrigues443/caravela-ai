package spotifydesktop

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os/exec"
	"runtime"
	"strings"
	"time"

	"caravela-ai/src/integrations"
)

// SpotifyDesktopIntegration controls the Spotify desktop app locally (no Web API keys).
type SpotifyDesktopIntegration struct {
	Name        string
	initialized bool
	dryRun      bool
}

func (s *SpotifyDesktopIntegration) GetName() string {
	if s.Name != "" {
		return s.Name
	}
	return "Spotify Desktop"
}

func (s *SpotifyDesktopIntegration) Initialize(config map[string]interface{}) error {
	if name, ok := config["name"].(string); ok {
		s.Name = name
	}
	s.initialized = true
	return nil
}

func (s *SpotifyDesktopIntegration) Validate() error {
	if !s.initialized {
		return errors.New("integration not initialized")
	}
	return nil
}

func (s *SpotifyDesktopIntegration) GetType() string {
	return "spotify_desktop"
}

func (s *SpotifyDesktopIntegration) SetDryRun(dryRun bool) {
	s.dryRun = dryRun
}

func (s *SpotifyDesktopIntegration) GetSchema() integrations.IntegrationSchema {
	return integrations.IntegrationSchema{
		Type:        "spotify_desktop",
		Name:        "Spotify Desktop",
		Description: "Play playlists in the Spotify desktop app on this machine (macOS, Linux, Windows)",
		Category:    integrations.IntegrationCategoryAutomation,
		Icon:        "spotify_desktop",
		Fields:      []integrations.IntegrationField{},
		Credentials: []integrations.IntegrationCredential{},
		Actions:     s.GetActions(),
	}
}

func (s *SpotifyDesktopIntegration) GetDefaultSettings() integrations.IntegrationSettings {
	return integrations.IntegrationSettings{
		FetchInterval:  "0",
		Enabled:        true,
		CustomSettings: map[string]interface{}{},
	}
}

func (s *SpotifyDesktopIntegration) GetSettingsSchema() integrations.IntegrationSettingsSchema {
	return integrations.IntegrationSettingsSchema{
		DefaultFetchInterval: "0",
		FetchIntervalOptions: []integrations.FetchIntervalOption{},
		CustomFields:         []integrations.IntegrationSettingsField{},
	}
}

func (s *SpotifyDesktopIntegration) ValidateSettings(map[string]interface{}) error {
	return nil
}

func (s *SpotifyDesktopIntegration) GetUsers(ctx context.Context) ([]integrations.GenericUser, error) {
	return []integrations.GenericUser{}, nil
}

func (s *SpotifyDesktopIntegration) GetIssues(ctx context.Context) ([]integrations.GenericIssue, error) {
	return []integrations.GenericIssue{}, nil
}

func (s *SpotifyDesktopIntegration) GetPullRequests(ctx context.Context) ([]integrations.GenericPullRequest, error) {
	return []integrations.GenericPullRequest{}, nil
}

func (s *SpotifyDesktopIntegration) GetWorkItems(ctx context.Context) ([]integrations.GenericWorkItem, error) {
	return []integrations.GenericWorkItem{}, nil
}

func (s *SpotifyDesktopIntegration) GetNotifications(ctx context.Context) ([]integrations.GenericNotification, error) {
	return []integrations.GenericNotification{}, nil
}

func (s *SpotifyDesktopIntegration) GetMessages(ctx context.Context) ([]integrations.GenericMessage, error) {
	return []integrations.GenericMessage{}, nil
}

func (s *SpotifyDesktopIntegration) GetChannels(ctx context.Context) ([]integrations.GenericChannel, error) {
	return []integrations.GenericChannel{}, nil
}

func (s *SpotifyDesktopIntegration) GetActions() []integrations.IntegrationAction {
	return []integrations.IntegrationAction{
		{
			ID:          "play_playlist",
			Name:        "Play playlist",
			Description: "Start playback of a playlist in Spotify Desktop using a playlist ID or Spotify URI",
			Category:    "custom",
			EntityTypes: []string{"GenericMessage", "GenericNotification", "GenericWorkItem"},
			Parameters: []integrations.ActionParameter{
				{
					Name:        "playlist_id",
					Label:       "Playlist ID or link",
					Type:        "text",
					Required:    true,
					Description: "Spotify playlist ID, full URI (spotify:playlist:…), or open.spotify.com playlist URL",
					Placeholder: "37i9dQZF1DXcBWIGoYBM5M",
				},
			},
		},
	}
}

func (s *SpotifyDesktopIntegration) ExecuteAction(ctx context.Context, actionID string, params map[string]interface{}) (*integrations.ActionResult, error) {
	if err := s.Validate(); err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	if actionID != "play_playlist" {
		return &integrations.ActionResult{Success: false, Error: fmt.Sprintf("unknown action: %s", actionID)}, nil
	}
	raw, _ := params["playlist_id"].(string)
	uri, err := normalizeSpotifyPlaylistURI(raw)
	if err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	if s.dryRun {
		return &integrations.ActionResult{
			Success: true,
			Message: fmt.Sprintf("[DRY RUN] Would play %s", uri),
			Data:    map[string]interface{}{"spotify_uri": uri},
		}, nil
	}
	if err := s.playPlaylist(ctx, uri); err != nil {
		return &integrations.ActionResult{Success: false, Error: err.Error()}, nil
	}
	return &integrations.ActionResult{
		Success: true,
		Message: "Playlist playback started",
		Data:    map[string]interface{}{"spotify_uri": uri},
	}, nil
}

func normalizeSpotifyPlaylistURI(input string) (string, error) {
	s := strings.TrimSpace(input)
	if s == "" {
		return "", errors.New("playlist_id is required")
	}
	if strings.HasPrefix(strings.ToLower(s), "spotify:playlist:") {
		return s, nil
	}
	if u, err := url.Parse(s); err == nil && u.Scheme != "" && u.Host != "" {
		host := strings.ToLower(u.Hostname())
		if strings.HasSuffix(host, "spotify.com") {
			parts := strings.Split(strings.Trim(u.Path, "/"), "/")
			for i := 0; i < len(parts)-1; i++ {
				if parts[i] == "playlist" && parts[i+1] != "" {
					id := strings.Split(parts[i+1], "?")[0]
					return "spotify:playlist:" + id, nil
				}
			}
		}
	}
	if strings.ContainsAny(s, "/:?") {
		return "", fmt.Errorf("could not parse playlist from %q", input)
	}
	return "spotify:playlist:" + s, nil
}

func (s *SpotifyDesktopIntegration) playPlaylist(_ context.Context, spotifyURI string) error {
	runCtx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	switch runtime.GOOS {
	case "darwin":
		script := fmt.Sprintf(`tell application "Spotify" to play track %q`, spotifyURI)
		cmd := exec.CommandContext(runCtx, "osascript", "-e", script)
		out, err := cmd.CombinedOutput()
		if err != nil {
			return fmt.Errorf("Spotify (macOS): %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	case "windows":
		cmd := exec.CommandContext(runCtx, "cmd", "/c", "start", "", spotifyURI)
		cmd.Stdout = nil
		cmd.Stderr = nil
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("Spotify (Windows): %w", err)
		}
		go func() { _ = cmd.Wait() }()
		return nil
	default:
		if path, err := exec.LookPath("playerctl"); err == nil && path != "" {
			cmd := exec.CommandContext(runCtx, path, "-p", "spotify", "open", spotifyURI)
			if err := cmd.Run(); err == nil {
				return nil
			}
		}
		cmd := exec.CommandContext(runCtx, "xdg-open", spotifyURI)
		if err := cmd.Start(); err != nil {
			return fmt.Errorf("Spotify (Linux): install playerctl or xdg-open, or open Spotify manually: %w", err)
		}
		go func() { _ = cmd.Wait() }()
		return nil
	}
}

func init() {
	integrations.RegisterIntegration("spotify_desktop", &SpotifyDesktopIntegration{})
}
