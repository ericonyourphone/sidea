//go:build demo

package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/ericonyourphone/sidea/app"
	"github.com/ericonyourphone/sidea/source"
)

// demoSetupDeps drive the guided setup with stand-ins for the browser
// sign-in, the device list and librespot, so `sidea demo setup` shows the
// whole flow without a Spotify account (and records reproducibly).
func demoSetupDeps() (deps app.SetupDeps, cleanup func()) {
	p := &demoPlayer{}
	return app.SetupDeps{
		SharedID:     "d420a117a32841c2b3474932e49fb54b",
		RedirectURI:  func(string) string { return "http://127.0.0.1:8888/callback" },
		DashboardURL: DashboardURL,
		BeginLogin:   func(string) (app.SetupLogin, error) { return demoLogin{}, nil },
		Devices: func(context.Context) ([]source.Device, error) {
			return []source.Device{{Name: "iPhone"}, {Name: "Living Room"}}, nil
		},
		Player:      p,
		OpenBrowser: func(string) error { return nil },
		Copy:        func(string) error { return nil },
	}, func() { p.cleanup() }
}

// demoLogin is approved in the browser a moment after it starts.
type demoLogin struct{}

func (demoLogin) URL() string        { return "https://accounts.spotify.com/authorize?client_id=…" }
func (demoLogin) Listening() bool    { return true }
func (demoLogin) Paste(string) error { return nil }
func (demoLogin) Close()             {}
func (demoLogin) Wait(ctx context.Context) error {
	select {
	case <-time.After(2500 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// demoPlayer starts uninstalled; its "install" prints like a package manager
// and leaves a marker file inside a private temp directory.
type demoPlayer struct {
	once   sync.Once
	dir    string
	marker string
}

func (p *demoPlayer) markerPath() string {
	p.once.Do(func() {
		dir, err := os.MkdirTemp("", "sidea-demo-*")
		if err != nil {
			return
		}
		p.dir = dir
		p.marker = filepath.Join(dir, "librespot-installed")
	})
	return p.marker
}

func (p *demoPlayer) cleanup() {
	if p.dir != "" {
		_ = os.RemoveAll(p.dir)
	}
}

func (p *demoPlayer) Installed() bool {
	marker := p.markerPath()
	if marker == "" {
		return false
	}
	_, err := os.Stat(marker)
	return err == nil
}

func (p *demoPlayer) LoggedIn() bool { return false }

func (p *demoPlayer) Installer() ([]string, string, string) {
	script := `echo "==> Fetching librespot"; sleep 0.6; echo "==> Pouring librespot--0.8.0.bottle.tar.gz"; sleep 0.6; echo "🍺  librespot was installed"; touch "$1"; sleep 0.8`
	return []string{"sh", "-c", script, "sh", p.markerPath()}, "Homebrew", "brew install librespot"
}

func (p *demoPlayer) Login(ctx context.Context, _ bool, _ io.Reader, out io.Writer) error {
	fmt.Fprintln(out, "Browse to: https://accounts.spotify.com/authorize?client_id=…")
	select {
	case <-time.After(2500 * time.Millisecond):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (p *demoPlayer) Enable() error      { return nil }
func (p *demoPlayer) DeviceName() string { return "sidea (Mac)" }
