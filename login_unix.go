//go:build darwin || linux

package main

import (
	"html"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func loginPath() (string, error) {
	if runtime.GOOS == "darwin" {
		h, e := os.UserHomeDir()
		return filepath.Join(h, "Library", "LaunchAgents", appID+".plist"), e
	}
	d, e := os.UserConfigDir()
	return filepath.Join(d, "autostart", appID+".desktop"), e
}
func loginEnabled() bool {
	f, e := loginPath()
	if e != nil {
		return false
	}
	_, e = os.Stat(f)
	return e == nil
}
func setLogin(on bool) error {
	f, e := loginPath()
	if e != nil {
		return e
	}
	if !on {
		return os.Remove(f)
	}
	path, e := os.Executable()
	if e != nil || strings.ContainsAny(path, "\r\n") || strings.Contains(path, "/AppTranslocation/") {
		return errUnknown
	}
	var content string
	if runtime.GOOS == "darwin" {
		content = `<?xml version="1.0" encoding="UTF-8"?>
<plist version="1.0"><dict>
<key>Label</key><string>` + appID + `</string>
<key>ProgramArguments</key><array><string>` + html.EscapeString(path) + `</string><string>--background</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`
	} else {
		path = strings.NewReplacer("%", "%%", "\\", "\\\\\\\\", "\"", "\\\\\"", "$", "\\\\$", "\x60", "\\\\\x60").Replace(path)
		content = "[Desktop Entry]\nType=Application\nName=KeyMouseLink Community\nExec=\"" + path + "\" --background\nTerminal=false\n"
	}
	if e = os.MkdirAll(filepath.Dir(f), 0700); e != nil {
		return e
	}
	return atomicFile(f, []byte(content))
}
func openPage(url string) error {
	exe := "xdg-open"
	if runtime.GOOS == "darwin" {
		exe = "/usr/bin/open"
	}
	cmd := exec.Command(exe, url)
	if err := cmd.Start(); err != nil {
		return err
	}
	go cmd.Wait()
	return nil
}
