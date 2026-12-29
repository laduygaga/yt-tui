package ui

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"yt-tui/config"
	"yt-tui/player"
	"yt-tui/storage"
	"yt-tui/youtube"
)

type searchResultMsg struct {
	videos []youtube.Video
	err    error
}

type playResultMsg struct {
	url   string
	video youtube.Video
	mode  player.Mode
	err   error
	queue *playQueue // nil keeps the current queue
}

type transcriptResultMsg struct {
	transcript *youtube.Transcript
	err        error
}

func (m *Model) searchVideos(query string) tea.Cmd {
	m.view = "main"
	m.loading = true
	m.loadingText = "Searching " + query + "..."
	m.selectedIdx = 0
	m.scrollIdx = 0
	m.mainSelected = 0
	m.mainScroll = 0
	m.setVideos([]youtube.Video{})
	m.playAttempt = 0
	m.playStartTime = time.Time{}
	return func() tea.Msg {
		videos, err := youtube.Search(query, m.cfg.MaxResults)
		return searchResultMsg{videos: videos, err: err}
	}
}

func pageURL(video youtube.Video) string {
	// Prefer the ID: older history entries hold an expiring audio stream URL.
	if video.ID != "" {
		return "https://www.youtube.com/watch?v=" + video.ID
	}
	return video.URL
}

func (m *Model) playVideo(video youtube.Video, mode player.Mode) tea.Cmd {
	return func() tea.Msg {
		url := pageURL(video)

		if mode != player.Audio {
			return playResultMsg{url: url, video: video, mode: mode}
		}

		streamURL, err := youtube.GetStreamURL(url, m.cfg.ChromeProfile)
		if err != nil {
			return playResultMsg{video: video, err: err}
		}

		return playResultMsg{url: streamURL, video: video}
	}
}

type foregroundDoneMsg struct {
	video youtube.Video
	err   error
}

// playInTerminal hides the app while the player draws in the whole terminal.
func (m *Model) playInTerminal(media player.Media, video youtube.Video) tea.Cmd {
	cmd := player.ForegroundCommand(media, m.cfg.Player)
	return tea.ExecProcess(cmd, func(err error) tea.Msg {
		return foregroundDoneMsg{video: video, err: player.PlayError(err)}
	})
}

func (m *Model) loadHistory() tea.Cmd {
	return func() tea.Msg {
		history, err := m.store.GetHistory()
		if err != nil {
			return searchResultMsg{videos: nil, err: err}
		}
		if len(history) == 0 {
			path := filepath.Join(m.cfg.DataDir, "history.json")
			info, _ := os.Stat(path)
			if info != nil && info.Size() > 10 {
				return searchResultMsg{videos: nil, err: fmt.Errorf("loaded 0 items from %dB file", info.Size())}
			}
			return searchResultMsg{videos: []youtube.Video{}, err: nil}
		}
		var videos []youtube.Video
		for _, h := range history {
			videos = append(videos, h.Video)
		}
		return searchResultMsg{videos: videos, err: nil}
	}
}

func (m *Model) loadTranscript(videoID string) tea.Cmd {
	return func() tea.Msg {
		cached, err := m.store.GetTranscript(videoID)
		if err == nil && cached != nil {
			return transcriptResultMsg{transcript: cached, err: nil}
		}

		transcript, err := youtube.GetTranscript(videoID)
		if err != nil {
			return transcriptResultMsg{transcript: nil, err: err}
		}

		return transcriptResultMsg{transcript: transcript, err: nil}
	}
}

func Run(cfg *config.Config, store *storage.Storage) error {
	m := New(cfg, store)
	p := tea.NewProgram(m, tea.WithAltScreen())
	m.program = p
	if _, err := p.Run(); err != nil {
		return err
	}
	return nil
}
