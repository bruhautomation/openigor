package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bruhautomation/igor/internal/ha"
	"github.com/bruhautomation/igor/internal/settings"
	"github.com/bruhautomation/igor/internal/ui"
	"github.com/bruhautomation/igor/internal/web"
)

// Home Assistant comes to the device, not the other way round: it hears the device's name on the network, or goes to
// the address it knows. When neither gets it here, the device says to Igor Hub where it is. It does so at the
// address somebody typed, and at the one Home Assistant came from last.

// homeKey is the setting with the address of Home Assistant.
const homeKey = "device.home"

// appPort is where Igor Hub listens, on the computer with Home Assistant.
const appPort = 8098

// hostOf is the computer in what somebody typed: with or without http://, a port, or a page.
func hostOf(s string) (string, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return "", nil
	}
	if !strings.Contains(s, "://") {
		if net.ParseIP(s) != nil && strings.Contains(s, ":") {
			s = "[" + s + "]"
		}
		s = "http://" + s
	}
	u, err := url.Parse(s)
	if err != nil || u.Hostname() == "" || strings.ContainsAny(u.Hostname(), " _,;") {
		return "", errors.New("That is no address. It looks like 192.168.1.20 or homeassistant.local.")
	}
	return u.Hostname(), nil
}

// homes are the places to say it at, the likeliest first.
func (g *igor) homes() (out []string) {
	add := func(s string) {
		if h, err := hostOf(s); err == nil && h != "" && !slices.Contains(out, h) {
			out = append(out, h)
		}
	}
	add(g.set.Str(homeKey))
	add(g.line.Base())
	b, _ := os.ReadFile(g.homeAt)
	add(string(b))
	return out
}

// homing says where the device is for as long as nobody connects to it.
func (g *igor) homing(state string) {
	g.homeAt = filepath.Join(state, "home")
	said := ""
	if b, err := os.ReadFile(g.homeAt); err == nil {
		said = string(b)
	}
	t := time.NewTicker(time.Second)
	defer t.Stop()
	since, next, wait := time.Now(), time.Now().Add(25*time.Second), 30*time.Second
	for {
		asked := false
		select {
		case <-g.ctx.Done():
			return
		case <-g.home:
			asked = true
		case <-t.C:
		}
		if g.house.Sat.Subscribed() {
			if p := g.house.Peer(); p != "" && p != said { // the flash is written only when it is another one
				if said = p; settings.Write(g.homeAt, []byte(p)) != nil {
					slog.Warn("Home Assistant's address could not be kept")
				}
			}
			since, next, wait = time.Now(), time.Now().Add(25*time.Second), 30*time.Second
			g.homed.Store("")
			if asked {
				g.post(func(s *ui.Shell) { s.Say("info", "Home Assistant is connected") })
			}
			continue
		}
		if !asked && time.Now().Before(next) {
			continue
		}
		to := g.homes()
		is := ""
		for _, h := range to {
			a, err := g.knock(h)
			if err == nil {
				is = a
				slog.Info("Igor Hub knows where this device is", "app", h, "it is", a)
				break
			}
			slog.Info("Igor Hub did not take it", "app", h, "err", err)
		}
		say := ""
		switch _, err := hostOf(g.set.Str(homeKey)); {
		case err != nil:
			say = err.Error()
		case len(to) == 0:
		case is == web.Unknown:
			say = "Found Home Assistant. Add this device there, on the Igor page."
		case is != "":
			say = "Found Home Assistant. It knows this device, and connects in a moment."
		default:
			say = "Igor does not answer at " + to[0] + ". Igor Hub has to run in Home Assistant."
		}
		g.homed.Store(say)
		if asked && say != "" {
			g.post(func(s *ui.Shell) { s.Say("info", say) })
		}
		if time.Since(since) > 5*time.Minute {
			wait = min(2*wait, 5*time.Minute)
		}
		next = time.Now().Add(wait)
	}
}

// homeTo is the client for it: a name that ends in .local is looked up on the network.
var homeTo = &http.Client{Timeout: 45 * time.Second, Transport: &http.Transport{DisableKeepAlives: true, DialContext: ha.Dial},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

func (g *igor) knock(host string) (string, error) {
	ips := ha.Addresses()
	if len(ips) == 0 {
		return "", errors.New("this device has no address yet")
	}
	to := "http://" + net.JoinHostPort(host, strconv.Itoa(appPort)) + "/here"
	first, err := g.app(http.MethodGet, to, nil)
	if err != nil {
		return "", err
	}
	k := web.Knock{MAC: g.id.MAC, Name: g.set.Str("device.name"), Model: g.dev.Maker + " " + g.dev.Model, Address: ips[0], Once: first["once"]}
	if key := g.kin.Key(); key != "" {
		k.Proof = k.Prove(key)
	}
	b, _ := json.Marshal(k)
	is, err := g.app(http.MethodPost, to, b)
	if err == nil && is["is"] == "" {
		err = errors.New("that is not Igor Hub")
	}
	return is["is"], err
}

func (g *igor) app(method, to string, body []byte) (map[string]string, error) {
	r, err := http.NewRequestWithContext(g.ctx, method, to, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	r.Header.Set("X-Igor", "1")
	a, err := homeTo.Do(r)
	if err != nil {
		return nil, err
	}
	defer a.Body.Close()
	if a.StatusCode != http.StatusOK {
		return nil, errors.New("it said " + a.Status)
	}
	var is map[string]string
	return is, json.NewDecoder(io.LimitReader(a.Body, 1000)).Decode(&is)
}
