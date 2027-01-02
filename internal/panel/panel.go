// Package panel is Igor in Home Assistant's side bar: every device's settings in one place, and the
// same setting on many devices at once. What there is to set comes from the devices themselves.
package panel

import (
	"bytes"
	"context"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"html"
	"io"
	"log/slog"
	"maps"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/bruhautomation/igor/internal/audio"
	"github.com/bruhautomation/igor/internal/ha"
	"github.com/bruhautomation/igor/internal/lights"
	"github.com/bruhautomation/igor/internal/pages"
	"github.com/bruhautomation/igor/internal/settings"
	"github.com/bruhautomation/igor/internal/voice"
	"github.com/bruhautomation/igor/internal/web"
)

//go:embed page.html
var page []byte

//go:embed style.css app.js panels.js plug.js wifi.js words.js search.js house.js sounds.js news.js icon.svg
var files embed.FS

// Panel is it.
type Panel struct {
	Dir  string // where it keeps what lets it in
	Find func(context.Context) ([]Found, error)
	New  func(context.Context) ([]New, []Room, error)                  // what could be added; nil when nothing can
	Add  func(ctx context.Context, id, room string, afresh bool) error // adds it
	Key  func(ctx context.Context, entry string) (string, error)       // what locks the line between it and Home Assistant
	Held func(ctx context.Context, id string) (Held, error)            // what holds a device's battery; see plug.go
	Hold func(ctx context.Context, id, plug string, low, high int) error
	From string // the only address it answers, Home Assistant's own; "" is any
	// Rename gives a device a name and a room, and answers what the room is called.
	Rename func(ctx context.Context, id, name, room string) (string, error)
	Sun    func(context.Context) (rise, set time.Time, zone string, err error)
	Photos func(ctx context.Context, folder string, most int) ([][]byte, error)
	Choose func(ctx context.Context, entity, option string) error // sets a choice Home Assistant keeps
	Lists  func(context.Context) (Lists, error)                   // what settings can be chosen from
	Agenda func(ctx context.Context, ids []string) (*ha.Agenda, error)

	Version  string      // of the app, and so of the programs it brings
	Programs string      // the folder they are in
	News     string      // the file that says what is new in each version
	Pages    *pages.Book // the panels the devices show; nil when there can be none

	mu      sync.Mutex
	kept    kept
	known   map[string]Found
	nodes   map[string]string // what Home Assistant calls a device, by its name on the network
	http    *http.Client
	slow    *http.Client      // for what takes long: a new version
	told    map[string]string // what a device was told of the house last
	when    map[string]time.Time
	going   map[string]string    // devices a new version is on its way to
	changed string               // the newest version with something new for the devices
	newOS   string               // the newest Igor OS there is
	brings  string               // what the newest one for the devices brings, in a few words
	wishes  map[string]*wish     // Install was pressed in Home Assistant
	based   map[string]time.Time // when a device was sent a system
	seen    previews
	kick    chan struct{} // look after the devices now
	lists   Lists
	listsAt time.Time
	plans   map[string]*ha.Agenda // for previews, by which calendars
	plansAt time.Time
	words   words
	tunes   tunes
	faces   faces
	shelf   *audio.Library // the sounds that come with Igor
	pause   time.Duration  // between two tries to add a device; 0 is the usual one
}

type kept struct {
	Keys    map[string]string `json:"keys"`              // by device
	Kin     string            `json:"kin"`               // the key the devices talk to each other with
	Brain   string            `json:"brain,omitempty"`   // the key another app shows; see brain.go
	Trainer string            `json:"trainer,omitempty"` // the key of the computer that trains wake words
	Gone    []string          `json:"gone,omitempty"`    // wake words that were deleted
	Hushed  []string          `json:"hushed,omitempty"`  // and sounds
	House   map[string]any    `json:"house,omitempty"`   // how every device should be set; see standard.go
	Loose   []string          `json:"loose,omitempty"`   // what every device sets for itself, though a house begins with it
	Mine    map[string]string `json:"mine,omitempty"`    // the keys again, by hardware address: that stays when a device leaves Home Assistant
}

// Setup reads what was kept.
func (p *Panel) Setup() error {
	p.known = map[string]Found{}
	// A device that is away must not hold up the others. Its page never sends one on elsewhere.
	stay := func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	p.http, p.slow = &http.Client{Timeout: 6 * time.Second, CheckRedirect: stay}, &http.Client{Timeout: 15 * time.Minute, CheckRedirect: stay}
	p.kick = make(chan struct{}, 1)
	p.told, p.when, p.going = map[string]string{}, map[string]time.Time{}, map[string]string{}
	p.brings = told(p.News)
	p.changed, p.newOS = changed(p.News), newestOS(p.News)
	p.wishes, p.based = map[string]*wish{}, map[string]time.Time{}
	b, err := os.ReadFile(p.path())
	if err == nil {
		err = json.Unmarshal(b, &p.kept)
		settings.Renew(p.kept.House)
	} else if errors.Is(err, os.ErrNotExist) {
		err = nil
	}
	if p.kept.Keys == nil {
		p.kept.Keys = map[string]string{}
	}
	if len(p.kept.Kin) != 64 && err == nil {
		k := make([]byte, 32)
		if _, err := rand.Read(k); err != nil {
			return err
		}
		p.kept.Kin = hex.EncodeToString(k)
		p.keep()
	}
	if p.kept.Trainer == "" && err == nil {
		k, e := secret()
		if e != nil {
			return e
		}
		p.kept.Trainer = k
		p.keep()
	}
	p.shelf = audio.Shelf("")
	return errors.Join(err, p.words.open(filepath.Join(p.Dir, "words")), p.tunes.open(filepath.Join(p.Dir, "sounds")))
}

func (p *Panel) path() string { return filepath.Join(p.Dir, "panel.json") }

// keep writes it down; p.mu is held.
func (p *Panel) keep() {
	b, _ := json.Marshal(p.kept)
	if err := settings.Write(p.path(), b); err != nil {
		slog.Error("The panel could not keep its file", "err", err)
	}
}

var errClosed = errors.New("it does not let the panel in")

// ask sends a device one question. An address that is not one of a home's network is not asked.
func (p *Panel) ask(ctx context.Context, f Found, method, path string, body any) ([]byte, error) {
	host := f.Address
	if h, _, err := net.SplitHostPort(host); err == nil {
		host = h
	}
	if ip := net.ParseIP(host); ip == nil || ip.IsUnspecified() || ip.IsMulticast() || ip.IsLinkLocalUnicast() {
		return nil, errors.New("its address is not known")
	}
	send := func() (*http.Response, error) {
		var r io.Reader
		if body != nil {
			b, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}
			r = bytes.NewReader(b)
		}
		q, err := http.NewRequestWithContext(ctx, method, "http://"+f.Address+path, r)
		if err != nil {
			return nil, err
		}
		q.Header.Set("X-Igor", "1")
		p.mu.Lock()
		if k := p.kept.Keys[f.ID]; k != "" {
			q.AddCookie(&http.Cookie{Name: "igor", Value: k})
		}
		p.mu.Unlock()
		return p.http.Do(q)
	}
	resp, err := send()
	if err == nil && resp.StatusCode == http.StatusUnauthorized {
		resp.Body.Close()
		if err = p.enter(ctx, f); err == nil {
			resp, err = send()
		}
	}
	if err != nil {
		if errors.Is(err, errClosed) {
			return nil, err
		}
		return nil, errors.New("it does not answer")
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20))
	if err != nil {
		return nil, errors.New("it stopped answering")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, refused(strings.TrimSpace(string(b[:min(len(b), 200)])))
	}
	return b, nil
}

// refused is what a device said instead of doing it.
type refused string

func (r refused) Error() string { return "it said: " + string(r) }

// enter gives a device its code, and keeps what it gives back.
func (p *Panel) enter(ctx context.Context, f Found) error {
	if f.Code == "" {
		return errClosed
	}
	b, _ := json.Marshal(map[string]string{"code": f.Code})
	q, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+f.Address+"/api/enter", bytes.NewReader(b))
	if err != nil {
		return err
	}
	q.Header.Set("X-Igor", "1")
	resp, err := p.http.Do(q)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	for _, c := range resp.Cookies() {
		if resp.StatusCode == http.StatusOK && c.Name == "igor" {
			p.mu.Lock()
			p.kept.Keys[f.ID] = c.Value
			p.keep()
			p.mu.Unlock()
			return nil
		}
	}
	return errClosed
}

// one is a device as the page gets it.
type one struct {
	ID      string     `json:"id"`
	Room    string     `json:"room"`
	Area    string     `json:"area"`
	Newer   string     `json:"newer,omitempty"`  // the version it can be given
	Igor    string     `json:"igor,omitempty"`   // a newer Igor for it
	OS      string     `json:"os,omitempty"`     // a newer Igor OS there is for it
	Behind  bool       `json:"behind,omitempty"` // which this app cannot bring
	Going   string     `json:"going,omitempty"`  // one is on its way to it
	Address string     `json:"address"`
	Problem string     `json:"problem,omitempty"`
	Is      *web.State `json:"is,omitempty"`
	Name    string     `json:"name"`
}

func (p *Panel) devices(w http.ResponseWriter, r *http.Request) {
	all, err := p.Find(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	out := make([]one, len(all))
	known := map[string]Found{}
	var wg sync.WaitGroup
	var lists Lists
	wg.Go(func() { lists = p.listed(r.Context()) })
	for i, f := range all {
		known[f.ID] = f
		out[i] = one{ID: f.ID, Name: f.Name, Room: f.Room, Area: f.Area, Address: f.Address}
		wg.Go(func() {
			ctx, done := context.WithTimeout(r.Context(), 3*time.Second) // the page waits for the slowest
			defer done()
			b, err := p.ask(ctx, f, http.MethodGet, "/api/state?all=1", nil)
			if err == nil {
				err = json.Unmarshal(b, &out[i].Is)
			}
			if err != nil {
				out[i].Problem, out[i].Is = err.Error(), nil
				if errors.Is(err, errClosed) && f.Code == "" {
					out[i].Problem = "its Igor is too old for this panel"
				}
				return
			}
			p.fresh(&out[i])
		})
	}
	wg.Wait()
	for i, f := range all {
		dress(out[i].Is, f, lists)
	}
	p.mu.Lock()
	p.known = known
	p.mu.Unlock()
	type leaf struct {
		ID    string             `json:"id"`
		Name  string             `json:"name"`
		Line  string             `json:"line"`
		Parts []settings.Section `json:"parts"`
	}
	var book []leaf // the pages, in their order
	for _, p := range settings.Pages {
		book = append(book, leaf{p.ID, p.Name, p.Line, p.Parts})
	}
	where := map[string]string{} // the part each setting is in, whatever version a device has
	var order []string
	for _, d := range settings.List {
		where[d.Key] = d.Section()
		order = append(order, d.Key)
		if k := map[string]string{"voice.word": agent, "voice.word2": agent2, "voice.follow": pause}[d.Key]; k != "" {
			order = append(order, k)
		}
	}
	answer(w, map[string]any{"devices": out, "book": book, "where": where, "order": order, "version": p.Version, "house": p.standards(), "usual": usual()})
}

func answer(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(v)
}

func (p *Panel) device(id string) (Found, bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	f, ok := p.known[id]
	return f, ok
}

// result is how it went on one device.
type result struct {
	Problem string            `json:"problem,omitempty"` // with all of it
	Bad     map[string]string `json:"bad,omitempty"`     // with single settings
}

// apply gives devices settings, each its own.
func (p *Panel) apply(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Devices map[string]map[string]any
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	out := map[string]*result{}
	var wg sync.WaitGroup
	for id, set := range q.Devices {
		a := &result{}
		out[id] = a
		f, ok := p.device(id)
		if !ok {
			a.Problem = "it is not in Home Assistant any more"
			continue
		}
		if len(set) == 0 {
			continue
		}
		wg.Go(func() {
			set, bad := p.split(r.Context(), f, set)
			if len(set) > 0 {
				b, err := p.ask(r.Context(), f, http.MethodPost, "/api/set", map[string]any{"set": set})
				if err == nil {
					err = json.Unmarshal(b, &a.Bad)
				}
				if err != nil {
					a.Problem = err.Error()
				}
			}
			if len(bad) > 0 {
				if a.Bad == nil {
					a.Bad = map[string]string{}
				}
				maps.Copy(a.Bad, bad)
			}
		})
	}
	wg.Wait()
	select {
	case p.kick <- struct{}{}: // wake words may have changed: Home Assistant is to know
	default:
	}
	answer(w, out)
}

// sensors asks devices what they measure now: "?of=" and their ids, with commas.
func (p *Panel) sensors(w http.ResponseWriter, r *http.Request) {
	type heard struct {
		*web.Senses
		Problem string `json:"problem,omitempty"`
	}
	ctx, done := context.WithTimeout(r.Context(), 3*time.Second)
	defer done()
	out := map[string]*heard{}
	var wg sync.WaitGroup
	for _, id := range strings.Split(r.URL.Query().Get("of"), ",") {
		f, ok := p.device(id)
		if !ok || out[id] != nil {
			continue
		}
		h := &heard{}
		out[id] = h
		wg.Go(func() {
			var s web.Senses
			b, err := p.ask(ctx, f, http.MethodGet, "/api/sensors", nil)
			if err == nil {
				err = json.Unmarshal(b, &s)
			}
			if err != nil {
				h.Problem = err.Error()
				return
			}
			h.Senses = &s
		})
	}
	wg.Wait()
	answer(w, out)
}

// ring answers with what a ring would show, picture by picture, 30 a second: made by the very code
// that drives the real ones.
func (p *Panel) ring(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Set  map[string]any
		Show string
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if q.Set == nil {
		q.Set = map[string]any{}
	}
	var s lights.State
	q.Set["voice.mute"] = q.Show == "mute"
	s.Dress(settings.Memory(q.Set), time.Date(2000, 1, 1, 12, 0, 0, 0, time.Local))
	s.Ringing = q.Show == "ring"
	s.Phase = map[string]voice.Phase{"listen": voice.Listening, "think": voice.Thinking, "reply": voice.Replying}[q.Show]
	const n = 12
	var out [][n][3]uint8
	for i := range 180 {
		t := float64(i) / 30
		f, _ := lights.Frame(s, -1, t, murmur(t), n)
		out = append(out, [n][3]uint8(f))
	}
	answer(w, out)
}

// murmur is how loud somebody talking would be.
func murmur(t float64) float64 {
	loud := []float64{.1, .7, .5, .8, .3, .6, .1, .05, .7, .9, .4, .6, .2, .1}
	i := int(t * 5)
	a, b, f := loud[i%len(loud)], loud[(i+1)%len(loud)], t*5-float64(i)
	return a + (b-a)*f
}

// Handler is the page and all it needs.
func (p *Panel) Handler() http.Handler {
	mux := http.NewServeMux()
	first := bytes.ReplaceAll(page, []byte("{{version}}"), []byte(html.EscapeString(p.Version)))
	mux.HandleFunc("GET /CHANGELOG.md", func(w http.ResponseWriter, _ *http.Request) {
		b, err := os.ReadFile(p.News)
		if err != nil {
			http.Error(w, "What is new could not be read.", http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(first)
	})
	for name, kind := range map[string]string{"style.css": "text/css", "app.js": "text/javascript", "panels.js": "text/javascript", "plug.js": "text/javascript", "wifi.js": "text/javascript", "words.js": "text/javascript", "search.js": "text/javascript", "house.js": "text/javascript", "sounds.js": "text/javascript", "news.js": "text/javascript", "icon.svg": "image/svg+xml"} {
		b, err := files.ReadFile(name)
		if err != nil {
			panic(err)
		}
		mux.HandleFunc("GET /"+name, func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", kind+"; charset=utf-8")
			w.Header().Set("Cache-Control", "no-cache")
			_, _ = w.Write(b)
		})
	}
	p.manage(mux)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if host, _, _ := net.SplitHostPort(r.RemoteAddr); p.From != "" && !slices.Contains([]string{p.From, "127.0.0.1", "::1"}, host) {
			http.Error(w, "Open it from Home Assistant.", http.StatusForbidden)
			return
		}
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Content-Security-Policy", "default-src 'none'; img-src 'self' blob:; media-src 'self'; connect-src 'self'; style-src 'self' 'unsafe-inline'; script-src 'self'; base-uri 'none'; form-action 'none'")
		if r.Method == http.MethodPost && r.Header.Get("X-Igor") == "" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}

// routes are what can be done, for the page and for other apps alike.
func (p *Panel) routes() *http.ServeMux {
	mux := http.NewServeMux()
	p.manage(mux)
	return mux
}

func (p *Panel) manage(mux *http.ServeMux) {
	p.paging(mux)
	p.wording(mux)
	p.plugging(mux)
	p.sounding(mux)
	mux.HandleFunc("GET /api/devices", p.devices)
	mux.HandleFunc("GET /api/device/{id}", p.look)
	mux.HandleFunc("POST /api/name/{id}", p.name)
	mux.HandleFunc("POST /api/update/{id}", p.renew)
	mux.HandleFunc("POST /api/system/{id}", p.system)
	mux.HandleFunc("POST /api/preview", p.preview)
	mux.HandleFunc("GET /api/new", func(w http.ResponseWriter, r *http.Request) {
		if p.New == nil {
			answer(w, map[string]any{"new": []New{}, "rooms": []Room{}})
			return
		}
		all, rooms, err := p.New(r.Context())
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		answer(w, map[string]any{"new": all, "rooms": rooms})
	})
	p.adding(mux)
	mux.HandleFunc("POST /api/apply", p.apply)
	mux.HandleFunc("GET /api/house", p.house)
	mux.HandleFunc("POST /api/house", p.house)
	mux.HandleFunc("GET /api/sensors", p.sensors)
	mux.HandleFunc("POST /api/ring", p.ring)
	mux.HandleFunc("GET /api/screen/{id}", func(w http.ResponseWriter, r *http.Request) {
		if f, ok := p.device(r.PathValue("id")); ok {
			if b, err := p.ask(r.Context(), f, http.MethodGet, "/api/screen.png", nil); err == nil {
				w.Header().Set("Content-Type", "image/png")
				w.Header().Set("Cache-Control", "no-store")
				_, _ = w.Write(b)
				return
			}
		}
		http.NotFound(w, r)
	})
	mux.HandleFunc("GET /api/camera/{id}", func(w http.ResponseWriter, r *http.Request) {
		f, ok := p.device(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		b, err := p.ask(r.Context(), f, http.MethodGet, "/api/camera.jpg", nil)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(b)
	})
	// The network a device is in, and another one.
	mux.HandleFunc("GET /api/wifi/{id}", p.wifi)
	mux.HandleFunc("POST /api/wifi/{id}/{what}", p.wifi)
	// Where to sign a device in to Home Assistant: the page is Home Assistant's own.
	mux.HandleFunc("POST /api/signin/{id}", func(w http.ResponseWriter, r *http.Request) {
		f, ok := p.device(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		var q struct{ URL string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 10000)).Decode(&q) != nil {
			http.Error(w, "That could not be read.", http.StatusBadRequest)
			return
		}
		b, err := p.ask(r.Context(), f, http.MethodPost, "/api/signin", map[string]any{"url": q.URL, "back": true})
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		_, _ = w.Write(b)
	})
	mux.HandleFunc("POST /api/find/{id}", func(w http.ResponseWriter, r *http.Request) {
		f, ok := p.device(r.PathValue("id"))
		if !ok {
			http.NotFound(w, r)
			return
		}
		if _, err := p.ask(r.Context(), f, http.MethodPost, "/api/find", nil); err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
		}
	})
}
