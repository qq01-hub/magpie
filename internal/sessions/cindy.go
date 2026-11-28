package sessions

import (
	"path/filepath"

	"github.com/yetone/magpie/internal/appdir"
)

// Cindy (a desktop app that runs Claude Code, Codex and Pi) starts Pi with
// --session-dir <its data>/pi-agent-home/sessions: Pi's SDK files,
// <time>_<session id>.jsonl, all in one folder (Cindy 0.x's
// resolvePiAgentHome, the userData folder Electron gives it). They are read
// as Pi's, as agent "cindy", which is what the gateway counts their
// requests as (Cindy's key). Before, Pi's own folder was read and Cindy's
// never, so a user running Pi in Cindy saw no session of it at all
// (ldl123292 on X). Cindy's Claude Code writes to ~/.claude, read as
// Claude Code's already.

// CindyDirs are Cindy's data folders, Cindy and CindyGlobal (its global
// build), under the user's config folder (~/Library/Application Support,
// %APPDATA%, $XDG_CONFIG_HOME or ~/.config).
func CindyDirs() []string {
	return appdir.CindyDirs()
}

// codexApp names the desktop app a native Codex rollout belongs to
// Keep its parser, key and resume behavior Codex's, as with Session.App
func codexApp(path string) string {
	return codexHomeApp(codexHomeOf(path))
}

func codexHomeApp(home string) string {
	for _, dir := range CindyDirs() {
		if sameDir(home, filepath.Join(dir, "codex-home")) {
			return "cindy"
		}
	}
	return ""
}

// readAgent keeps native parsers independent from the app whose files the
// user allowed magpie to read
func readAgent(agent, path string) string {
	if agent == "codex" {
		return codexHomeAgent(codexHomeOf(path))
	}
	return agent
}

// readAgents resolves each Codex home once for one listing or read pass
// A new pass starts afresh, so a retargeted link never keeps an old owner
func readAgents() func(string, string) string {
	homes := map[string]string{}
	return func(agent, path string) string {
		if agent != "codex" {
			return agent
		}
		home := codexHomeOf(path)
		if owner, ok := homes[home]; ok {
			return owner
		}
		owner := codexHomeAgent(home)
		homes[home] = owner
		return owner
	}
}

func codexHomeAgent(home string) string {
	if app := codexHomeApp(home); app != "" {
		return app
	}
	return "codex"
}

func cindySessionDirs() []string {
	var out []string
	for _, d := range CindyDirs() {
		out = append(out, filepath.Join(d, "pi-agent-home", "sessions"))
	}
	return out
}

func cindyFiles() []file { return cindyFilesIn(cindySessionDirs()) }

// cindyFilesIn are the Pi sessions in Cindy's session folders.
func cindyFilesIn(dirs []string) []file {
	if !Reads("cindy") {
		return nil
	}
	var paths []string
	for _, d := range dirs {
		more, _ := filepath.Glob(filepath.Join(d, "*.jsonl"))
		paths = append(paths, more...)
	}
	return piNamed("cindy", paths)
}
