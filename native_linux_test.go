package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSysfs(t *testing.T) {
	root := t.TempDir()
	if _, e := linuxDevices(root); e == nil {
		t.Fatal()
	}
	dir := filepath.Join(root, "1-2.4")
	if e := os.Mkdir(dir, 0700); e != nil {
		t.Fatal(e)
	}
	if _, e := linuxDevices(root); e == nil {
		t.Fatal()
	}
	for name, val := range map[string]string{"idVendor": "abcd", "idProduct": "1234", "product": "Test"} {
		if e := os.WriteFile(filepath.Join(dir, name), []byte(val+"\n"), 0600); e != nil {
			t.Fatal(e)
		}
	}
	ds, e := linuxDevices(root)
	if len(ds) != 1 || e != nil || ds[0].Name != "Test abcd:1234" {
		t.Fatal(ds, e)
	}
	if e := os.WriteFile(filepath.Join(dir, "idVendor"), []byte("????"), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e := linuxDevices(root); e == nil {
		t.Fatal("malformed IDs cannot mean removal")
	}
}
func TestLoginIsolated(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if loginEnabled() || setLogin(true) != nil || !loginEnabled() {
		t.Fatal()
	}
	path, _ := loginPath()
	b, e := os.ReadFile(path)
	if e != nil || !strings.Contains(string(b), "--background") {
		t.Fatal(e)
	}
	if setLogin(false) != nil || loginEnabled() {
		t.Fatal()
	}
}
