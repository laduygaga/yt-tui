package youtube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// MaxPlaylistVideos limits how much of a playlist is loaded.
const MaxPlaylistVideos = 200

const accountTimeout = 90 * time.Second

type Playlist struct {
	ID    string
	Title string
}

type flatEntry struct {
	ID        string   `json:"id"`
	Title     string   `json:"title"`
	Channel   string   `json:"channel"`
	Duration  *float64 `json:"duration"`
	ViewCount *int64   `json:"view_count"`
}

// AccountPlaylists lists the playlists of the account signed into the Chrome profile.
func AccountPlaylists(chromeProfile string) ([]Playlist, error) {
	entries, err := flatPlaylist(chromeProfile, "https://www.youtube.com/feed/playlists")
	if err != nil {
		return nil, err
	}

	// Liked videos and Watch later go first, whether or not the feed has them.
	playlists := []Playlist{{ID: "LL", Title: "Liked videos"}, {ID: "WL", Title: "Watch later"}}
	for _, e := range entries {
		if e.ID == "" || e.ID == "LL" || e.ID == "WL" {
			continue
		}
		playlists = append(playlists, Playlist{ID: e.ID, Title: e.Title})
	}
	return playlists, nil
}

// PlaylistVideos returns the playable videos of a playlist.
func PlaylistVideos(chromeProfile, playlistID string) ([]Video, error) {
	entries, err := flatPlaylist(chromeProfile, "https://www.youtube.com/playlist?list="+playlistID)
	if err != nil {
		return nil, err
	}

	var videos []Video
	for _, e := range entries {
		if e.ID == "" || e.Title == "[Private video]" || e.Title == "[Deleted video]" {
			continue
		}
		v := Video{
			ID:      e.ID,
			Title:   e.Title,
			Channel: e.Channel,
			URL:     "https://www.youtube.com/watch?v=" + e.ID,
		}
		if e.Duration != nil {
			v.Duration = strconv.Itoa(int(*e.Duration))
		}
		if e.ViewCount != nil {
			v.Views = strconv.FormatInt(*e.ViewCount, 10)
		}
		videos = append(videos, v)
	}
	return videos, nil
}

func flatPlaylist(chromeProfile, url string) ([]flatEntry, error) {
	ctx, cancel := context.WithTimeout(context.Background(), accountTimeout)
	defer cancel()

	cmd := exec.CommandContext(ctx, "yt-dlp",
		"--flat-playlist",
		"--no-warnings",
		"-I", fmt.Sprintf("1:%d", MaxPlaylistVideos),
		"--cookies-from-browser", "chrome:"+chromeProfile,
		"-J", "--", url)
	output, err := cmd.Output()
	if ctx.Err() != nil {
		return nil, fmt.Errorf("yt-dlp timeout")
	}
	if err != nil {
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			lines := strings.Split(strings.TrimSpace(string(exitErr.Stderr)), "\n")
			return nil, fmt.Errorf("yt-dlp: %s", lines[len(lines)-1])
		}
		return nil, fmt.Errorf("yt-dlp: %w", err)
	}

	var result struct {
		Entries []flatEntry `json:"entries"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return nil, fmt.Errorf("failed to parse playlist JSON: %w", err)
	}
	return result.Entries, nil
}
