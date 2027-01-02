// Package web is the device's own page: the settings with a real keyboard, and the sign-in to Home
// Assistant. Nobody gets in without its code, which the device shows on its
// screen and tells Home Assistant.
package web

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/bruhautomation/igor/internal/face"
	"github.com/bruhautomation/igor/internal/hw"
	"github.com/bruhautomation/igor/internal/settings"
)

//go:embed page.html
var page []byte

// Page is the page itself, for a device that is no computer and serves it another way.
func Page() []byte { return page }

// Server is the page.
type Server struct {
	Set     *settings.Store
	Name    func() string
	Node    string // the device's name on the network
	Model   string
	Version string
	Up      func() bool   // Home Assistant is there
	House   func() string // the address signed in to, or ""
	Through func() bool   // Igor Hub passes on what is asked of it, and nobody has to sign in
	SignIn  func(base, clientID, code string) error
	Forget  func() error                                  // lets go of Home Assistant, so that it can be added again
	Again   func()                                        // starts the device again
	Off     func() error                                  // switches it off; nil where that cannot be done
	Erase   func() error                                  // takes the device back to how it came; nil where that cannot be done
	Lost    func() bool                                   // no Home Assistant has it yet: whoever finds it may have it
	Homed   func() string                                 // what came of looking for Home Assistant, or ""
	Wifi    http.Handler                                  // the network it is in, and other ones; nil where that is not Igor's
	Door    func(http.ResponseWriter, *http.Request) bool // answers instead, while the device has no network yet
	Press   *Press                                        // for a device without a screen to show its code on; nil for others
	Shot    func() *image.RGBA                            // nil without a screen
	Eye     func() ([]byte, error)                        // a JPEG from the device's own camera; nil without one
	Here    func()                                        // makes itself seen, for whoever has several
	Kin     int                                           // the port for the other devices
	Late    func() int                                    // how often sound came too late; nil where that is not known
	Can     map[string]bool                               // which hardware there is
	Family  http.HandlerFunc                              // is told who the others are
	Renew   http.HandlerFunc                              // takes a new version
	Renewal func() Update                                 // how that goes
	Senses  func() Senses                                 // what it measures now
	Glass   func() (w, h int)                             // how large the screen is, the way it is held
	Words   Words                                         // wake words of the owner's own; nil without a microphone
	Sounds  Sounds                                        // sounds of the owner's own; nil without a speaker
	Own     Own                                           // faces and themes of the owner's own; nil without a screen
	More    http.Handler                                  // what only the owner of the key file may use

	dir   string
	key   string // lets in what comes with it, from another program of the owner's
	code  string
	mu    sync.Mutex
	since int64           // when it started
	in    map[string]bool // who gave the code
	wrong int
	until time.Time
	asked map[string]asking // sign-ins under way, by their state
}

// asking is a sign-in that was begun: whom it asks, who it said it was, and where to go back to.
type asking struct{ base, client, back string }

func random(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return hex.EncodeToString(b)
}

// Setup makes the code, new at each start, and reads who is let in already.
func (s *Server) Setup(dir string) error {
	s.dir, s.in, s.asked, s.since = dir, map[string]bool{}, map[string]asking{}, time.Now().Unix()
	n, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		return err
	}
	s.code = fmt.Sprintf("%06d", n)
	if b, err := os.ReadFile(filepath.Join(dir, "web-visitors")); err == nil {
		for _, v := range strings.Fields(string(b)) {
			s.in[v] = true
		}
	}
	p := filepath.Join(dir, "web-key")
	b, err := os.ReadFile(p)
	if s.key = strings.TrimSpace(string(b)); err != nil || len(s.key) < 32 {
		s.key = random(24)
		return settings.Write(p, []byte(s.key))
	}
	return nil
}

// Code is what the screen shows.
func (s *Server) Code() string { return s.code }

func (s *Server) known(r *http.Request) bool {
	if k := r.Header.Get("X-Igor-Key"); k != "" {
		return subtle.ConstantTimeCompare([]byte(k), []byte(s.key)) == 1
	}
	c, err := r.Cookie("igor")
	if err != nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.in[c.Value]
}

func (s *Server) enter(w http.ResponseWriter, r *http.Request) {
	var q struct{ Code string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1000)).Decode(&q) != nil {
		http.Error(w, "That was not a code.", http.StatusBadRequest)
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if time.Now().Before(s.until) {
		http.Error(w, "Too many tries. Wait a minute.", http.StatusTooManyRequests)
		return
	}
	if subtle.ConstantTimeCompare([]byte(q.Code), []byte(s.code)) != 1 {
		if s.wrong++; s.wrong >= 5 {
			s.wrong, s.until = 0, time.Now().Add(time.Minute)
		}
		http.Error(w, "That is not the code.", http.StatusForbidden)
		return
	}
	s.wrong = 0
	v := random(24)
	s.in[v] = true
	var all []string
	for k := range s.in {
		all = append(all, k)
	}
	_ = settings.Write(filepath.Join(s.dir, "web-visitors"), []byte(strings.Join(all, "\n")))
	http.SetCookie(w, &http.Cookie{Name: "igor", Value: v, Path: "/", HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: 180 * 86400})
}

// Setting is one as the page and Home Assistant's panel get it.
type Setting struct {
	Key     string            `json:"key"`
	Name    string            `json:"name"`
	Help    string            `json:"help"`
	Kind    settings.Kind     `json:"kind"`
	Value   any               `json:"value"`
	Min     float64           `json:"min"`
	Max     float64           `json:"max"`
	Step    float64           `json:"step"`
	Unit    string            `json:"unit"`
	Options []settings.Option `json:"options"`
	When    string            `json:"when,omitempty"`
	Own     bool              `json:"own,omitempty"`
	Uses    string            `json:"uses,omitempty"`
	Tip     string            `json:"tip,omitempty"`   // what it does, in a sentence or two
	Stops   []float64         `json:"stops,omitempty"` // the only values there are
	None    string            `json:"none,omitempty"`  // what 0 is called
	Sound   string            `json:"sound,omitempty"` // its options are sounds, and which kind of them
}

// Group is a page of them.
type Group struct {
	ID       string    `json:"id"`
	Name     string    `json:"name"`
	Settings []Setting `json:"settings"`
}

// State is all of a device.
type State struct {
	Name    string               `json:"name"`
	Node    string               `json:"node"`
	Model   string               `json:"model"`
	Version string               `json:"version"`
	Up      bool                 `json:"up"`
	Signed  bool                 `json:"signed"`
	House   string               `json:"house"`
	Screen  bool                 `json:"screen"`
	Mic     bool                 `json:"mic"`
	Speaker bool                 `json:"speaker"`
	Kin     int                  `json:"kin,omitempty"` // the port other devices reach it at
	Update  Update               `json:"update"`
	Glass   [2]int               `json:"glass,omitzero"` // the screen's width and height, the way it is held
	Groups  []Group              `json:"groups"`
	Late    *int                 `json:"late,omitempty"`  // how often sound came too late, where that is known
	Alone   bool                 `json:"alone,omitempty"` // it has no use for a sign-in to Home Assistant
	Through bool                 `json:"through"`         // Igor Hub passes on what it asks Home Assistant
	Words   map[string]string    `json:"words"`           // wake words that were taken in, and their versions; null when it takes none
	Sounds  map[string]string    `json:"sounds"`          // the same for sounds, and their names
	Faces   map[string]face.Item `json:"faces,omitempty"` // faces and themes of the owner's own, by their ids
	Erase   bool                 `json:"erase,omitempty"` // it can be taken back to how it came
	Again   bool                 `json:"again,omitempty"` // it can be started again
	Off     bool                 `json:"off,omitempty"`   // it can be switched off
	Wifi    bool                 `json:"wifi,omitempty"`  // the network it is in can be changed from here
	Pages   []Leaf               `json:"pages"`           // where the settings are found
	Homed   string               `json:"homed,omitempty"` // what came of looking for Home Assistant, while nobody connects
	Since   int64                `json:"since,omitempty"` // when it started
}

// Senses is what a device measures, and what it makes of that.
type Senses struct {
	All   []hw.Sense `json:"all"`
	Night bool       `json:"night"`          // night mode is on
	Dark  *Dark      `json:"dark,omitempty"` // with a light sensor
}

// Leaf is one of the settings' pages: which of them are on it, by their keys.
type Leaf struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Parts []Part `json:"parts"`
}

// Part is a piece of a page.
type Part struct {
	settings.Section
	Keys []string `json:"keys"`
}

// Dark is whether the room counts as dark.
type Dark struct {
	Is    bool    `json:"is"`
	Below float64 `json:"below"`           // it does below these lux
	Above float64 `json:"above"`           // and no more above these
	Turns float64 `json:"turns,omitempty"` // seconds until it changes, if the light stays as it is
}

// Update is what there is to say about new versions.
type Update struct {
	Arch   string `json:"arch,omitempty"`   // the kind of processor its programs are for
	Device string `json:"device,omitempty"` // the kind of device, for a system of its own
	System string `json:"system"`           // the version of what is under the program; "" where that is no system of Igor's own
	Can    bool   `json:"can"`              // it takes them over the network
	App    bool   `json:"app,omitempty"`    // it comes with an app of the device's own system, and so do new versions
	Wants  bool   `json:"wants,omitempty"`  // somebody pressed Install in Home Assistant
	Said   string `json:"said,omitempty"`   // how the last one went: taking, starting, restarting, done or failed, and more
}

// state answers with the settings that matter now, or with ?all=1 every one the device has.
func (s *Server) state(w http.ResponseWriter, r *http.Request) {
	all := r.URL.Query().Get("all") == "1"
	var groups []Group
	for _, g := range settings.Groups {
		o := Group{ID: g.ID, Name: g.Name}
		for _, d := range s.Set.Defs() {
			if d.Group == g.ID && (all || s.Set.Shown(d)) {
				o.Settings = append(o.Settings, Setting{d.Key, d.Name, d.Help, d.Kind, s.Set.Get(d.Key), d.Min, d.Max, d.Step, d.Unit, d.Options, d.When, d.Own, d.Uses, d.Tip(), d.Stops, d.None, d.Sound})
			}
		}
		if len(o.Settings) > 0 {
			groups = append(groups, o)
		}
	}
	var pages []Leaf
	for _, p := range settings.Pages {
		o := Leaf{ID: p.ID, Name: p.Name}
		for _, part := range p.Parts {
			var keys []string
			for _, d := range s.Set.Defs() {
				if d.Section() == part.ID && (all || s.Set.Shown(d)) {
					keys = append(keys, d.Key)
				}
			}
			if len(keys) > 0 {
				o.Parts = append(o.Parts, Part{part, keys})
			}
		}
		if len(o.Parts) > 0 {
			pages = append(pages, o)
		}
	}
	w.Header().Set("Content-Type", "application/json")
	var glass [2]int
	if s.Glass != nil {
		glass[0], glass[1] = s.Glass()
	}
	var u Update
	if s.Renewal != nil {
		u = s.Renewal()
	}
	var own map[string]string
	if s.Words != nil {
		own = s.Words.Own()
	}
	var sounds map[string]string
	if s.Sounds != nil {
		sounds = s.Sounds.Own()
	}
	var faces map[string]face.Item
	if s.Own != nil {
		faces = s.Own.All()
	}
	var late *int
	if s.Late != nil {
		n := s.Late()
		late = &n
	}
	homed := ""
	if s.Homed != nil && !s.Up() {
		homed = s.Homed()
	}
	house, through := s.House(), s.Through != nil && s.Through()
	signed := house != ""
	if through {
		house = "" // it is the app's, and nothing to sign in to
	}
	_ = json.NewEncoder(w).Encode(State{s.Name(), s.Node, s.Model, s.Version, s.Up(), signed, house, s.Shot != nil, s.Can["mic"], s.Can["speaker"], s.Kin, u, glass, groups, late, false, through, own, sounds, faces, s.Erase != nil, s.Again != nil, s.Off != nil, s.Wifi != nil, pages, homed, s.since})
}

// set changes a setting, or many.
func (s *Server) set(w http.ResponseWriter, r *http.Request) {
	var q struct {
		Key   string
		Value any
		Set   map[string]any // or many at once; the answer is what went wrong with which
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 100000)).Decode(&q); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if q.Set != nil {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(s.Set.SetAll(q.Set))
		return
	}
	if err := s.Set.Set(q.Key, q.Value); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}

// anywhere makes a name of an address, for which every name server gives that address again.
const anywhere = ".nip.io"

func (s *Server) signin(w http.ResponseWriter, r *http.Request) {
	var q struct {
		URL  string
		Name bool // the browser reaches this device by its .local name
		Back bool // somebody began this on another page, which waits
	}
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 10000)).Decode(&q) != nil {
		http.Error(w, "That could not be read.", http.StatusBadRequest)
		return
	}
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(q.URL), "/"))
	if err != nil || u.Scheme != "http" && u.Scheme != "https" || u.Host == "" {
		http.Error(w, "Home Assistant's address looks like http://homeassistant.local:8123", http.StatusBadRequest)
		return
	}
	st := random(12)
	s.mu.Lock()
	r.Host = strings.TrimSuffix(r.Host, ":80")
	here := "http://" + r.Host
	// Home Assistant takes a bare address only from the private ranges, and a name from any. The device's
	// own name is known on its own network alone. From another one nip.io helps: 192.0.2.7.nip.io is
	// a name anywhere, and leads to 192.0.2.7.
	if ip := net.ParseIP(strings.Split(r.Host, ":")[0]); ip != nil && !ip.IsPrivate() && !ip.IsLoopback() {
		here = "http://" + s.Node + ".local"
		if !q.Name && ip.To4() != nil {
			here = "http://" + ip.String() + anywhere
		}
		if _, port, err := net.SplitHostPort(r.Host); err == nil {
			here += ":" + port
		}
	}
	back := "http://" + r.Host + "/"
	if q.Back {
		back = ""
	}
	s.asked = map[string]asking{st: {u.String(), here + "/", back}}
	s.mu.Unlock()
	fmt.Fprint(w, u.String()+"/auth/authorize?"+url.Values{"client_id": {here + "/"}, "redirect_uri": {here + "/signed-in"}, "state": {st}, "response_type": {"code"}}.Encode())
}

func (s *Server) signed(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	q, ok := s.asked[r.URL.Query().Get("state")] // only somebody let in could begin one
	s.asked = map[string]asking{}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "This sign-in was not begun here. Go back and try again.", http.StatusBadRequest)
		return
	}
	if err := s.SignIn(q.base, q.client, r.URL.Query().Get("code")); err != nil {
		http.Error(w, "Home Assistant did not sign in: "+err.Error(), http.StatusBadGateway)
		return
	}
	if q.back == "" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, `<!doctype html><html lang="en"><meta name="viewport" content="width=device-width"><title>Igor</title><body style="background:#0f1111;color:#f3f5f4;font:1.1rem/1.5 system-ui,sans-serif;display:grid;place-items:center;min-height:90vh;margin:1rem"><p>Signed in. You can close this page.</p></body></html>`)
		return
	}
	http.Redirect(w, r, q.back, http.StatusSeeOther)
}

func (s *Server) shot(w http.ResponseWriter, _ *http.Request) {
	if s.Shot == nil {
		http.NotFound(w, nil)
		return
	}
	m := s.Shot()
	if m == nil {
		http.Error(w, "no picture", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "no-store")
	_ = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(w, m)
}

func (s *Server) eye(w http.ResponseWriter, r *http.Request) {
	if s.Eye == nil {
		http.NotFound(w, r)
		return
	}
	b, err := s.Eye()
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write(b)
}

// Handler is the page and all it needs.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write(page)
	})
	only := func(f http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if !s.known(r) {
				http.Error(w, "The code is needed.", http.StatusUnauthorized)
				return
			}
			f(w, r)
		}
	}
	mux.HandleFunc("POST /api/enter", s.enter)
	if s.Lost != nil {
		mux.HandleFunc("/api/home", s.home)
	}
	mux.HandleFunc("GET /api/state", only(s.state))
	mux.HandleFunc("POST /api/set", only(s.set))
	mux.HandleFunc("POST /api/signin", only(s.signin))
	if s.Forget != nil {
		mux.HandleFunc("POST /api/forget", only(func(w http.ResponseWriter, _ *http.Request) {
			if err := s.Forget(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}))
	}
	if s.Again != nil {
		mux.HandleFunc("POST /api/restart", only(func(http.ResponseWriter, *http.Request) { s.Again() }))
	}
	if s.Off != nil {
		mux.HandleFunc("POST /api/off", only(func(w http.ResponseWriter, _ *http.Request) {
			if err := s.Off(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}))
	}
	if s.Erase != nil {
		mux.HandleFunc("POST /api/erase", only(func(w http.ResponseWriter, _ *http.Request) {
			if err := s.Erase(); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
			}
		}))
	}
	// Whoever has no code yet may ask how to show that the device is theirs.
	if s.Wifi != nil {
		mux.HandleFunc("GET /api/wifi", only(s.Wifi.ServeHTTP))
		mux.HandleFunc("POST /api/wifi/{what}", only(s.Wifi.ServeHTTP))
	}
	mux.HandleFunc("POST /api/mine", s.mine)
	mux.HandleFunc("GET /api/mine", s.mine)
	mux.HandleFunc("POST /api/find", only(func(http.ResponseWriter, *http.Request) {
		if s.Here != nil {
			s.Here()
		}
	}))
	if s.Senses != nil {
		mux.HandleFunc("GET /api/sensors", only(func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(s.Senses())
		}))
	}
	if s.Words != nil {
		s.teaching(mux, only)
	}
	if s.Sounds != nil {
		s.sounding(mux, only)
	}
	if s.Own != nil {
		s.owning(mux, only)
	}
	if s.Family != nil {
		mux.HandleFunc("POST /api/house", only(s.Family))
	}
	if s.Renew != nil {
		mux.HandleFunc("POST /api/update", only(s.Renew))
	}
	mux.HandleFunc("GET /signed-in", s.signed)
	mux.HandleFunc("GET /api/screen.png", only(s.shot))
	mux.HandleFunc("GET /api/camera.jpg", only(s.eye))
	mux.HandleFunc("/bench/", func(w http.ResponseWriter, r *http.Request) {
		if s.More == nil || r.Header.Get("X-Igor-Key") == "" || !s.known(r) {
			http.NotFound(w, r)
			return
		}
		s.More.ServeHTTP(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if s.Door != nil && s.Door(w, r) {
			return
		}
		// Another site must not reach it through somebody's browser: not by a name of its own that
		// leads here, and not by a form.
		h := w.Header()
		h.Set("X-Frame-Options", "DENY")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		host := r.Host
		if n, _, err := net.SplitHostPort(host); err == nil {
			host = n
		}
		// Such a name cannot lead anywhere but to the address in it.
		if net.ParseIP(strings.TrimSuffix(strings.Trim(host, "[]"), anywhere)) == nil && !strings.HasSuffix(host, ".local") && host != "localhost" {
			http.Error(w, "Open this page by the device's address.", http.StatusMisdirectedRequest)
			return
		}
		if r.Method == http.MethodPost && r.Header.Get("X-Igor") == "" && r.Header.Get("X-Igor-Key") == "" {
			http.Error(w, "no", http.StatusForbidden)
			return
		}
		mux.ServeHTTP(w, r)
	})
}
