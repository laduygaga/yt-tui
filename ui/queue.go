package ui

import (
	"slices"

	tea "github.com/charmbracelet/bubbletea"
	"yt-tui/player"
	"yt-tui/youtube"
)

// playQueue is the list playback was started from. It is a copy, so browsing
// other lists or moving the cursor does not change what plays next.
type playQueue struct {
	videos []youtube.Video
	idx    int
}

func (q playQueue) hasNext() bool {
	return q.idx+1 < len(q.videos)
}

// playSelected plays the video under the cursor.
func (m *Model) playSelected(mode player.Mode) tea.Cmd {
	var queue playQueue
	// Search results do not play on to the next item.
	if m.view == "playlist" || m.view == "history" || m.view == "youtube" {
		queue = playQueue{videos: slices.Clone(m.videos), idx: m.selectedIdx}
	}
	return m.playQueued(m.videos[m.selectedIdx], mode, queue)
}

func (m *Model) playNext() tea.Cmd {
	next := playQueue{videos: m.queue.videos, idx: m.queue.idx + 1}

	// Keep the cursor on the playing video if it was there.
	i := m.selectedIdx
	if !m.showPlaylists && i == m.queue.idx && i+1 < len(m.videos) &&
		m.videos[i].ID == m.playingVideo.ID && m.videos[i+1].ID == next.videos[next.idx].ID {
		m.selectedIdx++
		m.fixScroll()
	}

	return m.playQueued(next.videos[next.idx], m.playMode, next)
}

// playQueued makes queue the current one only once the video has been resolved,
// so a failed selection leaves what is already playing as it was.
func (m *Model) playQueued(video youtube.Video, mode player.Mode, queue playQueue) tea.Cmd {
	play := m.playVideo(video, mode)
	return func() tea.Msg {
		msg := play().(playResultMsg)
		msg.queue = &queue
		return msg
	}
}
