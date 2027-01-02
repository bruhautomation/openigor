package ui

import (
	"math"
	"slices"
	"strings"
	"time"

	"github.com/bruhautomation/igor/internal/hw"
	"github.com/bruhautomation/igor/internal/kin"
	"github.com/bruhautomation/igor/internal/surface"
	"github.com/bruhautomation/igor/internal/voice"
)

// What a finger turned out to be doing.
type doing int

const (
	undecided doing = iota
	nothing         // it is spent
	turning         // the pages follow it
	pulling         // the quick panel follows it
	leaving         // the quick panel or the settings go away with it
	rolling         // the settings scroll with it
	sliding         // a control follows it
	surfing         // it is on a room's control
	holding         // it was held
	rousing         // it woke the screen, and may yet be a tap or be held
	joined          // it is one of several
)

type finger struct {
	x0, y0, x, y int
	began        time.Time
	what         doing
	on           layer
	part         *part
	edge         int // -1 the top, 1 the bottom
	from         float64
	page         float64     // the one the pages were at, or on their way to, when it took hold of them
	trail        []footprint // where it was lately
	since        time.Time   // when it came down, by the clock of the touch itself
	held         bool
	quiet        bool // what it is on makes no sound
	down         bool // it pressed a key that has not come up yet
}

// footprint is where a finger was, and when. That is the time of the touch itself: while a picture is drawn, several of
// them wait, and by the time they are looked at they would all seem to have come at once.
type footprint struct {
	x, y int
	at   time.Time
}

func (f *finger) been(x, y int, at time.Time) {
	if n := len(f.trail); n > 0 && !at.After(f.trail[n-1].at) {
		f.trail[n-1].x, f.trail[n-1].y = x, y
		return
	}
	if f.trail = append(f.trail, footprint{x, y, at}); len(f.trail) > 24 {
		f.trail = slices.Delete(f.trail, 0, 8)
	}
}

// pace is how fast it went as it left the screen, in pixels a second: over its last tenth of a second. One that
// rested before it was lifted did not go at all.
func (f *finger) pace(left time.Time) (x, y float64) {
	n := len(f.trail) - 1
	if n < 1 || left.Sub(f.trail[n].at) > 90*time.Millisecond {
		return 0, 0
	}
	last, i := f.trail[n], n-1
	for i > 0 && last.at.Sub(f.trail[i-1].at) <= 100*time.Millisecond {
		i--
	}
	dt := max(last.at.Sub(f.trail[i].at).Seconds(), .008)
	return float64(last.x-f.trail[i].x) / dt, float64(last.y-f.trail[i].y) / dt
}

// when is the time of a touch, on the clock that now is of.
func when(t hw.Touch, now time.Time) time.Time {
	if late := now.Sub(t.At); late < 0 || late > time.Second {
		return now
	}
	return t.At
}

// twice is how soon a second tap has to come to be one with the first.
const twice = 350 * time.Millisecond

// due is a press that is not heard yet. A swipe begins on a button as often as not, and must not sound like one: so it
// waits until the finger is lifted, or has stayed where it is for a moment.
type due struct {
	f  *finger
	k  float64
	at time.Time
}

const stays = 250 * time.Millisecond

// strike lets it be heard.
func (s *Shell) strike() {
	if d := s.due; d != nil {
		s.due = nil
		s.click(surface.Tap, d.k)
	}
}

// ripe strikes, or lights up, what a finger keeps down.
func (s *Shell) ripe() {
	s.kindle()
	d := s.due
	if d == nil || s.clock().Sub(d.at) < stays || math.Hypot(float64(d.f.x-d.f.x0), float64(d.f.y-d.f.y0)) > float64(4*s.u) {
		return
	}
	for id, f := range s.fingers {
		if f == d.f && s.presses(id, f) {
			s.strike()
		}
	}
}

// presses says whether a finger does what is under it if it is lifted now.
func (s *Shell) presses(id int, f *finger) bool {
	return f.what == undecided && !f.held || f.what == sliding || f.what == surfing && s.surf.Taps(id)
}

// glow_ is what a touch lights up on the home page. Nothing sounds there, so that is how one sees that it can be touched.
type glow_ struct {
	id   string
	till time.Time
}

const (
	warms  = 70 * time.Millisecond // a finger stays that long before anything lights up, or every swipe would flash
	shines = 260 * time.Millisecond
)

// kindle lights up what a finger rests on.
func (s *Shell) kindle() {
	if s.pressed != "" {
		return
	}
	for _, f := range s.fingers {
		if f.quiet && f.what == undecided && s.clock().Sub(f.began) >= warms && math.Hypot(float64(f.x-f.x0), float64(f.y-f.y0)) < float64(6*s.u) {
			s.pressed = f.part.id
		}
	}
}

// shine keeps it lit for a moment after a tap, however short that was.
func (s *Shell) shine(id string) {
	s.touchedAt = glow_{id, s.clock().Add(shines)}
	if b, ok := buzzes[s.Set.Str("sound.buzz")]; ok && s.dev.Buzzer != nil {
		s.dev.Buzzer.Buzz(time.Duration(b[0]+b[1]*.64) * time.Millisecond)
	}
	time.AfterFunc(shines+5*time.Millisecond, func() { s.Post(func(*Shell) {}) })
}

// nap is what a touch interrupted. Until its fingers are gone, and a second tap would have come, whatever
// touches the screen belongs to the waking: it can be a tap, a swipe or a hold, and presses nothing.
type nap struct {
	was   bool
	saver string    // which screensaver it was; "" when the screen was off
	until time.Time // the zero time while fingers are down
}

func (n nap) lasts(now time.Time) bool { return n.was && (n.until.IsZero() || now.Before(n.until)) }

func (s *Shell) topLayer() layer {
	switch {
	case s.splash != nil:
		return onSplash
	case s.saved.to == 1:
		return onSaver
	case s.voiced.to == 1:
		return onVoice
	case s.called.to == 1:
		return onCall
	case s.panel.to == 1 || s.panel.v > .02:
		return onPanel
	case s.setting.to == 1:
		return onSettings
	}
	return onBase
}

func (s *Shell) touch(t hw.Touch) {
	now := s.clock()
	s.touched = now
	if s.dev.Boost != nil {
		s.dev.Boost("finger", t.Phase < hw.Up)
	}
	switch t.Phase {
	case hw.Down:
		s.down(t, now)
	case hw.Move:
		if f := s.fingers[t.ID]; f != nil {
			s.move(t.ID, f, t, now)
		}
	case hw.Lost:
		if f := s.fingers[t.ID]; f != nil {
			delete(s.fingers, t.ID)
			s.pressed = ""
			if s.due != nil && s.due.f == f {
				s.due = nil // it was no press, so nothing sounds
			}
			switch f.what {
			case surfing:
				s.surf.Up(t.ID, true)
			case undecided, rousing:
				if f.down {
					f.down = false
					s.lift(0)
				}
			default:
				s.up(t.ID, f, t, now)
			}
			if len(s.fingers) == 0 {
				s.many.done = true // they were no tap of several fingers
				s.parted(now)
			}
		}
	case hw.Up:
		if f := s.fingers[t.ID]; f != nil {
			delete(s.fingers, t.ID)
			s.up(t.ID, f, t, now)
			s.pressed = ""
			if len(s.fingers) == 0 {
				if s.nap.was {
					s.nap.until = now.Add(twice)
				}
				s.parted(now)
			}
		}
	}
}

func (s *Shell) view(l layer) *view {
	switch l {
	case onSettings:
		return &s.sets
	case onPanel:
		return &s.sheet
	case onVoice:
		return &s.talk
	case onCall:
		return &s.calls
	case onBase:
		switch s.at().kind {
		case "home":
			return &s.home
		case "weather":
			return &s.weather
		case "calendar":
			return &s.calendar
		}
	}
	return nil
}

func (s *Shell) down(t hw.Touch, now time.Time) {
	l := s.topLayer()
	f := &finger{x0: t.X, y0: t.Y, x: t.X, y: t.Y, began: now, on: l, since: when(t, now), trail: []footprint{{t.X, t.Y, when(t, now)}}}
	if l == onSaver || s.sleeping { // whatever it turns out to be, it wakes the screen
		if len(s.fingers) == 0 {
			s.nap = nap{was: true, saver: s.resting()}
			s.lastTap = time.Time{}
		}
		s.Wake()
	}
	if s.nap.lasts(now) { // there is nothing to press yet
		f.on, f.what, s.nap.until = onBase, rousing, time.Time{}
		if len(s.fingers) == 0 {
			s.many = many{}
		} else if !s.joins(f, now) {
			f.what = nothing
		}
		s.fingers[t.ID] = f
		return
	}
	s.nap = nap{}
	if l == onSplash {
		return
	}
	if len(s.fingers) == 0 {
		s.many = many{}
	} else if l == onBase && s.joins(f, now) {
		s.fingers[t.ID] = f
		return
	}
	s.fingers[t.ID] = f
	if l == onSettings && s.tipOf != "" { // any touch puts an explanation away; one on its own i does so when it is lifted
		if p := s.sets.hit(t.X, t.Y, s.u); p == nil || p.id != "i:"+s.tipOf {
			s.tipOf = ""
		}
	}
	if e := int(26 * s.u); l == onBase || l == onPanel || l == onSettings {
		if t.Y < e {
			f.edge = -1
		} else if t.Y >= s.h-e {
			f.edge = 1
		}
	}
	if f.edge != 0 {
		return
	}
	s.strike() // that of a finger before this one
	s.landing = f
	s.press(t.ID, f, t)
	if s.landing = nil; s.due != nil {
		time.AfterFunc(stays+5*time.Millisecond, func() { s.Post((*Shell).ripe) })
	}
}

// many is what several fingers do together: a tap, a swipe one way, or a slide that sets something.
type many struct {
	most   int // how many there were at once; 0 while they are not together
	began  time.Time
	moved  bool    // it is no tap any more
	done   bool    // it did what it is for
	dx, dy float64 // how far they went, all of them taken as one
	sets   string  // what they slide, "volume" or "bright"
	across bool    // and which way
	from   float64 // where it was, 0 to 1
	now    float64
	since  time.Time
}

var fingers = []string{"two", "three", "four"}

// name is how the settings call so many fingers.
func (m many) name() string { return fingers[min(max(m.most, 2), 4)-2] }

// joins has one more finger belong to those that are on the screen, if together they can mean something.
func (s *Shell) joins(f *finger, now time.Time) bool {
	m := &s.many
	if m.most == 0 {
		if len(s.fingers) != 1 || !slices.ContainsFunc(together, func(k string) bool { return s.Set.Str(k) != "nothing" }) {
			return false
		}
		for id, g := range s.fingers {
			if g.what != undecided && g.what != rousing && (g.what != surfing || now.Sub(g.began) >= 250*time.Millisecond) {
				return false
			}
			s.struck = false
			s.surf.Up(id, true)
			g.what = joined
			m.began = g.began
		}
		s.pressed = ""
	}
	f.what = joined
	m.most = max(m.most, len(s.fingers)+1)
	switch {
	case m.sets != "" && now.Sub(m.since) < 200*time.Millisecond: // it is one that came a little late
		s.slideTo(m.from)
		m.sets = ""
	case m.sets != "":
		return true
	}
	m.dx, m.dy = 0, 0
	return true
}

// together are the settings for what several fingers do.
var together = func() (out []string) {
	for _, n := range fingers {
		out = append(out, "gesture."+n, "gesture."+n+".across", "gesture."+n+".tap")
	}
	return out
}()

// going is one of several fingers that moved so far. What they do is decided once, by how many they are and
// which way they go.
func (s *Shell) going(dx, dy float64, now time.Time) {
	m, n := &s.many, float64(len(s.fingers))
	if m.done {
		return
	}
	m.dx, m.dy = m.dx+dx/n, m.dy+dy/n
	if m.sets != "" {
		part := -m.dy / float64(s.h)
		if m.across {
			part = m.dx / float64(s.w)
		}
		m.now = s.snap(m.now, m.from+part*1.25) // nobody starts at the very edge
		s.slideTo(m.now)
		return
	}
	far, u := max(math.Abs(m.dx), math.Abs(m.dy)), float64(s.u)
	if far < 13*u {
		return
	}
	m.moved, m.across = true, math.Abs(m.dx) > math.Abs(m.dy)*1.25
	key, way := m.name(), map[bool]string{true: "up", false: "down"}[m.dy < 0]
	if m.across {
		key, way = key+".across", map[bool]string{true: "left", false: "right"}[m.dx < 0]
	}
	switch does := s.Set.Str("gesture." + key); {
	case does == "swipe" && far > 70*u:
		m.done = true
		s.gesture(s.nap, m.name()+"."+way)
	case (does == "volume" || does == "bright") && far > 22*u: // from here on, without a jump
		if does == "volume" && s.dev.Speaker == nil {
			return
		}
		m.sets, m.from, m.since, m.dx, m.dy = does, s.levelOf(does), now, 0, 0
		m.now = m.from
		s.slideTo(m.from)
	}
}

// snap has something that was at was, 0 to 1, go in the steps somebody chose.
func (s *Shell) snap(was, v float64) float64 {
	step := s.Set.Stride()
	if step <= 1 {
		return min(max(v, 0), 1)
	}
	return surface.Snap(was*100, v*100, step) / 100
}

// levelOf is where the volume or the brightness is, 0 to 1.
func (s *Shell) levelOf(what string) float64 {
	if what == "volume" {
		return s.Set.Num("sound.level") / 100
	}
	v := s.Set.Num("bright.level") / 100
	if s.night {
		return s.Set.Num("night.bright") / 100
	} else if s.dev.Light != nil && s.Set.Is("bright.auto") && s.light.share > 0 {
		return max(v*s.light.share, s.Set.Num("bright.least")/100)
	}
	return v
}

// slideTo follows the fingers. It makes no sound on the way.
func (s *Shell) slideTo(v float64) {
	v = min(max(v, 0), 1)
	if s.many.sets == "volume" {
		_ = s.Set.Set("sound.level", v*100)
		s.hud.bar("volume", v, s.now)
		return
	}
	v = max(v, .02)
	s.brightness(v)
	s.hud.bar("sun", v, s.now)
}

// parted is when the last of them is gone.
func (s *Shell) parted(now time.Time) {
	m := s.many
	s.many = many{}
	if m.sets == "volume" {
		s.stepped()
	}
	if m.most > 1 && !m.moved && !m.done && now.Sub(m.began) < 600*time.Millisecond {
		s.gesture(s.nap, m.name()+".tap")
	}
}

// press gives a finger what is under it.
func (s *Shell) press(id int, f *finger, t hw.Touch) {
	if v := s.view(f.on); v != nil {
		if p := v.hit(t.X, t.Y, s.u); p != nil {
			f.part = p
			if v == &s.home { // it makes no sound: a swipe begins here most of the time
				f.quiet = true
				time.AfterFunc(warms+5*time.Millisecond, func() { s.Post((*Shell).ripe) })
				return
			}
			s.pressed = p.id
			switch {
			case p.roll: // it may only be there to pull the list by: it clicks once it is a tap
			case p.tap != nil:
				f.down = true
				s.click(surface.Tap, .8)
			default:
				s.click(surface.Grip, .8)
			}
			if p.slide != nil && p.tap == nil && !p.roll {
				f.what = sliding
				p.slide(hw.Down, float32(t.X), float32(t.Y))
			}
		} else if f.on == onSettings {
			s.fling = 0
		}
		return
	}
	if s.at().kind == "room" && s.strip.v == s.strip.to {
		s.surf.Down(id, t.X, t.Y)
		if held, _ := s.surf.Held(id); held {
			f.what = surfing
		}
	}
}

func (s *Shell) move(id int, f *finger, t hw.Touch, now time.Time) {
	f.been(t.X, t.Y, when(t, now))
	if f.what == joined {
		s.going(float64(t.X-f.x), float64(t.Y-f.y), now)
		f.x, f.y = t.X, t.Y
		return
	}
	f.x, f.y = t.X, t.Y
	dx, dy := t.X-f.x0, t.Y-f.y0
	far := math.Hypot(float64(dx), float64(dy)) > float64(13*s.u)
	across := abs(dx) > abs(dy)*5/4
	if f.on == onBase && f.edge == 0 { // nothing there goes up or down, and a thumb goes in a curve
		across = abs(dx) > abs(dy)*3/4
	}
	switch f.what {
	case undecided:
		if far {
			s.decide(id, f, t, across, dx, dy)
		}
	case rousing:
		if far {
			f.what = nothing
		}
	case surfing:
		if _, moves := s.surf.Held(id); far && !moves && across { // a key does not mind being let go
			s.struck = false
			s.surf.Up(id, true)
			f.what = undecided
			s.decide(id, f, t, across, dx, dy)
			return
		}
		if s.surf.Move(id, t.X, t.Y); s.due != nil && s.due.f == f && s.surf.Slides(id) {
			s.strike()
		}
	case turning:
		v := f.from - float64(dx)/float64(s.w)
		if most := float64(len(s.pages) - 1); v < 0 { // past the end it only gives a little
			v = -.22 * (1 - math.Exp(v*2.4))
		} else if v > most {
			v = most + .22*(1-math.Exp((most-v)*2.4))
		}
		s.strip.set(v)
	case pulling, leaving:
		h := float64(s.sheetHeight())
		if f.on == onSettings {
			s.setting.set(min(max(f.from-float64(dy)/float64(s.h), .003), 1))
			return
		}
		s.panel.set(min(max(f.from+float64(dy)/h, .003), 1))
		if f.what == pulling {
			s.panel.set(min(max(float64(t.Y)/h, .003), 1))
		}
	case rolling:
		s.roll = f.from - float64(dy)
		if s.roll < 0 {
			s.roll *= .35
		} else if s.roll > s.rollMost {
			s.roll = s.rollMost + (s.roll-s.rollMost)*.35
		}
	case sliding:
		if s.due != nil && s.due.f == f && far {
			s.strike()
		}
		f.part.slide(hw.Move, float32(t.X), float32(t.Y))
	}
}

// turning says whether a finger holds the row of pages.
func (s *Shell) turning() bool {
	for _, f := range s.fingers {
		if f.what == turning {
			return true
		}
	}
	return false
}

func abs(v int) int { return max(v, -v) }

func (s *Shell) decide(id int, f *finger, t hw.Touch, across bool, dx, dy int) {
	s.pressed, s.struck = "", false
	f.x0, f.y0 = t.X, t.Y // it starts from here, without a jump
	switch {
	case f.edge == -1 && dy > 0 && !across:
		if s.Set.Str("gesture.top") == "panel" && f.on != onPanel {
			f.what = pulling
		} else {
			f.what = nothing
			s.act(s.Set.Str("gesture.top"), surface.Swipe)
		}
	case f.edge == 1 && dy < 0 && !across:
		f.what = nothing
		if f.on != onBase {
			s.panel.to, s.setting.to = 0, 0
			return
		}
		s.act(s.Set.Str("gesture.bottom"), surface.Swipe)
	case f.on == onPanel:
		if f.part != nil && f.part.slide != nil && across {
			f.what = sliding
			s.click(surface.Grip, .8)
			f.part.slide(hw.Down, float32(t.X), float32(t.Y))
		} else if dy < 0 {
			f.what, f.from = leaving, s.panel.v
		} else {
			f.what = nothing
		}
	case f.on == onSettings:
		switch {
		case f.part != nil && f.part.slide != nil && across:
			f.what = sliding
			s.click(surface.Grip, .8)
			f.part.slide(hw.Down, float32(t.X), float32(t.Y))
		case !across && s.rollMost > 0:
			f.what, f.from = rolling, s.roll
		case across && dx > 0: // back, as everywhere
			f.what = nothing
			s.click(surface.Swipe, 1)
			s.back()
		default:
			f.what = nothing
		}
	case f.on == onBase && across && s.Set.Is("gesture.pages") && len(s.pages) > 1:
		f.what, f.from, f.page = turning, s.strip.v, math.Round(s.strip.to)
	default:
		f.what = nothing
	}
}

func (s *Shell) up(id int, f *finger, t hw.Touch, now time.Time) {
	vx, vy := f.pace(when(t, now))
	if s.due != nil && s.due.f == f && f.what != sliding {
		if s.presses(id, f) {
			s.strike()
			s.lift(70 * time.Millisecond)
		}
		s.due = nil
	}
	if f.down {
		f.down = false
		s.lift(0)
	}
	switch f.what {
	case undecided:
		if f.held {
			return
		}
		if f.edge != 0 && f.part == nil {
			s.press(id, f, t)
			if f.what == surfing {
				s.surf.Up(id, false)
				return
			}
			if f.what == sliding {
				f.part.slide(hw.Up, float32(t.X), float32(t.Y))
				return
			}
		}
		if p := f.part; p != nil {
			if p.tap != nil {
				if f.down {
					f.down = false
					s.lift(50 * time.Millisecond)
				} else if p.roll {
					s.click(surface.Tap, .8)
					s.lift(70 * time.Millisecond)
				} else if f.on == onBase && s.at().kind == "home" {
					s.shine(p.id)
				}
				p.tap()
			} else if p.slide != nil {
				p.slide(hw.Down, float32(t.X), float32(t.Y))
				p.slide(hw.Up, float32(t.X), float32(t.Y))
			}
			return
		}
		switch {
		case f.on == onVoice:
			s.hush()
		case f.on == onCall:
			s.picking = false
		case f.on == onPanel:
			if t.Y > s.sheetHeight() {
				s.panel.to = 0
			}
		case f.on == onBase:
			s.tapped(now)
		}
	case surfing:
		s.surf.Up(id, false)
	case turning:
		s.strip.to = min(max(f.page+s.turned(f, vx, when(t, now).Sub(f.since) < 450*time.Millisecond), 0), float64(len(s.pages)-1))
		if s.strip.to != f.page {
			s.click(surface.Swipe, 1)
		}
	case pulling, leaving:
		g, was := &s.panel, math.Round(f.from)
		if f.on == onSettings {
			g = &s.setting
		}
		switch {
		case vy > 160*float64(s.u):
			g.to = 1
		case vy < -160*float64(s.u):
			g.to = 0
		case math.Abs(g.v-was) > .25:
			g.to = 1 - was
		default:
			g.to = was
		}
	case rolling:
		s.fling = -vy
	case sliding:
		quick := s.due != nil && s.due.f == f // nothing was heard yet
		s.struck = s.struck || quick
		f.part.slide(hw.Up, float32(t.X), float32(t.Y))
		if s.struck && quick { // else the slider has said something itself
			s.strike()
			s.lift(70 * time.Millisecond)
		} else {
			s.lift(0)
		}
		if quick {
			s.due = nil
		}
	case rousing:
		s.tapped(now)
	}
}

// turned is how many pages a finger turned that let go of them: 1, -1, or 0 when they go back to where they were. A
// flick is enough, however short, and so is a fifth of the way without any haste. A brief touch is a flick also when
// the finger was slower at its end, or the screen noticed late that it is gone. Whoever ends by going the other way
// has thought better of it.
func (s *Shell) turned(f *finger, vx float64, brief bool) float64 {
	went, off := s.strip.v-f.from, s.strip.v-f.page
	switch flick := 160 * float64(s.u); {
	case vx < -flick && went > 0:
		return 1
	case vx > flick && went < 0:
		return -1
	case math.Abs(vx) > flick:
		return 0
	case off > .2 && went > .1, brief && went > .015:
		return 1
	case off < -.2 && went < -.1, brief && went < -.015:
		return -1
	}
	return 0
}

// tapped is one finger on an empty place, or on a screen that was resting. That counts as an empty place on
// the page that was behind the screensaver.
func (s *Shell) tapped(now time.Time) {
	if now.Sub(s.lastTap) < twice {
		s.lastTap = time.Time{}
		s.gesture(s.nap, "double")
		return
	}
	s.lastTap = now
	if k := s.at().kind; k == "room" || k == "calendar" { // there a miss is only a miss
		return
	}
	n := s.nap
	if n.was && n.saver == "" { // nobody could see what they tapped
		return
	}
	if s.Set.Str("gesture.double") == "nothing" {
		s.gesture(n, "tap")
		return
	}
	time.AfterFunc(twice, func() {
		s.Post(func(s *Shell) {
			if s.lastTap.Equal(now) { // no second one came
				s.gesture(n, "tap")
			}
		})
	})
}

// gesture does what the fingers were given to do, by the end of its setting's key. It is the same wherever
// they were; what they woke stays awake, unless they are to turn its photos or put the screen out.
func (s *Shell) gesture(n nap, key string) {
	what := s.Set.Str("gesture." + key)
	if n.was {
		switch {
		case what == "saver", n.saver == "" && (what == "screen" || what == "off"): // it is no use to go back to where it came from
			return
		case turns(what) && n.saver == "photos":
			s.saved.to = 1
		}
	}
	switch {
	case key == "hold": // it was felt when it began
		s.Act(what)
	case !n.was && s.topLayer() == onBase && s.at().kind == "home": // the page has no sounds of its own
		s.Act(what)
	case strings.HasSuffix(key, "tap"), key == "double":
		s.act(what, surface.Tap)
	default:
		s.act(what, surface.Swipe)
	}
}

func turns(what string) bool { return strings.HasPrefix(what, "photo-") }

// lingers says whether the photos stay in view until it is known if the fingers are to turn them.
func (s *Shell) lingers() bool {
	if s.nap.saver != "photos" || s.many.sets != "" || !s.nap.until.IsZero() && s.now.Sub(s.nap.until) > 60*time.Millisecond {
		return false
	}
	for _, f := range s.fingers {
		if f.what == holding {
			return false
		}
	}
	return slices.ContainsFunc([]string{"tap", "double", "hold", "two.tap", "three.tap", "four.tap", "two.up", "two.down", "two.left", "two.right",
		"three.up", "three.down", "three.left", "three.right", "four.up", "four.down", "four.left", "four.right"}, func(k string) bool { return turns(s.Set.Str("gesture." + k)) })
}

// scroll carries on what a finger flung, and brings back what was pulled too far. It also notices a
// finger that stays where it is.
func (s *Shell) scroll() {
	held := false
	s.ripe()
	for _, f := range s.fingers {
		held = held || f.what == rolling
		if len(s.fingers) != 1 || s.now.Sub(f.began) < 600*time.Millisecond {
			continue
		}
		switch {
		case f.what == undecided && !f.held && (f.part == nil || f.part.slide == nil) && f.edge == 0 && f.on == onBase:
			s.pressed = "" // the tile under it is not tapped
		case f.what == rousing:
		default:
			continue
		}
		f.held, f.what = true, holding
		s.click(surface.Tap, 1)
		s.gesture(s.nap, "hold")
	}
	if held {
		return
	}
	if s.fling != 0 {
		s.roll += s.fling * s.dt
		s.fling *= math.Exp(-s.dt * 3.2)
		if math.Abs(s.fling) < 12 {
			s.fling = 0
		}
	}
	if to := min(max(s.roll, 0), s.rollMost); to != s.roll {
		s.fling *= math.Exp(-s.dt * 22)
		if s.roll += (to - s.roll) * min(s.dt*14, 1); math.Abs(to-s.roll) < .5 {
			s.roll = to
		}
	}
}

// moving says whether the settings still go on their own, or a finger is being waited for.
func (s *Shell) restless() bool {
	if s.fling != 0 || s.roll < 0 || s.roll > s.rollMost {
		return true
	}
	return false
}

func (s *Shell) hush() {
	if s.Ringing != "" {
		s.Do.Quiet()
	}
	if s.Voice.Phase != voice.Idle {
		s.Do.Cancel()
	}
}

// Near is something that came close to the screen.
func (s *Shell) Near() {
	what := s.Set.Str("near.wake")
	switch {
	case what == "nothing" || what == "":
	case !s.sleeping && s.saved.to == 0: // in use
		s.touched = s.clock()
	case s.sleeping && !s.Set.Is("near.off"), s.night && !s.Set.Is("near.night"):
	default:
		s.Wake()
		if what != "wake" {
			s.Act(what)
		}
	}
}

// act does what a gesture is for, with the sound of a tap or a swipe.
func (s *Shell) act(what, how string) {
	if what != "nothing" {
		s.click(how, map[string]float64{surface.Tap: .5, surface.Swipe: 1}[how])
	}
	s.Act(what)
}

// Act does what a swipe, a button or a movement was given to do.
func (s *Shell) Act(what string) {
	switch what {
	case "nothing", "ha", "repeat":
	case "screen":
		if s.sleeping {
			s.Wake()
		} else {
			s.panel.to, s.setting.to = 0, 0
			s.Off()
		}
	case "wake":
		s.Wake()
	case "off":
		s.Off()
	case "panel":
		s.Wake()
		s.panel.to = 1 - s.panel.to
		s.setting.to = 0
	case "home", "weather", "calendar", "room":
		s.Show(what)
	case "next", "previous":
		s.Wake()
		s.step(map[string]int{"next": 1, "previous": -1}[what])
	case "saver":
		s.Saver()
	case "photo-next", "photo-back":
		if s.resting() == "photos" && s.Do.Turn != nil && s.Do.Turn(what == "photo-back") {
			s.leaf = true
		}
	case "power-menu":
		s.OpenSettings("battery")
	case "settings":
		s.OpenSettings("")
	case "night":
		s.Set.Nightfall(!s.night)
	case "brighter", "darker":
		s.Wake()
		v := max(s.Set.Nudge(s.levelOf("bright")*100, 10, what == "brighter")/100, .02)
		s.brightness(v)
		s.hud.bar("sun", v, s.now)
	case "volume-up":
		s.VolumeStep(true)
	case "volume-down":
		s.VolumeStep(false)
	case "mute":
		s.Do.Act(what)
		if s.Set.Is("voice.mute") {
			s.Say("micoff", "Microphone off")
		} else {
			s.Say("mic", "Microphone on")
		}
	case "intercom":
		if s.Call.Phase != kin.Off || s.picking {
			s.picking = false
			s.Do.Call("end", "")
			return
		}
		s.Pick()
	case "talk":
		s.Wake()
		s.Do.Act(what)
	default:
		s.Do.Act(what)
	}
}

// brightness is a hand on it: in a room whose light is followed, it moves what is made of that light.
func (s *Shell) brightness(v float64) {
	key := "bright.level"
	if s.night {
		key = "night.bright"
	} else if k := s.light.share; s.Set.Is("bright.auto") && k > .05 {
		v = min(v/k, 1)
	}
	_ = s.Set.Set(key, v*100)
}

// VolumeStep is a key on the device.
func (s *Shell) VolumeStep(up bool) {
	_ = s.Set.Set("sound.level", s.Set.Nudge(s.Set.Num("sound.level"), 5, up))
	s.hud.bar("volume", s.Set.Num("sound.level")/100, s.clock())
	s.touched = s.clock()
	s.stepped()
}
