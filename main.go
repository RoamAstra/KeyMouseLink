package main

import (
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"
)

//go:embed ui/*
var assets embed.FS

func atomicFile(name string, data []byte) error {
	f, e := os.CreateTemp(filepath.Dir(name), ".kml-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(data)
	if e == nil {
		e = f.Sync()
	}
	if err := f.Close(); err != nil {
		return err
	}
	if e != nil {
		return e
	}
	return os.Rename(f.Name(), name)
}

func handler(a *Controller, host, token string, quit func()) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; frame-ancestors 'none'; base-uri 'none'; form-action 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		if r.Host != host || (r.Header.Get("Origin") != "" && r.Header.Get("Origin") != "http://"+host) {
			http.Error(w, "Forbidden", 403)
			return
		}
		if r.Method == "GET" {
			switch r.URL.Path {
			case "/instance":
				io.WriteString(w, id(token))
				return
			case "/", "/app.js", "/style.css", "/mark.svg":
				name := r.URL.Path
				if name == "/" {
					name = "/index.html"
				}
				b, e := assets.ReadFile("ui" + name)
				if e != nil {
					http.NotFound(w, r)
					return
				}
				w.Header().Set("Content-Type", map[string]string{".html": "text/html; charset=utf-8", ".css": "text/css", ".js": "text/javascript", ".svg": "image/svg+xml"}[filepath.Ext(name)])
				w.Write(b)
				return
			}
		}
		if r.Header.Get("X-KeyMouseLink") != token {
			http.Error(w, "Forbidden", 403)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.URL.Path == "/state" && r.Method == "GET":
			a.Lock()
			b, _ := json.Marshal(a.State)
			a.Unlock()
			w.Write(b)
		case r.URL.Path == "/action" && r.Method == "POST":
			var p Action
			dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			dec.DisallowUnknownFields()
			if dec.Decode(&p) != nil {
				http.Error(w, "Invalid", 400)
				return
			}
			err := a.action(p)
			json.NewEncoder(w).Encode(map[string]string{"error": err})
			if err == "" && p.Op == "quit" {
				quit()
			}
		default:
			http.NotFound(w, r)
		}
	})
}
func reopen(file, base string, printOnly bool) bool {
	b, e := os.ReadFile(file)
	if e != nil || len(b) != 64 {
		return false
	}
	if _, e = hex.DecodeString(string(b)); e != nil {
		return false
	}
	client := http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, e := client.Get(base + "/instance")
	if e != nil {
		return false
	}
	defer res.Body.Close()
	reply, _ := io.ReadAll(io.LimitReader(res.Body, 32))
	if string(reply) != id(string(b)) {
		return false
	}
	url := base + "/#" + string(b)
	if printOnly {
		fmt.Println(url)
		return true
	}
	return openPage(url) == nil
}

func showSetup(configured, demo, settings, background, printOnly bool) bool {
	return !background && !printOnly && (!configured || demo || settings)
}

func main() {
	wizard := flag.Bool("wizard", false, "start demo with empty setup (only with --demo)")
	settings := flag.Bool("settings", false, "open setup even if already configured")
	demo := flag.Bool("demo", false, "use simulated USB and monitor, no settings or login changes")
	background := flag.Bool("background", false, "start without opening the control panel")
	noOpen := flag.Bool("no-open", false, "print control URL instead of opening browser")
	ver := flag.Bool("version", false, "show version")
	flag.Parse()
	if *ver {
		fmt.Println("KeyMouseLink Community", version)
		return
	}
	dir, e := os.UserConfigDir()
	if e != nil {
		log.Fatal(e)
	}
	dir = filepath.Join(dir, appID)
	if e = os.MkdirAll(dir, 0700); e != nil {
		log.Fatal(e)
	}
	host := "127.0.0.1:48367"
	session := filepath.Join(dir, "session")
	var h Hardware = &native{}
	if *demo {
		host = "127.0.0.1:48368"
		session += "-demo"
		h = &simulation{present: true, source: 17}
	}
	base := "http://" + host
	// The exclusive loopback listener doubles as the machine-local instance lock.
	ln, e := net.Listen("tcp4", host)
	if e != nil {
		if *background || reopen(session, base, *noOpen) {
			return
		}
		log.Fatal("Control port in use. / 控制端口已占用。")
	}
	defer ln.Close()
	secret := make([]byte, 32)
	if _, e = rand.Read(secret); e != nil {
		log.Fatal(e)
	}
	token := hex.EncodeToString(secret)
	if e = atomicFile(session, []byte(token)); e != nil {
		log.Fatal(e)
	}
	defer os.Remove(session)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a := newController(ctx, h, filepath.Join(dir, "config.json"), *demo)
	server := &http.Server{Handler: handler(a, host, token, stop), ReadTimeout: 4 * time.Second, WriteTimeout: 6 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192}
	if *demo && *wizard {
		a.Config = Config{}
	}
	configured := a.Config.valid()
	go a.run()
	go func() {
		if err := server.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Print(err)
			stop()
		}
	}()
	open := func(check bool) error {
		page := base + "/"
		if check {
			page += "?check=1"
		}
		return openPage(page + "#" + token)
	}
	if showSetup(configured, *demo, *settings, *background, *noOpen) {
		if open(false) != nil {
			fmt.Println(base + "/#" + token)
		}
	} else if *noOpen && !*background {
		fmt.Println(base + "/#" + token)
	}
	runTray(trayController{app: a, open: open, quit: stop})
	stop()
	a.Lock()
	a.stop()
	a.closed = true
	a.Unlock()
	deadline, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	server.Shutdown(deadline)
}
