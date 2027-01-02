// Package ui is what is on the screen and what fingers do to it. Everything in it belongs to one
// goroutine, the one in Run; others hand it work with Post.
package ui

import (
	"context"
	"fmt"
	"image"
	"log/slog"
	"math"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/bruhautomation/igor/internal/cast"
	"github.com/bruhautomation/igor/internal/face"
	"github.com/bruhautomation/igor/internal/ha"
	"github.com/bruhautomation/igor/internal/hw"
	"github.com/bruhautomation/igor/internal/kin"
	"github.com/bruhautomation/igor/internal/paint"
	"github.com/bruhautomation/igor/internal/settings"
	"github.com/bruhautomation/igor/internal/setup"
	"github.com/bruhautomation/igor/internal/surface"
	"github.com/bruhautomation/igor/internal/voice"
)

// Timer is one that runs, or rings.
type Timer struct {
	ID, Name string
	Ends     time.Time
	Left     time.Duration // while it is held
	Total    time.Duration
	Held     bool
}

// Media is what plays.
type Media struct {
	Playing, Paused bool
	Title           string
}

// Model is what the screen knows of everything else.
type Model struct {
	Version   string
	Address   string // of the device's own web page
	Code      string // that lets somebody into it
	Phrase    string // the wake word
	Zone      *time.Location
	House     bool // Home Assistant is connected
	Paired    bool // and has been at some time
	Signed    bool // somebody signed in, for photos and the weather
	Weather   *ha.Weather
	Agenda    *ha.Agenda // what the chosen calendars hold
	Media     Media
	Timers    []Timer
	Ringing   string // the name of what rings, or ""
	Voice     voice.State
	Battery   *hw.Battery
	NoNetwork bool
	Joins     setup.State     // how it comes into a network, while it has none
	Nets      []setup.Network // which there are
	Watched   bool            // the device's own camera is on
	Call      kin.CallState
	Others    []kin.Peer  // whom the intercom can call
	Facts     [][2]string // more lines for the about page
	Senses    []hw.Sense  // what it measures, while somebody looks at that
	Wifi      *setup.Wifi // the network it is in, while somebody looks at that; nil until it is known
	Rooms     []string    // Home Assistant's, while somebody chooses one
	As        string      // what Igor is called here, where it is an app: Igor for Android
	System    string      // the number of its Igor OS; "" where there is none
	IgorIs    string      // whether Igor is up to date, in words; "" while nobody has said
	SystemIs  string      // and Igor OS
	Behind    bool        // that is from before the network could be changed in the settings
}

// Do is what the screen asks of the rest.
type Do struct {
	Talk   func()
	Cancel func()
	Quiet  func() // the alarm
	Music  func(what string)
	// Tick is a finger that did something to be heard: surface.Tap or Swipe.
	Tick     func(what string, k float64)
	Lift     func(after time.Duration) // the key comes up again
	Sound    func(name string)         // the sound of a moment, by its setting
	Try      func(key string)          // what was just chosen for one, to hear it
	Level    func() float64
	Photo    func(w, h int) *Photo // the next one, or nil when there is none yet
	Warm     func(w, h int) bool   // has one made ahead, and says whether it is ready
	Turn     func(back bool) bool  // has the one before, or the one after, be the next
	Cast     func(v any)
	Live     func(camera string, w, h int) // whose video to show, or ""; nil when there is none to be had
	Again    func()                        // starts the device again
	Off      func()                        // switches it off; nil where that cannot be done
	Forget   func()                        // lets go of Home Assistant, so that it can be added again
	Erase    func()                        // takes it back to how it came; nil where that cannot be done
	Awake    func(bool)
	Call     func(what, who string)
	Measure  func()             // has Senses made anew
	Rooms    func()             // has Rooms made anew
	Named    func()             // tells Home Assistant the name and the room, which were changed here
	Act      func(what string)  // what needs no screen: talk, mute, play, stop, restart
	Join     func(setup.Choice) // brings it into a network; nil where that cannot be done
	Networks func(look bool)    // has Nets made anew, and looks for them once more before
	// Net has Wifi made anew. Before, it does what is asked for: look, again or join; nil where that cannot be done.
	Net func(what string, c setup.Choice)
}

// Photo is one ready to be shown.
type Photo struct {
	Image *image.RGBA // at least as large as the screen
	Whole bool        // all of the picture is on it
}

type layer int

const (
	onBase layer = iota
	onSettings
	onPanel
	onVoice
	onSaver
	onSplash
	onCall
)

// Shell is the screen.
type Shell struct {
	Model
	Set *settings.Store
	Own *face.Shelf // faces and themes of the owner's own; nil for none
	Do  Do
	dev *hw.Device

	posts   chan func(*Shell)
	touches chan hw.Touch
	shots   chan chan *image.RGBA

	w, h  int
	u     float32
	turn  hw.Turn
	clock func() time.Time
	now   time.Time
	dt    float64
	can   bool
	shown *image.RGBA // the canvas on the glass
	mixed *paint.Canvas
	hadUp bool

	look      look
	lookName  string
	night     bool
	surf      *surface.Surface
	room      surface.Room
	from      string // who serves the room pages
	castUp    bool
	castHouse bool
	castTold  string
	states    map[string]surface.State
	charts    map[string]surface.Chart
	clockSays [3]string
	pages     []page
	strip     glide               // in pages
	snaps     map[int]*image.RGBA // the room's pages as they were last seen, for while a new one is made

	faced                                             *drawn // the home screen, when it is one of the owner's own
	home, weather, calendar, sheet, sets, talk, calls view
	under                                             [7]*paint.Canvas
	underNo                                           int
	plan                                              planner
	visit                                             bool // the calendar was asked for, though it has no page of its own

	panel, setting, voiced, saved, called glide
	picking                               bool // whom to call
	later                                 bool // somebody does not want to bring it into a network now
	typing                                *writing
	nearAt                                int     // which page of the networks is up
	many                                  many    // fingers that are down together
	nap                                   nap     // what they woke the screen from
	slid                                  float64 // where a finger has a slider of the quick panel, 0 to 1
	sleeping                              bool    // the screen is off
	needs                                 bool    // there is something that is to be seen whatever the screen did
	touched                               time.Time
	forced                                bool // the screensaver was asked for
	saver                                 saver
	leaf                                  bool      // another photo was asked for
	waits                                 time.Time // the screensaver has waited for its first photo since then
	waited                                bool      // for nothing, the last time
	rests                                 atomic.Pointer[string]
	glass                                 atomic.Pointer[[2]int]
	splash                                *splash

	bars      bars
	glow      light
	spare     *paint.Canvas
	warm      int    // how much has been drawn ahead
	warmed    string // in which colors
	hurried   bool
	live      string // the camera whose video is coming
	liveWant  string // and the one asked for
	liveAt    time.Time
	unfold    string // the setting whose many choices are open
	lively    bool   // something moves by itself
	fingers   map[int]*finger
	pressed   string
	lastTap   time.Time
	hud       hud
	group     string // the settings page that is up
	seek      string // the part of it somebody came for
	roams     bool   // another network is being chosen there
	roll      float64
	rollMost  float64
	fling     float64
	touchedAt glow_   // what lights up on the home page
	landing   *finger // one that is just being put down
	due       *due    // the press it will have been, if it does not go anywhere
	struck    bool    // a press was heard, and nothing yet of its coming up

	light     lamp
	measured  time.Time
	sure      time.Time // until then a second touch forgets Home Assistant
	surer     time.Time // and until then one erases everything
	surest    time.Time // and until then one switches it off
	surely    time.Time // and until then one starts the Wi-Fi again
	anew      time.Time // and until then one starts it again
	motionAt  time.Time
	motionWas hw.Turn
	level     float64
	pace      pace
}

type page struct {
	kind string // calendar, weather, home or room
}

// New makes the screen for a device.
func New(d *hw.Device, set *settings.Store, do Do) *Shell {
	s := &Shell{Set: set, Do: do, dev: d, posts: make(chan func(*Shell), 256), touches: make(chan hw.Touch, 128), shots: make(chan chan *image.RGBA, 4),
		clock: time.Now, fingers: map[int]*finger{}, snaps: map[int]*image.RGBA{}, castHouse: true, states: map[string]surface.State{}, charts: map[string]surface.Chart{}}
	s.Zone = time.Local
	pw, ph := d.Screen.Size()
	s.size(pw, ph, s.wantTurn())
	set.Watch(func(k string) { s.Post(func(s *Shell) { s.changed(k) }) })
	return s
}

// Post hands the screen's goroutine something to do.
func (s *Shell) Post(f func(*Shell)) { s.posts <- f }

// Shot is a copy of what is on the screen.
func (s *Shell) Shot() *image.RGBA {
	c := make(chan *image.RGBA, 1)
	s.shots <- c
	select {
	case m := <-c:
		return m
	case <-time.After(5 * time.Second):
		return nil
	}
}

// Pace is how the frames went since it was last asked.
type Pace struct {
	Frames  int
	Slowest string
	Mean    string
	Late    int // that took longer than a thirtieth of a second
}

// Pace answers it, and begins again.
func (s *Shell) Pace() Pace {
	c := make(chan Pace, 1)
	s.Post(func(s *Shell) {
		p := s.pace
		m := time.Duration(0)
		if p.n > 0 {
			m = p.sum / time.Duration(p.n)
		}
		c <- Pace{p.n, p.most.Round(100 * time.Microsecond).String(), m.Round(100 * time.Microsecond).String(), p.late}
		s.pace = pace{}
	})
	return <-c
}

type pace struct {
	n, late   int
	sum, most time.Duration
}

// Splash shows how it starts again.
func (s *Shell) Splash() { s.Wake(); s.splash = newSplash(s.clock()) }

// Finger is a touch from elsewhere, in the picture's own pixels.
func (s *Shell) Finger(t hw.Touch) { s.touches <- t }

func (s *Shell) wantTurn() hw.Turn {
	pw, ph := s.dev.Screen.Size()
	if t, ok := hw.TurnTo(s.Set.Str("look.turn"), pw, ph); ok {
		return t
	}
	if s.dev.Motion != nil {
		if t, ok := s.dev.Motion.Held(); ok {
			return t
		}
	} else if t, ok := hw.TurnTo(s.dev.Stands, pw, ph); ok {
		return t
	}
	return s.turn
}

func (s *Shell) size(pw, ph int, t hw.Turn) {
	s.turn = t
	if t%180 != 0 {
		pw, ph = ph, pw
	}
	if s.w == pw && s.h == ph {
		s.lose()
		return
	}
	s.w, s.h, s.u = pw, ph, float32(min(pw, ph))/720*s.scale()
	s.glass.Store(&[2]int{pw, ph})
	s.mixed = paint.New(pw, ph)
	s.surf = surface.New(pw, ph)
	s.surf.Heard, s.surf.Lift = s.click, func() { s.lift(0) }
	s.surf.Stride, s.surf.Scale = s.Set.Stride(), float64(s.scale())
	s.surf.Send = func(c surface.Command) { s.Do.Cast(c) }
	s.snaps, s.under = map[int]*image.RGBA{}, [7]*paint.Canvas{}
	s.home, s.weather, s.calendar, s.sheet, s.sets, s.talk, s.calls = view{}, view{}, view{}, view{}, view{}, view{}, view{}
	s.saver, s.spare, s.warm = nil, nil, 0
	s.roll = 0
	s.fingers = map[int]*finger{}
	s.refreshRoom()
	for k, c := range s.charts {
		s.surf.SetChart(k, c)
	}
	for id, st := range s.states {
		s.surf.SetState(id, st)
	}
	s.surf.SetClock(s.clockSays[0])
	s.surf.SetDay(s.clockSays[1], s.clockSays[2])
	s.lose()
}

// Live is a picture from the camera that is looked at, as it happens.
func (s *Shell) Live(camera string, m *image.RGBA) {
	s.live, s.liveAt = camera, s.clock()
	s.surf.SetFrame(camera, true, m)
}

// lose forgets what is on the glass.
func (s *Shell) lose() { s.shown = nil }

// scale is how large everything is drawn, 1 where nobody chose.
func (s *Shell) scale() float32 {
	if n := s.Set.Num("look.size"); n > 0 {
		return float32(n) / 100
	}
	return 1
}

func (s *Shell) px(v float32) float32 { return v * s.u }
func (s *Shell) wide() bool           { return s.w > s.h }

// buzzes are how long the motor runs for the faintest click, and what the loudest adds, beyond what it
// takes the device's motor to be felt at all.
var buzzes = map[string][2]float64{"light": {0, 25}, "medium": {12, 36}, "strong": {30, 48}}

// loudly says whether a touch may be heard.
func (s *Shell) loudly() bool {
	return s.Set.Is("sound.click") && !(s.night && s.Set.Is("night.quiet"))
}

// lift is a key that comes up again, after a while when it only just went down.
func (s *Shell) lift(after time.Duration) {
	if s.struck && s.loudly() && s.Do.Lift != nil {
		s.Do.Lift(after)
	}
	s.struck = false
}

// stepped lets somebody hear how loud it is now.
func (s *Shell) stepped() {
	s.struck = false // that is the sound of letting go
	if s.Set.Str("sound.step") == "tap" {
		s.click(surface.Tap, .6)
	} else {
		s.Do.Sound("sound.step")
	}
}

// click is one of surface.Tap, Grip, Notch and Swipe, 0 to 1 strong. A slider is heard as it is taken and let go; on the way it is
// only felt.
func (s *Shell) click(what string, k float64) {
	if what == surface.Grip { // from here on it is like a key
		what = surface.Tap
	}
	if what == surface.Tap {
		if s.landing != nil { // it may be the beginning of a swipe: see due
			s.due, s.struck = &due{s.landing, k, s.clock()}, false
			return
		}
		s.struck = true
	}
	if what != surface.Notch && s.loudly() {
		s.Do.Tick(what, k)
	}
	if b, ok := buzzes[s.Set.Str("sound.buzz")]; ok && s.dev.Buzzer != nil {
		s.dev.Buzzer.Buzz(time.Duration(b[0]+b[1]*k*k) * time.Millisecond)
	}
}

func (s *Shell) changed(k string) {
	switch {
	case k == "touch.step" && s.surf != nil:
		s.surf.Stride = s.Set.Stride()
	case k == "look.turn":
		pw, ph := s.dev.Screen.Size()
		s.size(pw, ph, s.wantTurn())
	case k == "look.size":
		pw, ph := s.dev.Screen.Size()
		s.w = 0 // all of it anew
		s.size(pw, ph, s.turn)
	case strings.HasPrefix(k, "saver.") || strings.HasPrefix(k, "photos.") || strings.HasPrefix(k, "clock."):
		if s.saved.v < 1 || k == "saver.kind" {
			s.saver = nil
		}
	}
}

// blank is a canvas for the time being: the one last given back, or a new one.
func (s *Shell) blank() (c *paint.Canvas) {
	if c, s.spare = s.spare, nil; c == nil {
		c = paint.New(s.w, s.h)
	}
	return c
}

// ahead draws what may be wanted next while nobody is using the screen, one thing at a time, so that it
// is there at once when it is.
func (s *Shell) ahead() {
	if s.splash != nil || s.shown == nil || len(s.fingers) > 0 || s.clock().Sub(s.touched) < 1200*time.Millisecond || s.strip.v != s.strip.to ||
		s.panel.v != 0 || s.setting.v != 0 || s.voiced.v != 0 || s.saved.v != s.saved.to {
		return
	}
	if s.warmed != s.lookName {
		s.warm, s.warmed = 0, s.lookName
	}
	s.warm++
	switch i := s.warm; {
	case i == 1:
		s.drawPanel()
	case i == 2:
		if s.spare == nil {
			s.spare = paint.New(s.w, s.h)
		}
	case i == 3:
		s.drawSettings()
	case i-4 < len(s.pages):
		if i-4 != int(s.strip.v) {
			s.page(i-4, false)
		}
	case i-4-len(s.pages) < len(s.surf.Order()):
		s.glimpse(s.surf.Order()[i-4-len(s.pages)])
	default:
		s.warm = 1 << 20
		s.surf.Ahead()
	}
}

// Run shows and listens until ctx is done.
func (s *Shell) Run(ctx context.Context) {
	defer func() {
		if s.dev.Backlight != nil && ctx.Err() == nil {
			_ = s.dev.Backlight.Set(1)
		}
	}()
	s.now = s.clock()
	s.touched = s.now
	if s.splash == nil {
		s.splash = newSplash(s.now)
	}
	beat := time.NewTicker(200 * time.Millisecond)
	defer beat.Stop()
	timer := time.NewTimer(0)
	wait, asked := time.Duration(0), s.clock()
	pw, ph := s.dev.Screen.Size()
	for {
		var ready <-chan bool
		if !s.can {
			ready = s.dev.Screen.Ready()
		}
		var go_ <-chan time.Time
		if s.can {
			if d := wait - s.clock().Sub(asked); d > 0 {
				timer.Reset(d)
			} else {
				timer.Reset(0)
			}
			go_ = timer.C
		}
		// What has come is taken in before a frame is drawn, so the frame is the newest.
		for some := true; some; {
			select {
			case f := <-s.posts:
				f(s)
				wait = 0
			case t := <-s.dev.Touch:
				t.X, t.Y = upright(t.X, t.Y, pw, ph, s.turn)
				s.touch(t)
				wait = 0
			case t := <-s.touches:
				s.touch(t)
				wait = 0
			default:
				some = false
			}
		}
		select {
		case <-ctx.Done():
			return
		case f := <-s.posts:
			f(s)
			wait = 0
		case t := <-s.dev.Touch:
			t.X, t.Y = upright(t.X, t.Y, pw, ph, s.turn)
			s.touch(t)
			wait = 0
		case t := <-s.touches:
			s.touch(t)
			wait = 0
		case c := <-s.shots:
			m := image.NewRGBA(image.Rect(0, 0, s.w, s.h))
			if s.shown != nil {
				copy(m.Pix, s.shown.Pix)
			}
			c <- m
		case <-ready:
			s.can = true
		case <-beat.C:
			s.beat()
			s.ahead()
		case <-go_:
			s.rouse()
			if s.sleeping {
				wait, asked = time.Second, s.clock()
				continue
			}
			img, dirty, next := s.frame(s.clock())
			wait, asked = next, s.now
			if s.dev.Boost != nil && len(s.fingers) == 0 && (next == 0) != s.hurried {
				s.hurried = next == 0
				s.dev.Boost("picture", s.hurried)
			}
			if len(dirty) == 0 {
				wait = max(wait, 4*time.Millisecond)
				continue
			}
			err := s.dev.Screen.Show(img, dirty, s.turn)
			took := s.clock().Sub(s.now)
			s.pace.n++
			s.pace.sum += took
			s.pace.most = max(s.pace.most, took)
			if took > 33*time.Millisecond {
				s.pace.late++
			}
			if err != nil {
				slog.Error("The screen took no frame", "err", err)
				time.Sleep(time.Second)
				s.lose()
				continue
			}
			s.can = false
		}
	}
}

// upright turns a place on the panel into one on the picture.
func upright(x, y, pw, ph int, t hw.Turn) (int, int) {
	switch t {
	case 90:
		return y, pw - 1 - x
	case 180:
		return pw - 1 - x, ph - 1 - y
	case 270:
		return ph - 1 - y, x
	}
	return x, y
}

// beat is what goes by the clock and not by frames: which way up, how bright, how long untouched.
func (s *Shell) beat() {
	now := s.clock()
	if s.dev.Motion != nil && s.Set.Str("look.turn") == "auto" && now.Sub(s.motionAt) > 400*time.Millisecond && len(s.fingers) == 0 && s.splash == nil {
		s.motionAt = now
		if t, ok := s.dev.Motion.Held(); ok {
			if t != s.turn && t == s.motionWas {
				pw, ph := s.dev.Screen.Size()
				s.size(pw, ph, t)
			}
			s.motionWas = t
		}
	}
	if s.group == "sensors" && s.setting.to == 1 && s.Do.Measure != nil && now.Sub(s.measured) > time.Second {
		s.measured = now
		s.Do.Measure()
	}
	if s.group == "wifi" && s.setting.to == 1 && s.Do.Net != nil && now.Sub(s.measured) > 1500*time.Millisecond {
		s.measured = now
		s.Do.Net("", setup.Choice{})
	}
	idle := now.Sub(s.touched)
	busy := s.Voice.Phase != voice.Idle || s.Ringing != "" || s.Call.Phase != kin.Off || len(s.fingers) > 0 || s.splash != nil
	if busy {
		s.touched = now
	}
	if after := time.Duration(s.Set.Num("home.after") * float64(time.Minute)); !busy && idle > after && s.saved.to == 0 && !s.joining() {
		s.panel.to, s.setting.to, s.picking, s.plan = 0, 0, false, planner{}
		if to := s.Set.Str("home.page"); to != "stay" && s.strip.to == math.Trunc(s.strip.to) {
			kind := map[string]string{"clock": "home", "calendar": "calendar", "room": "room"}[to]
			for i, p := range s.pages {
				if p.kind == kind && s.at().kind != kind {
					s.strip.to = float64(i)
					break
				}
			}
		}
	}
	if s.visit && s.at().kind != "calendar" && s.strip.v == s.strip.to { // it is left, and goes
		s.visit = false
	}
	s.warmPhotos(idle)
	if !s.waits.IsZero() { // the screensaver is to start, and waits for its photo
		if busy || idle < now.Sub(s.waits) {
			s.waits = time.Time{}
		} else {
			s.sleep(s.forced)
		}
	}
	if s.Set.Is("saver.on") && !busy && !(s.joining() && !s.Joins.Known) && s.saved.to == 0 && s.waits.IsZero() && idle > time.Duration(s.Set.Num("saver.after")*float64(time.Minute)) {
		s.sleep(false)
	}
	if off := s.Set.Num("saver.off_after"); s.saved.to == 1 && off > 0 && idle > time.Duration((off+s.Set.Num("saver.after"))*float64(time.Minute)) {
		s.power(false)
	}
	night := s.isNight(now)
	if night != s.night {
		s.night, s.saver = night, nil
	}
	name := s.Set.Str("look.ground") + " " + s.Set.Str("look.color")
	theme, version := s.Own.Theme(s.Set.Str("look.theme"))
	if theme != nil {
		name = "theme " + s.Set.Str("look.theme") + version
	}
	if night && s.Set.Is("night.red") {
		name = "night"
	}
	if name != s.lookName {
		s.lookName = name
		if name == "night" {
			s.look = looks[name]
		} else if theme != nil {
			s.look = themed(theme)
		} else {
			c, _ := s.Set.Color("look.color")
			s.look = lookOf(s.Set.Str("look.ground"), c)
		}
	}
	s.light.beat(s, now)
}

func (s *Shell) isNight(now time.Time) bool { return s.Set.Night(now.In(s.Zone)) }

// sleep starts the screensaver, or puts the screen out.
func (s *Shell) sleep(forced bool) {
	if s.saved.to == 0 && !s.sleeping && s.kind() == "photos" && s.Do.Warm != nil {
		switch now := s.clock(); {
		case s.Do.Warm(s.w, s.h):
			s.waited = false
		case s.waited: // there were none before either
		case s.waits.IsZero():
			s.waits, s.forced = now, forced
			return
		case now.Sub(s.waits) < 8*time.Second:
			return
		default:
			s.waited = true
		}
	}
	s.waits = time.Time{}
	s.forced, s.saver = forced, nil
	s.saved.to = 1
	s.panel.to, s.setting.to, s.plan = 0, 0, planner{}
	if s.kind() == "dark" && !forced {
		s.power(false)
	}
}

// warmPhotos has the screensaver's first photo made while nobody touches the screen.
func (s *Shell) warmPhotos(idle time.Duration) {
	if s.Do.Warm == nil || !s.Set.Is("saver.on") || s.sleeping || idle < 1500*time.Millisecond || s.splash != nil {
		return
	}
	k := s.Set.Str("saver.kind")
	if s.night && s.Set.Str("night.saver") != "same" {
		k = s.Set.Str("night.saver")
	}
	if k == "photos" && s.saved.to == 0 || k == "mix" && strings.Contains(s.Set.Str("saver.mix"), "photos") && s.Rests() != "photos" {
		if s.Do.Warm(s.w, s.h) {
			s.waited = false
		}
	}
}

// Wake brings the screen back from wherever it was.
func (s *Shell) Wake() {
	s.waits = time.Time{}
	s.touched = s.clock()
	s.saved.to = 0
	s.power(true)
}

// rouse brings the screen back when a call, a timer or an answer begins. While it is off nothing is drawn, so this cannot
// wait for the next picture. Somebody who puts it out meanwhile has it stay out.
func (s *Shell) rouse() {
	is := s.Voice.Phase != voice.Idle || s.Ringing != "" || s.Call.Phase != kin.Off
	if is && !s.needs && s.sleeping {
		s.Wake()
	}
	s.needs = is
}

func (s *Shell) power(on bool) {
	if s.sleeping == !on {
		return
	}
	s.sleeping = !on
	if err := s.dev.Screen.Power(on); err != nil {
		slog.Warn("The panel could not be switched", "on", on, "err", err)
	}
	if on {
		s.lose()
		s.can = true
		s.light.now = -1
	}
	s.Do.Awake(on)
	s.tellRests()
}

// resting is which screensaver is up, or "".
func (s *Shell) resting() string {
	if s.sleeping || s.saved.to != 1 {
		return ""
	}
	if g, _ := s.saver.(*saving); g != nil {
		return g.kind
	}
	return s.kind()
}

func (s *Shell) tellRests() {
	if r := s.resting(); s.Rests() != r {
		s.rests.Store(&r)
	}
}

// Glass is how large the screen is, the way it is held, for anybody.
func (s *Shell) Glass() (w, h int) { g := s.glass.Load(); return g[0], g[1] }

// Rests is which screensaver is up, or "", for anybody.
func (s *Shell) Rests() string {
	if r := s.rests.Load(); r != nil {
		return *r
	}
	return ""
}

// Asleep says whether the screen is off.
func (s *Shell) Asleep() bool { return s.sleeping }

// Off puts the screen out until it is touched.
func (s *Shell) Off() { s.saved.to = 1; s.power(false) }

// Show turns to a page by name: home, weather, calendar, room or a number.
func (s *Shell) Show(kind string) {
	s.Wake()
	s.panel.to, s.setting.to = 0, 0
	if kind == "calendar" && !s.planned() {
		s.visit = true
		s.list()
	}
	for i, p := range s.pages {
		if p.kind == kind {
			if kind == "room" {
				s.surf.Page(s.entry())
			}
			s.strip.to = float64(i)
			return
		}
	}
}

// entry is the page a room's panel opens with.
func (s *Shell) entry() int {
	if all := s.surf.Order(); len(all) > 0 {
		return all[0]
	}
	return 0
}

// step goes to the page after this one, or with -1 to the one before, through those of the room's panel too.
func (s *Shell) step(by int) {
	if s.at().kind == "room" {
		all := s.surf.Order()
		if i := slices.Index(all, s.surf.Home(s.surf.At())) + by; i >= 0 && i < len(all) {
			s.surf.Page(all[i])
			return
		}
	}
	s.strip.to = min(max(math.Round(s.strip.to)+float64(by), 0), float64(len(s.pages)-1))
}

// planned says whether the calendar is one of the pages to swipe to.
func (s *Shell) planned() bool { return s.Agenda != nil && s.Set.Is("calendar.page") }

// Saver starts the screensaver now.
func (s *Shell) Saver() { s.sleep(true) }

func (s *Shell) at() page {
	i := int(math.Round(s.strip.to))
	if i < 0 || i >= len(s.pages) {
		return page{"home"}
	}
	return s.pages[i]
}

// list makes the row of pages, and stays on the one that is up. A room's panel is one of them, however many it has
// itself: those are turned with its keys.
func (s *Shell) list() {
	var p []page
	if s.planned() || s.visit {
		p = append(p, page{"calendar"})
	}
	if s.Set.Is("weather.on") && s.Weather != nil {
		p = append(p, page{"weather"})
	}
	p = append(p, page{"home"})
	if s.castShown() {
		p = append(p, page{"room"})
	}
	if slices.Equal(p, s.pages) {
		return
	}
	was := s.at()
	first := s.pages == nil
	s.pages = p
	for i, q := range p {
		if q == was || first && q.kind == "home" {
			s.strip.set(float64(i))
			return
		}
	}
	for i, q := range p {
		if q.kind == "home" {
			s.strip.set(float64(i))
		}
	}
}

func (s *Shell) castShown() bool {
	return s.from != ""
}

// From says who serves the room pages: "igor", "cast" or nobody.
func (s *Shell) From(who string) {
	if s.from != who {
		s.room, s.castTold, s.castUp, s.castHouse = surface.Room{}, "", false, true
		s.from = who
		if s.surf != nil {
			s.refreshRoom()
		}
	}
}

// frame draws the next picture: which canvas to show, where it changed, and when to come again.
func (s *Shell) frame(now time.Time) (*image.RGBA, []image.Rectangle, time.Duration) {
	s.dt = min(max(now.Sub(s.now).Seconds(), .001), .05)
	s.now = now
	defer s.tellRests()
	if s.lookName == "" {
		s.beat()
	}
	full := []image.Rectangle{image.Rect(0, 0, s.w, s.h)}
	if s.splash != nil && s.splash.draw(s, s.mixed) {
		first := s.shown != s.mixed.RGBA
		s.shown = s.mixed.RGBA
		if first {
			return s.shown, full, 0
		}
		return s.shown, s.splash.dirty(s), 0
	}
	leaving := s.splash != nil
	if leaving {
		s.list()
	}
	s.list()

	wantVoice := 0.
	if s.Voice.Phase != voice.Idle || s.Ringing != "" {
		wantVoice = 1
		if s.saved.to == 1 || s.sleeping {
			s.Wake()
		}
	}
	if wantVoice != s.voiced.to {
		s.voiced.to = wantVoice
	}
	s.called.to = 0
	if s.picking || s.Call.Phase != kin.Off {
		s.called.to = 1
		if s.saved.to == 1 || s.sleeping {
			s.Wake()
		}
	}
	moving := s.strip.step(s.dt, 11)
	if s.strip.v == s.strip.to && s.at().kind != "room" && !s.turning() { // it opens with its first page again
		s.surf.Page(s.entry())
	}
	moving = s.called.step(s.dt, 12) || moving
	for _, g := range []*glide{&s.panel, &s.setting} {
		moving = g.step(s.dt, 13) || moving
	}
	moving = s.voiced.step(s.dt, 12) || moving
	moving = s.lingers() || s.saved.step(s.dt, 5) || moving
	s.scroll()
	s.level = s.Do.Level()
	if s.Call.Phase == kin.Off {
		s.glow.step(s.dt, s.Voice.Phase, s.level, s.Ringing != "")
		s.bars.step(s.dt, s.Voice.Phase, &s.glow, s.Ringing != "")
	}
	s.lively = false

	// The highest layer that hides everything below it is where drawing begins.
	layers := []struct {
		is layer
		g  *glide
	}{{onSettings, &s.setting}, {onPanel, &s.panel}, {onCall, &s.called}, {onVoice, &s.voiced}, {onSaver, &s.saved}}
	from := -1
	for i, l := range layers {
		if l.g.v == 1 {
			from = i
		}
	}
	var img *image.RGBA
	var dirty []image.Rectangle
	wait := time.Duration(1<<62 - 1)
	if from < 0 {
		var again bool
		img, dirty, again = s.base()
		moving = moving || again
	} else {
		img, dirty, wait = s.layer(layers[from].is, nil)
	}
	for i := from + 1; i < len(layers); i++ {
		l := layers[i]
		if l.g.v <= 0 {
			if l.is == onSaver {
				s.saver = nil
			}
			if u := s.under[l.is]; u != nil {
				s.spare, s.under[l.is] = u, nil
			}
			continue
		}
		if s.under[l.is] == nil { // what it lies on stays as it was when it came
			s.under[l.is] = s.blank()
			s.under[l.is].Copy(img, 0, 0)
			s.underNo++
		}
		top, _, _ := s.layer(l.is, img)
		s.compose(l.is, img, top, float32(l.g.v))
		img, dirty = s.mixed.RGBA, full
		wait = 0
	}
	if s.lively {
		wait = min(wait, 33*time.Millisecond)
	}
	if leaving {
		if t := s.splash.fade(now); t < 1 {
			s.mixed.Copy(img, 0, 0)
			s.mixed.Blend(s.splash.last.RGBA, 0, 0, 1-t)
			s.shown = s.mixed.RGBA
			return s.shown, full, 0
		}
		s.splash = nil
	}
	img, dirty = s.hud.lay(s, img, dirty, &moving)
	if moving {
		wait = 0
	}
	if s.shown != img {
		s.shown, dirty = img, full
	}
	return img, dirty, min(wait, s.untilTick())
}

// untilTick is how long until something shown with the time changes.
func (s *Shell) untilTick() time.Duration {
	d := time.Second - time.Duration(s.now.Nanosecond())
	return max(d, 5*time.Millisecond)
}

func (s *Shell) layer(l layer, below *image.RGBA) (*image.RGBA, []image.Rectangle, time.Duration) {
	const never = time.Duration(1<<62 - 1)
	switch l {
	case onSettings:
		d := s.drawSettings()
		return s.sets.out.RGBA, d, never
	case onPanel:
		d := s.drawPanel()
		return s.sheet.out.RGBA, d, never
	case onCall:
		d := s.drawCall()
		return s.calls.out.RGBA, d, never
	case onVoice:
		d := s.drawVoice()
		return s.talk.out.RGBA, d, never
	}
	return s.drawSaver()
}

// compose lays a layer that is on its way over what is below it.
func (s *Shell) compose(l layer, below, top *image.RGBA, t float32) {
	c := s.mixed
	switch l {
	case onSettings:
		y := int(float32(s.h) * (1 - t))
		c.In(image.Rect(0, 0, s.w, y)).Copy(below, 0, 0)
		c.Copy(top, 0, y)
	case onPanel:
		sh := s.sheetHeight()
		y := int(float32(sh) * t)
		if below != c.RGBA {
			c.In(image.Rect(0, y, s.w, s.h)).Copy(below, 0, 0)
		}
		c.In(image.Rect(0, y, s.w, s.h)).Blend(top, 0, 0, t)
		c.In(image.Rect(0, 0, s.w, y)).Copy(top, 0, y-sh)
	default:
		if below != c.RGBA {
			c.Copy(below, 0, 0)
		}
		c.Blend(top, 0, 0, t)
	}
}

// base is the row of pages.
func (s *Shell) base() (*image.RGBA, []image.Rectangle, bool) {
	v := min(max(s.strip.v, -.25), float64(len(s.pages))-.75)
	i := int(math.Floor(v))
	part := v - float64(i)
	if part == 0 {
		return s.page(i, true)
	}
	c := s.mixed
	x := int(math.Round(part * float64(s.w)))
	put := func(i, at int) {
		if i < 0 || i >= len(s.pages) {
			c.Fill(image.Rect(at, 0, at+s.w, s.h), s.look.low)
			return
		}
		m, _, _ := s.page(i, false)
		c.Copy(m, at, 0)
	}
	put(i, -x)
	put(i+1, s.w-x)
	return c.RGBA, []image.Rectangle{c.Rect}, true
}

// page is one page's picture. up is whether it is the one that is there, or one going by.
func (s *Shell) page(i int, up bool) (*image.RGBA, []image.Rectangle, bool) {
	switch s.pages[i].kind {
	case "calendar":
		return s.calendar.outOf(s.drawCalendar())
	case "weather":
		return s.weather.outOf(s.drawWeather())
	case "home":
		if s.joining() {
			return s.home.outOf(s.drawJoin())
		}
		return s.home.outOf(s.drawHome())
	}
	if up {
		if !s.hadUp {
			s.hadUp = true
			s.Do.Cast(map[string]bool{"up": true})
		}
		d, more := s.surf.Step()
		s.watching()
		if m := s.snaps[s.surf.At()]; m != nil && s.surf.Building() { // its picture stands in until the page is made
			return m, nil, true
		}
		return s.surf.Canvas, d, more || s.surf.Building()
	}
	s.surf.Step()
	if !s.surf.Building() {
		return s.surf.Canvas, nil, true
	}
	if m := s.glimpse(s.surf.At()); m != nil {
		return m, nil, true
	}
	m := image.NewRGBA(image.Rect(0, 0, s.w, s.h))
	paint.On(m).Fill(m.Rect, s.look.low)
	return m, nil, true
}

// glimpse is the picture of one page of the room's panel, or the last there was of it, or nil.
func (s *Shell) glimpse(n int) *image.RGBA {
	if m := s.surf.Picture(n); m != nil {
		s.snaps[n] = m
	}
	return s.snaps[n]
}

func (v *view) outOf(d []image.Rectangle) (*image.RGBA, []image.Rectangle, bool) {
	return v.out.RGBA, d, false
}

var watched string

// watching tells Cast which cameras are looked at.
func (s *Shell) watching() {
	now := map[string][3]int{}
	if s.at().kind == "room" && s.saved.v == 0 {
		if n := s.surf.Watching(); n != nil {
			now = n
		}
	}
	big, size := "", [3]int{}
	for id, z := range now {
		if z[2] == 1 {
			big, size = strings.TrimSuffix(id, "+"), z
		}
	}
	if want := fmt.Sprint(big, size); want != s.liveWant && s.Do.Live != nil {
		s.liveWant, s.live = want, ""
		s.Do.Live(big, size[0], size[1])
	}
	if s.playing(big) { // no need for pictures of it as well
		delete(now, big+"+")
	}
	if is := fmt.Sprint(now); is != watched {
		watched = is
		s.Do.Cast(map[string]any{"watch": now})
	}
}

// playing says whether a camera's video comes.
func (s *Shell) playing(camera string) bool {
	return camera != "" && s.live == camera && s.clock().Sub(s.liveAt) < 3*time.Second
}

// Said takes in what Cast says of the room.
func (s *Shell) Said(m cast.Said) {
	if m.Frame != nil {
		if m.Frame.Large && s.playing(strings.TrimSuffix(m.Frame.Camera, "+")) {
			s.Do.Cast(map[string]bool{"got": true})
			return // the video is newer
		}
		s.surf.SetFrame(m.Frame.Camera, m.Frame.Large, m.Frame.Image)
		if m.Frame.Large {
			s.Do.Cast(map[string]bool{"got": true})
		}
		return
	}
	if m.Up != nil {
		if s.castUp = *m.Up; s.castUp {
			watched, s.hadUp = "", false
		}
	}
	if m.House != nil {
		s.castHouse = *m.House
	}
	for k, c := range m.Charts {
		s.charts[k] = c
		s.surf.SetChart(k, c)
	}
	switch {
	case m.Code != "":
		s.room = surface.Room{}
		s.castTold = "In BRUH Cast, let in the screen with the code " + m.Code[:len(m.Code)/2] + " " + m.Code[len(m.Code)/2:]
	case m.Problem != "":
		s.room, s.castTold = surface.Room{}, m.Problem
	case m.Room != nil:
		s.room, s.castTold = *m.Room, ""
		parts := 0
		for _, p := range m.Room.Pages {
			parts += len(p.Parts)
		}
		slog.Info("Room", "name", m.Room.Name, "things", len(m.Room.Things), "pages", len(m.Room.Pages), "parts", parts)
	}
	if m.Room != nil || m.Code != "" || m.Problem != "" || m.Up != nil || m.House != nil {
		s.refreshRoom()
	}
	for id, st := range m.States {
		s.states[id] = st
		s.surf.SetState(id, st)
	}
	if m.Clock != "" {
		s.clockSays[0] = m.Clock
	}
	if m.Half != nil {
		s.clockSays[1] = *m.Half
	}
	if m.Date != "" {
		s.clockSays[2] = m.Date
	}
	s.surf.SetClock(s.clockSays[0])
	s.surf.SetDay(s.clockSays[1], s.clockSays[2])
	if m.Note != "" {
		s.surf.Say(m.Note)
	}
}

func (s *Shell) refreshRoom() {
	r := s.room
	if r.Name == "" {
		r = surface.Room{Name: "Room controls", Theme: "evening"}
	}
	s.surf.SetRoom(r)
	told := s.castTold
	switch {
	case told != "":
	case !s.castUp:
		told = "No connection to " + map[string]string{"cast": "BRUH Cast", "igor": "Igor Hub"}[s.from]
	case !s.castHouse:
		told = "No connection to Home Assistant"
	case s.room.Name == "":
		told = "One moment"
	}
	s.surf.SetTrouble(told)
}
