package ui

import (
	"fmt"
	"strings"

	"github.com/bruhautomation/igor/internal/paint"
	"github.com/bruhautomation/igor/internal/setup"
)

// The Wi-Fi in the settings: the network the device is in, another one, and starting over.

// net asks for something, and shows it as begun.
func (s *Shell) net(phase string, c setup.Choice) {
	if s.Wifi != nil {
		was := *s.Wifi
		was.Phase, was.To, was.Trouble = phase, c.Name, ""
		s.Wifi = &was
	}
	s.Do.Net(map[string]string{setup.Looking: "look", setup.Joining: "join", setup.Again: "again"}[phase], c)
}

// wifiRows are those of it. They answer how high they are.
func (s *Shell) wifiRows(x, y, w float32, row func(part, float32)) float32 {
	k, u, from := s.look, s.u, y
	if s.Do.Net == nil {
		return s.note("behind", "To change the Wi-Fi here, this device needs a newer Igor OS. That is separate from Igor, so updating Igor alone does not bring it.", x, y, w, row)
	}
	is := s.Wifi
	if is == nil {
		is = &setup.Wifi{}
	}
	title, more := is.Name, "Connected"
	switch {
	case s.Wifi == nil:
		title, more = "Wi-Fi", "One moment…"
	case is.Phase == setup.Joining:
		title, more = "Joining “"+is.To+"”", "This takes up to a minute. If it does not work, I go back."
	case is.Phase == setup.Again:
		title, more = "Starting the Wi-Fi again", "This takes up to a minute."
	case is.Name == "" || is.Address == "":
		title, more = "Not connected", "I keep looking for the networks I know."
	default:
		more = [...]string{"Weak", "Fair", "Good", "Strong"}[strength(is.Signal)-1] + " signal"
		if is.MHz > 4000 {
			more += " · 5 GHz"
		} else if is.MHz > 0 {
			more += " · 2.4 GHz"
		}
		more += " · " + is.Address
	}
	y0, h := y, 112*u
	row(part{id: "wifi", r: s.box(x, y0, w, h), key: fmt.Sprint(y0, title, more, strength(is.Signal)), draw: func(c *paint.Canvas) {
		c.Round(x, y0, w, h, 26*u, k.card)
		s.signal(c, is.Signal, x+38*u, y0+h/2+22*u, 1.6, k.accent)
		c.Text(bold, 32*u, paint.Fit(bold, 32*u, title, w-160*u), x+124*u, y0+40*u, 0, k.text)
		c.Text(plain, 22*u, paint.Fit(plain, 22*u, more, w-160*u), x+124*u, y0+78*u, 0, k.dim)
	}}, 0)
	y += h + 14*u
	if is.Trouble != "" {
		p, next := s.words("trouble", plain, 24*u, is.Trouble, x+28*u, y+20*u, w-56*u, 0, 3, k.hot)
		p.key += fmt.Sprint(y)
		row(p, 0)
		y = next + 4*u
	}

	// A row that does something. While the radio is busy it only says so.
	does := func(id, icon, say, more string, tap func()) {
		y0, h := y, 92*u
		row(part{id: id, r: s.box(x, y0, w, h), key: fmt.Sprint(y0, say, more, s.lit(id)), tap: func() {
			if s.Wifi == nil || s.Wifi.Phase != setup.Off {
				s.Say("info", "One moment, the Wi-Fi is busy")
				return
			}
			tap()
		}, draw: func(c *paint.Canvas) {
			c.Round(x, y0, w, h, 24*u, s.press_(k.card, id))
			c.Icon(icon, x+46*u, y0+h/2, 34*u, k.accent)
			c.Text(plain, 27*u, paint.Fit(plain, 27*u, say, w-112*u), x+84*u, y0+33*u, 0, k.text)
			c.Text(plain, 21*u, paint.Fit(plain, 21*u, more, w-112*u), x+84*u, y0+65*u, 0, k.dim)
		}}, 0)
		y += h + 12*u
	}
	look := func() { s.net(setup.Looking, setup.Choice{}) }
	if !s.roams {
		does("networks", "wifi", "Choose another network", "The one it is in now stays known.", func() { s.roams = true; look() })
	} else {
		if is.Phase == setup.Looking {
			does("looking", "restart", "Looking for networks", "This takes a moment.", func() {})
		} else {
			does("look", "restart", "Look again", fmt.Sprintf("%d in reach", len(is.Near)), look)
		}
		for i, n := range is.Near {
			y0, tall, id, say := y, 76*u, fmt.Sprint("near", i), ""
			if n.Name == is.Name {
				say = "In use"
			}
			row(part{id: id, r: s.box(x, y0, w, tall), key: fmt.Sprint(n.Name, n.Lock, say, strength(n.Signal), y0, s.lit(id)), tap: func() {
				if s.Wifi != nil && s.Wifi.Phase == setup.Off {
					s.want(&wanted{name: n.Name, named: true, here: true}, n.Lock)
				}
			}, draw: func(c *paint.Canvas) { s.drawNetwork(c, n, id, say, x, y0, w, tall) }}, 0)
			y += tall + 9*u
		}
		does("other", "plus", "A hidden network", "Write its name yourself.", func() { s.want(&wanted{here: true}, true) })
	}
	y += s.twice(x, y, w, "rejoin", "restart", "Restart the Wi-Fi", "Leaves the network for a moment and joins it again.", "Touch again to restart the Wi-Fi", "Home Assistant loses this device for a moment.", &s.surely, func() {
		s.net(setup.Again, setup.Choice{})
	}, row) + 12*u
	return y - from
}

// heading is the name of a part of a page. It answers how high it is.
func (s *Shell) heading(id, name string, x, y, w float32, row func(part, float32)) float32 {
	u, h := s.u, 52*s.u
	row(part{id: "part" + id, r: s.box(x, y, w, h), key: fmt.Sprint(name, y), draw: func(c *paint.Canvas) {
		c.Text(bold, 25*u, strings.TrimSpace(name), x+6*u, y+26*u, 0, s.look.accent)
	}}, 0)
	return h
}
