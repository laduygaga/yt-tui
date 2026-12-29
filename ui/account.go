package ui

import (
	"fmt"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"yt-tui/youtube"
)

const (
	ytLoadingText = "Loading YouTube playlist..."
	// Lines of the playlists menu that are not playlist entries.
	playlistMenuChrome = 13
)

type accountPlaylistsMsg struct {
	playlists []youtube.Playlist
	err       error
}

type accountVideosMsg struct {
	playlistID string
	videos     []youtube.Video
	err        error
}

func (m *Model) loadAccountPlaylists() tea.Cmd {
	if m.cfg.ChromeProfile == "" || m.ytListLoading {
		return nil
	}
	m.ytListLoading = true
	m.ytListError = ""
	profile := m.cfg.ChromeProfile
	return func() tea.Msg {
		playlists, err := youtube.AccountPlaylists(profile)
		return accountPlaylistsMsg{playlists: playlists, err: err}
	}
}

// openAccountPlaylist shows a YouTube playlist. It is read-only, so it has its
// own view, apart from the local playlists that can be edited.
func (m *Model) openAccountPlaylist(playlist youtube.Playlist) tea.Cmd {
	m.showPlaylists = false
	m.view = "youtube"
	m.currentPlaylist = playlist.Title
	m.ytPlaylistID = playlist.ID
	m.setVideos(nil)
	m.selectedIdx = 0
	m.scrollIdx = 0
	m.mode = "normal"
	m.loading = true
	m.loadingText = ytLoadingText

	profile := m.cfg.ChromeProfile
	return func() tea.Msg {
		videos, err := youtube.PlaylistVideos(profile, playlist.ID)
		return accountVideosMsg{playlistID: playlist.ID, videos: videos, err: err}
	}
}

func (m *Model) showAccountVideos(msg accountVideosMsg) tea.Cmd {
	stale := m.view != "youtube" || m.ytPlaylistID != msg.playlistID
	if m.loadingText == ytLoadingText {
		m.loading = false
	}
	if stale {
		return nil
	}

	m.setVideos(msg.videos)
	m.selectedIdx = 0
	m.scrollIdx = 0
	if msg.err == nil {
		return nil
	}
	m.statusMsg = "Failed to load playlist: " + msg.err.Error()
	return tea.Tick(statusTimeoutLong, func(t time.Time) tea.Msg {
		return clearStatusMsg{}
	})
}

func (m *Model) playlistCount() int {
	return len(m.playlists) + len(m.ytPlaylists)
}

func (m *Model) visiblePlaylists() int {
	if n := m.height - playlistMenuChrome; n > 1 {
		return n
	}
	return 1
}

func (m *Model) playlistsView() string {
	lines := []string{
		titleStyle.Render("Playlists"),
		"",
		secondaryStyle.Render("Select a playlist:"),
		"",
	}

	nameWidth := m.width - 16
	if nameWidth < 10 {
		nameWidth = 10
	}
	end := m.scrollIdx + m.visiblePlaylists()

	for i := m.scrollIdx; i < end && i < m.playlistCount(); i++ {
		var name, detail string
		if i < len(m.playlists) {
			name = m.playlists[i]
			videos, _ := m.store.GetPlaylist(name)
			detail = fmt.Sprintf("  %d videos", len(videos))
		} else {
			if i == len(m.playlists) {
				lines = append(lines, titleStyle.Render("YouTube"))
			}
			name = m.ytPlaylists[i-len(m.playlists)].Title
		}

		name = ansi.Truncate(name, nameWidth, "...")
		if i == m.selectedIdx {
			lines = append(lines, selectedStyle.Render("▶ "+name)+secondaryStyle.Render(detail))
		} else {
			lines = append(lines, normalStyle.Render("  "+name)+secondaryStyle.Render(detail))
		}
	}

	status := ""
	switch {
	case m.cfg.ChromeProfile == "":
		status = "Set YT_TUI_CHROME_PROFILE to see your YouTube playlists"
	case m.ytListLoading:
		status = "» Loading YouTube playlists..."
	case m.ytListError != "":
		status = "YouTube: " + m.ytListError
	}

	help := "P/q/h/esc: back  j/k: navigate  Enter: select  r: reload YouTube"
	lines = append(lines, "", yellowStyle.Render(ansi.Truncate(status, nameWidth, "...")), secondaryStyle.Render(help))

	m.ensureWidthStyles()
	return m.cachedPlaylistBorder.Render(strings.Join(lines, "\n"))
}
