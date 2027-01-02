package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	esphome "github.com/ygelfand/go-esphome-device"
	"github.com/ygelfand/go-esphome-device/api"

	"github.com/bruhautomation/igor/internal/profile"
	"github.com/bruhautomation/igor/internal/update"
	"github.com/bruhautomation/igor/internal/web"
)

// renewal is how a new version gets in. This program only receives it: base/update, which runs beside it
// as root, looks at what came and puts it in place.
type renewal struct {
	base string // the folder of the system
	in   string // where a parcel is left; "" where nobody would pick it up
	is   string // the Igor that came with Igor OS, which is there for good
	os   string // the number of that Igor OS; "" in an app and in the simulator
	app  bool   // it comes with an app, and new versions do too
	id   string // the kind of device

	mu     sync.Mutex
	latest string // the newest Igor there is, as Igor Hub says
	newOS  string // and the newest Igor OS
	brings bool   // Igor Hub has that one for this device
	news   string // what it brings
	wants  bool   // Home Assistant's Install was pressed: the panel brings it
	since  time.Time
	busy   bool
	show   *esphome.Update
}

// take is what root runs on a parcel: checks it, unpacks it, prints its version.
func take(parcel, kind, to, device string) error {
	base := filepath.Dir(device)
	b, err := os.ReadFile(filepath.Join(base, "version"))
	if err != nil {
		return err
	}
	f, err := profile.Read(device)
	if err != nil {
		return err
	}
	h := update.Here{Arch: runtime.GOARCH, Device: f.ID, Version: strings.TrimSpace(string(b)), OS: update.OSOf(base)}
	if h.Key, err = update.PublicKey(filepath.Join(base, "update.pub")); err != nil && kind == update.System {
		return errors.New("this device has no key to check a system with")
	}
	r, err := os.Open(parcel)
	if err != nil {
		return err
	}
	defer r.Close()
	m, err := update.Take(r, kind, to, h)
	if err == nil {
		fmt.Println(m.Version)
	}
	return err
}

func (g *igor) renewals(base, in, id string) {
	r := &g.renew
	r.base, r.in, r.id, r.is, r.app = base, in, id, Version, g.dev.Host != nil
	if b, err := os.ReadFile(filepath.Join(base, "version")); err == nil {
		r.is = strings.TrimSpace(string(b))
		if !r.app {
			r.os = update.OSOf(base)
		}
	}
	if in != "" {
		// So that root knows which one is at work.
		_ = os.WriteFile(filepath.Join(in, "version"), []byte(Version+"\n"), 0o644)
	}
}

// state is for the panel.
func (r *renewal) state() web.Update {
	r.mu.Lock()
	defer r.mu.Unlock()
	u := web.Update{Arch: runtime.GOARCH, Device: r.id, System: r.os, Can: r.in != "", App: r.app, Wants: r.wants && time.Since(r.since) < 10*time.Minute}
	if r.in != "" {
		b, _ := os.ReadFile(filepath.Join(r.in, "said"))
		u.Said = strings.TrimSpace(string(b))
	}
	return u
}

// stand is how Igor and Igor OS are, as far as Igor Hub has said.
func (r *renewal) stand() (igor, system string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.latest == "" || r.in == "" { // an app is updated by its own store
		return "", ""
	}
	igor, system = "Up to date", "Up to date"
	if update.Newer(r.latest, Version) {
		igor = "Update ready"
	}
	switch {
	case r.newOS == "": // one from before it was said
		system = ""
	case r.brings:
		system = "Update ready"
	case update.Newer(r.newOS, r.os):
		system = "Update needed"
	}
	return igor, system
}

// told is the panel saying what the newest version is.
func (r *renewal) told(latest, news string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if latest == "" {
		return
	}
	r.latest, r.news = latest, news
	if r.show == nil {
		return
	}
	if !update.Newer(latest, Version) || r.in == "" {
		latest, news = Version, ""
	}
	r.show.Set(esphome.UpdateState{CurrentVersion: Version, LatestVersion: latest, Title: "Igor", ReleaseSummary: news, ReleaseURL: releases + latest, InProgress: r.wants && time.Since(r.since) < 10*time.Minute && latest != Version})
}

func (g *igor) updateEntity(u *esphome.Update) *esphome.Update {
	r := &g.renew
	r.show, u.DeviceClass = u, "firmware"
	u.OnCommand = func(c esphome.UpdateCommand) {
		if c != api.UpdateCommand_UPDATE_COMMAND_UPDATE {
			return
		}
		r.mu.Lock()
		r.wants, r.since = true, time.Now()
		l, n := r.latest, r.news
		r.mu.Unlock()
		r.told(l, n)
	}
	r.show.Set(esphome.UpdateState{CurrentVersion: Version, LatestVersion: Version, Title: "Igor"})
	return r.show
}

// releases is where it says what is new in a version.
const releases = "https://github.com/bruhautomation/igor/releases/tag/v"

const parcelMost = 400 << 20

// receive is a new version arriving.
func (g *igor) receive(w http.ResponseWriter, q *http.Request) {
	r := &g.renew
	no := func(code int, why string) {
		slog.Warn("The update was not taken", "why", why)
		http.Error(w, why, code)
	}
	if r.in == "" {
		no(http.StatusNotImplemented, "This device takes no updates over the network.")
		return
	}
	if g.ringing.Load() || g.ears != nil && (g.ears.State().Phase.Busy() || g.ears.Taken != nil && g.ears.Taken()) {
		no(http.StatusConflict, "It is in the middle of something. Try again in a moment.")
		return
	}
	r.mu.Lock()
	if r.busy {
		r.mu.Unlock()
		no(http.StatusConflict, "An update is on its way already.")
		return
	}
	r.busy = true
	r.mu.Unlock()
	defer func() { r.mu.Lock(); r.busy = false; r.mu.Unlock() }()
	at := filepath.Join(r.in, "parcel")
	_ = os.Remove(at + ".new")
	f, err := os.OpenFile(at+".new", os.O_CREATE|os.O_EXCL|os.O_RDWR, 0o600)
	if err != nil {
		no(http.StatusInternalServerError, "It could not be kept.")
		return
	}
	defer os.Remove(at + ".new") // gone when it was renamed
	defer f.Close()
	h := sha256.New()
	_ = http.NewResponseController(w).SetReadDeadline(time.Now().Add(10 * time.Minute))
	if _, err = io.Copy(io.MultiWriter(f, h), http.MaxBytesReader(w, q.Body, parcelMost)); err != nil {
		no(http.StatusBadRequest, "It did not arrive whole.")
		return
	}
	if s := q.Header.Get("X-Igor-Sum"); s != "" && s != hex.EncodeToString(h.Sum(nil)) {
		no(http.StatusBadRequest, "It arrived damaged.")
		return
	}
	if _, err = f.Seek(0, io.SeekStart); err != nil {
		no(http.StatusInternalServerError, err.Error())
		return
	}
	m, err := update.Look(f) // root looks properly; this is for a quick answer
	if err != nil {
		no(http.StatusBadRequest, err.Error())
		return
	}
	if err := m.Fits(update.Here{Version: r.is, OS: r.os}); err != nil {
		no(http.StatusBadRequest, err.Error()+".")
		return
	}
	_ = g.set.Save()
	_ = os.Remove(filepath.Join(r.in, "said"))
	if err = os.Rename(at+".new", at); err == nil {
		if err = os.WriteFile(filepath.Join(r.in, "ask.new"), []byte(m.Kind), 0o600); err == nil {
			err = os.Rename(filepath.Join(r.in, "ask.new"), filepath.Join(r.in, "ask"))
		}
	}
	if err != nil {
		no(http.StatusInternalServerError, "It could not be put by.")
		return
	}
	slog.Info("A new version came", "kind", m.Kind, "version", m.Version)
}
