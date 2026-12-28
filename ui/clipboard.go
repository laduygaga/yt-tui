package ui

import (
	"os/exec"
	"strings"
)

func copyToClipboard(text string) error {
	// wl-copy comes first: on Wayland, xclip can succeed without native apps
	// receiving the text. Without a Wayland session it fails and the next is tried.
	commands := [][]string{
		{"wl-copy"},
		{"xclip", "-selection", "clipboard"},
		{"pbcopy"},
	}

	var err error
	for _, args := range commands {
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if err = cmd.Run(); err == nil {
			return nil
		}
	}
	return err
}
