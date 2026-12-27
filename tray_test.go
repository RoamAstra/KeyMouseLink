package main

import (
	"strings"
	"testing"
)

func TestLaunchPolicy(t *testing.T) {
	for _, tc := range []struct {
		name                                                    string
		configured, demo, settings, background, printOnly, want bool
	}{
		{"new user", false, false, false, false, false, true},
		{"existing configuration", true, false, false, false, false, false},
		{"login", true, false, false, true, false, false},
		{"unconfigured background", false, false, false, true, false, false},
		{"open settings", true, false, true, false, false, true},
		{"demo", true, true, false, false, false, true},
		{"headless", false, true, false, false, true, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if showSetup(tc.configured, tc.demo, tc.settings, tc.background, tc.printOnly) != tc.want {
				t.Fatal(tc)
			}
		})
	}
}

func TestTrayLifecycle(t *testing.T) {
	a, s := fixture(t)
	sample(a, present, nil, 1)
	var routes []bool
	quit := false
	tray := trayController{app: a, open: func(check bool) error { routes = append(routes, check); return nil }, quit: func() { quit = true }}
	click := func(i int) { tray.click(i, a.menu()[i]) }
	old := a.menu()
	if !old[loginItem].disabled || old[pauseItem].op != "pause" {
		t.Fatal(old)
	}
	click(settingsItem)
	click(checkItem)
	if len(routes) != 2 || routes[0] || !routes[1] || a.Check != nil {
		t.Fatal("guide should not arm the test")
	}
	click(pauseItem)
	tray.click(pauseItem, old[pauseItem])
	if a.Config.Active {
		t.Fatal("stale action resumed switching")
	}
	click(pauseItem)
	if !a.Config.Active {
		t.Fatal()
	}
	writes(t, s, 0)
	must(t, a, "learn")
	if !a.menu()[localItem].disabled || a.menu()[pauseItem].op != "cancel" {
		t.Fatal(a.menu())
	}
	click(otherItem)
	click(pauseItem)
	writes(t, s, 0)
	must(t, a, "beginCheck")
	click(otherItem)
	click(pauseItem)
	if a.Check.Stage != "cancelled" || a.Config.Active {
		t.Fatal(a.State)
	}
	writes(t, s, 0)
	click(otherItem)
	writes(t, s, 1)
	click(quitItem)
	if !quit || !a.closed {
		t.Fatal()
	}
}

func TestTrayUnconfiguredAndLanguage(t *testing.T) {
	a, _ := fixture(t)
	a.Config = Config{}
	a.Demo = false
	if s := a.action(Action{Op: "language", Language: "en"}); s != "" {
		t.Fatal(s)
	}
	a.Language = ""
	a.loadLanguage()
	m := a.menu()
	if !strings.Contains(m[statusItem].text, "Setup required") {
		t.Fatal(m)
	}
	for _, i := range []int{pauseItem, localItem, otherItem, checkItem} {
		if !m[i].disabled {
			t.Fatal(i)
		}
	}
	if m[settingsItem].disabled || m[quitItem].disabled {
		t.Fatal(m)
	}
	if a.action(Action{Op: "language", Language: "bad"}) != "invalid" {
		t.Fatal()
	}
}
