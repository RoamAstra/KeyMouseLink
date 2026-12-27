//go:build darwin || linux

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type native struct{ targets map[string]endpoint }

func output(ctx context.Context, exe string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(ctx, 12*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	b, err := cmd.Output()
	return strings.TrimSpace(string(b)), err
}
func helper(ctx context.Context, args ...string) (string, error) {
	for _, dir := range []string{"/opt/homebrew/bin", "/usr/local/bin", "/usr/bin", "/run/current-system/sw/bin"} {
		exe := filepath.Join(dir, tool)
		if _, err := os.Stat(exe); err == nil {
			return output(ctx, exe, args...)
		}
	}
	if path, e := exec.LookPath(tool); e == nil && filepath.IsAbs(path) {
		return output(ctx, path, args...)
	}
	return "", errHelper
}
func (n *native) Displays(ctx context.Context) ([]Display, error) {
	n.targets = make(map[string]endpoint)
	panels, err := detect(ctx)
	if err != nil {
		return nil, err
	}
	var out []Display
	for _, p := range panels {
		key := identity(p)
		if key == "" {
			continue
		}
		n.targets[key] = p
		val, _ := n.Read(ctx, key)
		out = append(out, Display{key, p.name, val, capabilities(ctx, p.key)})
	}
	return out, nil
}
func (n *native) Read(ctx context.Context, key string) (int, error) {
	p, ok := n.targets[key]
	if !ok || identity(p) != key {
		return 0, errUnknown
	}
	return readSource(ctx, p.key)
}
func (n *native) Write(ctx context.Context, key string, value int) error {
	p, ok := n.targets[key]
	if !ok || identity(p) != key || !validCode(value) {
		return errUnknown
	}
	return writeSource(ctx, p.key, strconv.Itoa(value))
}
