package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strconv"

	"github.com/bruhautomation/igor/internal/cast"
	"github.com/bruhautomation/igor/internal/settings"
	"github.com/bruhautomation/igor/internal/ui"
)

// paged is Igor Hub as the one that serves this screen's panel: where, and what lets it in there.
type paged struct {
	At  string `json:"at"`
	Key string `json:"key"`
}

// pages is the line the room pages come over. It is made anew when somebody else is to serve them.
type pages struct {
	at     string // the file
	is     paged
	change chan struct{}
}

func (g *igor) room(state string) {
	p := &g.pages
	p.at, p.change = filepath.Join(state, "pages.json"), make(chan struct{}, 1)
	if b, err := os.ReadFile(p.at); err == nil {
		_ = json.Unmarshal(b, &p.is)
	}
	go func() {
		for g.ctx.Err() == nil {
			g.mu.Lock()
			is := p.is
			g.mu.Unlock()
			from := "igor"
			if is.Key == "" { // nobody gave it a panel: an address somebody typed counts
				from, is.At = "", cast.Address(g.set.Str("cast.at"))
				if is.At != "" {
					var err error
					if is.Key, err = cast.Secret(state); err != nil {
						slog.Error("Room pages cannot be had", "err", err)
						is.At = ""
					} else {
						from = "cast"
					}
				}
			}
			g.post(func(s *ui.Shell) { s.From(from) })
			ctx, over := context.WithCancel(g.ctx)
			if from != "" {
				go g.follow(ctx, is)
			}
			select {
			case <-p.change:
			case <-g.ctx.Done():
			}
			over()
		}
	}()
}

func (g *igor) follow(ctx context.Context, is paged) {
	w, h := g.dev.Screen.Size()
	l := cast.New(cast.Hello{Secret: is.Key, Name: g.set.Str("device.name"), Width: max(w, h), Height: min(w, h), Version: cast.Speaks})
	l.To(is.At)
	g.cast.Store(l)
	go l.Run(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case m := <-l.Said():
			g.post(func(s *ui.Shell) {
				if ctx.Err() == nil {
					s.Said(m)
				}
			})
		}
	}
}

// again has the line made anew.
func (p *pages) again() {
	select {
	case p.change <- struct{}{}:
	default:
	}
}

// doorOf is a port of the app that asks.
func doorOf(r *http.Request, port int, key string) (string, error) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil || port < 1 || port > 65535 || len(key) < 32 || len(key) > 200 {
		return "", errors.New("that is no place in the app")
	}
	return net.JoinHostPort(host, strconv.Itoa(port)), nil
}

// paneled is the app saying at which of its ports this screen's panel is, or that it has none.
func (g *igor) paneled(r *http.Request, port int, key string) error {
	if g.shell == nil || g.pages.change == nil {
		return nil
	}
	var is paged
	if key != "" {
		at, err := doorOf(r, port, key)
		if err != nil {
			return err
		}
		is = paged{at, key}
	}
	g.mu.Lock()
	same := g.pages.is == is
	g.pages.is = is
	g.mu.Unlock()
	if same {
		return nil
	}
	b, _ := json.Marshal(is)
	g.pages.again()
	return settings.Write(g.pages.at, b)
}
