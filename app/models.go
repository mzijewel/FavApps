package app

import "runtime"

type App struct {
	Name        string `json:"name"`
	InstallCmd  string `json:"cmd,omitempty"`
	Description string `json:"description"`
	CmdMac      string `json:"cmd_mac,omitempty"`
	CmdLinux    string `json:"cmd_linux,omitempty"`
}

type Config struct {
	AppsFile string `json:"apps_file"`
}

// Cmd returns the install command for the OS currently running the app.
// Order: current OS command, then the general Cmd, then the other OS command.
func (a App) Cmd() string {
	cur, other := a.CmdMac, a.CmdLinux
	if runtime.GOOS == "linux" {
		cur, other = a.CmdLinux, a.CmdMac
	}
	if cur != "" {
		return cur
	}
	if a.InstallCmd != "" {
		return a.InstallCmd
	}
	return other
}
