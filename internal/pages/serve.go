package pages

import (
	"cmp"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"

	"github.com/bruhautomation/igor/internal/surface"
)

// The line a device's pages come over. A device says hello with its own secret, is told what its panel
// draws and how everything on that is, and says what fingers did. It can reach what is in its panel, in
// the way the panel has it there, and nothing else.

const (
	commandGap = 100 * time.Millisecond // between two commands to one thing
	pingEvery  = 20 * time.Second       // a device hangs up after 50 of silence
	mostNew    = 32                     // connections that have not said who they are yet
	mostWrong  = 20                     // wrong secrets a minute from one address
)

// tries is who came with a wrong secret of late.
type tries struct {
	fresh int
	wrong map[string]int
	since time.Time
}

// Handler answers the devices at /controls.
func (b *Book) Handler() http.Handler {
	up := websocket.Upgrader{HandshakeTimeout: 5 * time.Second, WriteBufferSize: 16 << 10, EnableCompression: false}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /controls", func(w http.ResponseWriter, r *http.Request) {
		from, _, _ := net.SplitHostPort(r.RemoteAddr)
		b.mu.Lock()
		if b.now().Sub(b.tries.since) > time.Minute || b.tries.wrong == nil {
			b.tries.wrong, b.tries.since = map[string]int{}, b.now()
		}
		many := b.tries.fresh >= mostNew || b.tries.wrong[from] >= mostWrong
		if !many {
			b.tries.fresh++
		}
		b.mu.Unlock()
		if many {
			http.Error(w, "Too many tries", http.StatusTooManyRequests)
			return
		}
		known := sync.OnceFunc(func() {
			b.mu.Lock()
			b.tries.fresh--
			b.mu.Unlock()
		})
		defer known()
		c, err := up.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer c.Close()
		c.SetReadLimit(4 << 10)
		_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
		var hello struct {
			Secret  string `json:"secret"`
			Version string `json:"version"`
		}
		_, raw, err := c.ReadMessage()
		if err != nil {
			return
		}
		_ = json.Unmarshal(raw, &hello)
		device := b.whose(hello.Secret)
		if device == "" {
			b.mu.Lock()
			if len(b.tries.wrong) < 1000 {
				b.tries.wrong[from]++
			}
			b.mu.Unlock()
			slog.Warn("A screen with a secret nobody gave it was turned away", "from", from)
			time.Sleep(200 * time.Millisecond)
			_ = c.WriteControl(websocket.CloseMessage, websocket.FormatCloseMessage(websocket.ClosePolicyViolation, "not known"), time.Now().Add(time.Second))
			return
		}
		known()
		b.serve(c, device, hello.Version)
	})
	return mux
}

func (b *Book) whose(secret string) (device string) {
	if len(secret) < 32 {
		return ""
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	for d, k := range b.keys {
		if subtle.ConstantTimeCompare([]byte(k), []byte(secret)) == 1 {
			device = d
		}
	}
	return device
}

// atLeast compares versions, which are three numbers.
func atLeast(is string, than ...int) bool {
	parts := strings.Split(is, ".")
	for i, want := range than {
		n := -1
		if i < len(parts) {
			if v, err := strconv.Atoi(parts[i]); err == nil {
				n = v
			}
		}
		if n != want {
			return n > want
		}
	}
	return true
}

// session is one device's connection. What is under its first line belongs to its own goroutine.
type session struct {
	b       *Book
	c       *websocket.Conn
	device  string
	old     bool // it cannot draw the newer parts
	woken   chan struct{}
	uses    atomic.Pointer[map[string]bool] // the things it shows
	writing sync.Mutex
	again   []string // things to tell of though they are as they were; under writing

	is     *made
	room   string            // as it was last told
	said   map[string]string // the same of each thing
	about  map[string]string
	charts map[string]*surface.Chart
	open   bool // somebody has the pages up
	watch  *watch
}

// stir has it look for what is new.
func (s *session) stir(touched map[string]bool) {
	if uses := s.uses.Load(); touched != nil && uses != nil {
		some := touched["sun.sun"]
		for id := range touched {
			some = some || (*uses)[id]
		}
		if !some {
			return
		}
	}
	select {
	case s.woken <- struct{}{}:
	default:
	}
}

func (s *session) write(kind int, b []byte) error {
	s.writing.Lock()
	defer s.writing.Unlock()
	_ = s.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
	err := s.c.WriteMessage(kind, b)
	if err != nil {
		s.c.Close()
	}
	return err
}

func (s *session) tell(what map[string]any) error {
	b, err := json.Marshal(what)
	if err != nil {
		return err
	}
	return s.write(websocket.TextMessage, b)
}

// sorry says that something did not happen, and puts its control back where the thing is.
func (s *session) sorry(id string, why error) {
	slog.Warn("A screen's wish was not done", "device", s.device, "why", why)
	_ = s.tell(map[string]any{"note": first(why.Error(), 120)})
	if id != "" {
		s.writing.Lock()
		s.again = append(s.again, id)
		s.writing.Unlock()
		s.stir(nil)
	}
}

func (b *Book) serve(c *websocket.Conn, device, version string) {
	ctx, over := context.WithCancel(context.Background())
	s := &session{b: b, c: c, device: device, old: !atLeast(version, 0, 4), woken: make(chan struct{}, 1), said: map[string]string{},
		about: map[string]string{}, charts: map[string]*surface.Chart{}}
	b.mu.Lock()
	before := b.here[device]
	b.here[device] = s
	b.mu.Unlock()
	if before != nil {
		before.c.Close()
	}
	slog.Info("A screen is here for its pages", "device", device, "version", first(version, 20))
	defer func() {
		if p := recover(); p != nil { // one layout must not take the others' screens with it
			slog.Error("A screen's pages failed", "device", device, "why", p)
		}
		over()
		c.Close()
		b.mu.Lock()
		if b.here[device] == s {
			delete(b.here, device)
		}
		b.mu.Unlock()
		slog.Info("A screen went away", "device", device)
	}()
	lines := make(chan []byte)
	c.SetReadLimit(64 << 10)
	alive := func() { _ = c.SetReadDeadline(time.Now().Add(pingEvery*2 + 10*time.Second)) }
	alive()
	c.SetPongHandler(func(string) error { alive(); return nil })
	go func() {
		defer over()
		for {
			kind, raw, err := c.ReadMessage()
			if err != nil {
				return
			}
			alive()
			if kind != websocket.TextMessage {
				continue
			}
			select {
			case lines <- raw:
			case <-ctx.Done():
				return
			}
		}
	}()
	s.watch = newWatch(ctx, b.l, func(raw []byte) error { return s.write(websocket.BinaryMessage, raw) })
	ping := time.NewTicker(pingEvery)
	defer ping.Stop()
	s.stir(nil)
	for {
		// The clock, and the time of day, move by themselves.
		now := b.now()
		minute := time.NewTimer(now.Truncate(time.Minute).Add(time.Minute + 50*time.Millisecond).Sub(now))
		var err error
		select {
		case <-ctx.Done():
		case raw := <-lines:
			s.asked(ctx, raw)
		case <-ping.C:
			err = c.WriteControl(websocket.PingMessage, nil, time.Now().Add(5*time.Second))
		case <-minute.C:
			err = s.fresh(ctx)
		case <-s.woken:
			select { // things that change together are told together
			case <-time.After(20 * time.Millisecond):
			case <-ctx.Done():
			}
			err = s.fresh(ctx)
		}
		minute.Stop()
		if err != nil || ctx.Err() != nil {
			return
		}
	}
}

// fresh tells the device what is new for it, in one message.
func (s *session) fresh(ctx context.Context) error {
	b, out := s.b, map[string]any{}
	up, _, loc, half, _ := b.l.glance()
	now := b.now().In(loc)
	about := map[string]any{"clock": clock(now, half), "half": ampm(now, half), "date": today(now, half), "house": up}
	b.mu.Lock()
	k := b.find(b.given[s.device])
	b.mu.Unlock()
	var is *made
	if k == nil {
		about["problem"] = "Choose this screen's panel in Igor Hub"
	} else if b.l.known() {
		var err error
		if is, err = b.made(k, s.old); err != nil {
			slog.Error("A panel cannot be shown", "device", s.device, "why", err)
			about["problem"] = "This screen's panel cannot be shown. Look at it in Igor Hub"
		}
	} else if s.is != nil {
		is = s.is
	}
	if s.is = is; is == nil {
		s.room = ""
		s.uses.Store(&map[string]bool{})
	} else {
		s.uses.Store(&is.uses)
		if string(is.room) != s.room {
			s.room = string(is.room)
			out["room"] = json.RawMessage(is.room)
			clear(s.said)
			clear(s.charts)
			delete(s.about, "problem")
		}
		if len(is.wants) > 0 {
			go func() {
				ctx, done := context.WithTimeout(ctx, 30*time.Second)
				defer done()
				b.getIcons(ctx, is.wants)
			}()
		}
	}
	for k, v := range about {
		said, _ := json.Marshal(v)
		if string(said) != s.about[k] {
			s.about[k], out[k] = string(said), v
		}
	}
	if is != nil && up {
		s.writing.Lock()
		for _, id := range s.again {
			delete(s.said, id)
		}
		s.again = nil
		s.writing.Unlock()
		states := map[string]json.RawMessage{}
		for id, st := range is.states(b.l.some(is.uses)) {
			if s.old {
				st.M = nil
			}
			if said, _ := json.Marshal(st); string(said) != s.said[id] {
				s.said[id], states[id] = string(said), said
			}
		}
		if len(states) > 0 {
			out["states"] = states
		}
		if s.open {
			b.charts.refresh(context.WithoutCancel(ctx), is.charts)
		}
		charts := map[string]*surface.Chart{}
		for key, of := range is.charts {
			if c := b.charts.of(of); c != nil && s.charts[key] != c {
				s.charts[key], charts[key] = c, c
			}
		}
		if len(charts) > 0 {
			out["charts"] = charts
		}
	}
	if len(out) == 0 {
		return nil
	}
	err := s.tell(out)
	if is != nil && len(is.players) > 0 {
		arts := map[string]string{}
		for id, r := range b.l.some(is.players) {
			arts[id] = art(r)
		}
		s.watch.plays(arts)
	}
	return err
}

func (l *Live) known() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.is.learnt && l.is.things != nil
}

// some is how a few things are.
func (l *Live) some(ids map[string]bool) map[string]*row {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := map[string]*row{}
	for id := range ids {
		if r := l.is.things[id]; r != nil {
			out[id] = r
		}
	}
	return out
}

var errNotHere = errors.New("That is not on this screen's panel.")

// asked is one thing a device says. A key or a control that its panel does not have is refused.
func (s *session) asked(ctx context.Context, raw []byte) {
	var line struct {
		asked
		ID    string           `json:"id"`
		Press bool             `json:"press"`
		Up    *bool            `json:"up"`
		Got   *bool            `json:"got"`
		Watch map[string][]int `json:"watch"`
	}
	if json.Unmarshal(raw, &line) != nil {
		return
	}
	switch {
	case line.Up != nil:
		s.open = *line.Up
		s.stir(nil)
	case line.Got != nil:
		s.watch.got()
	case line.Watch != nil:
		is := s.is
		s.watch.look(line.Watch, func(id string) bool { return is != nil && (is.cameras[id] || is.players[id]) })
	case line.ID == "":
	case s.is == nil:
		s.sorry("", errNotHere)
	case line.Press:
		p, ok := s.is.presses[line.ID]
		if !ok {
			s.sorry("", errNotHere)
			return
		}
		go s.press(context.WithoutCancel(ctx), p, line.Step)
	default:
		by := s.is.moves[line.ID]
		if by == nil {
			s.sorry("", errNotHere)
			return
		}
		if err := by.lets(line.asked); err != nil {
			s.sorry(line.ID, err)
			return
		}
		if _, err := doing(line.ID, line.asked, s.b.l.thing(line.ID)); err != nil { // refused here, before it is kept
			s.sorry(line.ID, err)
			return
		}
		s.b.hands.move(context.WithoutCancel(ctx), line.ID, line.asked, s)
	}
}

// lets says whether the parts a thing is on move it that way.
func (r *reach) lets(want asked) error {
	heat := 0
	for _, is := range []bool{want.Mode != "", want.To != nil, want.Lo != nil || want.Hi != nil} {
		if is {
			heat++
		}
	}
	switch {
	case heat > 1 || heat == 1 && want.V != nil:
		return errAsked
	case heat == 1 && !r.heat, want.W != nil && !r.warm,
		want.V != nil && !r.level && !slices.Contains(r.to, *want.V):
		return errNotHere
	}
	return nil
}

// press does what the layout says a key does. step is how much louder or quieter, or 0 for as much as the
// player does by itself.
func (s *session) press(ctx context.Context, p press, step float64) {
	l := s.b.l
	if p.now == nil {
		for _, id := range p.of { // it may have become something else since
			if r := l.thing(id); r == nil || !r.fits(id) {
				s.sorry("", errors.New("That is not there now."))
				return
			}
		}
		action, data := p.action, p.data
		if louder := action == "media_player.volume_up"; (louder || action == "media_player.volume_down") && slices.Contains(surface.Strides, step) && len(p.of) == 1 {
			if v, ok := num(l.thing(p.of[0]).a["volume_level"]); ok {
				action, data = "media_player.volume_set", map[string]any{"volume_level": rounded(surface.Next(v*100, step, louder)/100, 2)}
			}
		}
		if err := l.call(ctx, action, data, p.of...); err != nil {
			s.sorry("", err)
		}
		return
	}
	var wrong error
	if p.now.run != "" {
		wrong = l.call(ctx, domain(p.now.run)+".turn_on", nil, p.now.run)
	}
	if p.now.blinds != "" {
		shut := 0.
		if p.now.blinds == "close" {
			shut = 100
		}
		for _, id := range p.of {
			jobs, err := doing(id, asked{V: &shut}, l.thing(id))
			for _, j := range jobs {
				err = cmp.Or(err, l.call(ctx, j.action, j.data, id))
			}
			wrong = cmp.Or(wrong, err)
		}
	}
	if wrong != nil {
		s.sorry("", wrong)
	}
}

// ------------------------------------------------------------------- hands

// hands passes on what fingers do. Only the newest place of a finger counts, so that a slow light is
// never behind it.
type hands struct {
	l *Live

	mu    sync.Mutex
	wants map[string]*wanted // the things that are being moved
}

type wanted struct {
	asked
	some bool
	by   *session
}

func (h *hands) move(ctx context.Context, id string, want asked, by *session) {
	h.mu.Lock()
	defer h.mu.Unlock()
	w := h.wants[id]
	busy := w != nil
	if !busy {
		w = &wanted{}
		h.wants[id] = w
	}
	if !w.some || domain(id) == "climate" { // a mode or its temperatures, never half of each
		w.asked = asked{}
	}
	if want.V != nil {
		w.V = want.V
	}
	if want.W != nil {
		w.W = want.W
	}
	w.Lo, w.Hi, w.To, w.Mode = want.Lo, want.Hi, want.To, want.Mode
	w.some, w.by = true, by
	if !busy {
		go h.drive(ctx, id, w)
	}
}

func (h *hands) drive(ctx context.Context, id string, w *wanted) {
	for {
		h.mu.Lock()
		if !w.some {
			delete(h.wants, id)
			h.mu.Unlock()
			return
		}
		want, by, began := w.asked, w.by, time.Now()
		w.some = false
		h.mu.Unlock()
		jobs, err := doing(id, want, h.l.thing(id))
		for _, j := range jobs {
			if err == nil {
				err = h.l.call(ctx, j.action, j.data, id)
			}
		}
		if err != nil {
			h.mu.Lock()
			w.some = false
			h.mu.Unlock()
			by.sorry(id, err)
		}
		time.Sleep(commandGap - time.Since(began))
	}
}
