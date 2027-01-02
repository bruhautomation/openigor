package ui

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bruhautomation/igor/internal/hw"
	"github.com/bruhautomation/igor/internal/paint"
	"github.com/bruhautomation/igor/internal/settings"
)

// The settings are drawn from the one list in package settings: a new entry there is a new row here.

// open brings the settings up at a page; "" is wherever makes sense.
func (s *Shell) open(group string) {
	s.touched = s.clock()
	if group == "" && s.wide() && s.group == "" {
		group = settings.Pages[0].ID
	}
	if s.roams = false; group != "" || !s.wide() {
		if s.group, s.seek = s.pageOf(group), group; s.group == group {
			s.seek = ""
		}
	}
	s.roll, s.fling = 0, 0
	s.setting.to, s.panel.to = 1, 0
	s.unfold, s.typing, s.tipOf = "", nil, ""
}

// OpenSettings is open for others.
func (s *Shell) OpenSettings(group string) { s.Wake(); s.open(group) }

func (s *Shell) back() {
	if s.typing != nil {
		s.unwrite()
		return
	}
	if !s.wide() && s.group != "" {
		s.group, s.roll, s.fling = "", 0, 0
		return
	}
	s.setting.to = 0
}

// pageOf is the page with this part, or the page itself.
func (s *Shell) pageOf(id string) string {
	for _, p := range settings.Pages {
		if p.ID == id || slices.ContainsFunc(p.Parts, func(t settings.Section) bool { return t.ID == id }) {
			return p.ID
		}
	}
	return id
}

func (s *Shell) hasPage(p settings.Page) bool {
	switch p.ID {
	case "about", "battery":
		return true
	case "sensors":
		return s.Do.Measure != nil
	}
	return slices.ContainsFunc(p.Parts, func(t settings.Section) bool { return s.hasPart(t.ID) })
}

func (s *Shell) hasPart(id string) bool {
	return id == "wifi" && (s.Do.Net != nil || s.Behind) || slices.ContainsFunc(s.Set.Defs(), func(d settings.Def) bool { return d.Section() == id && s.offers(d) })
}

// offers is whether a setting has a row now.
func (s *Shell) offers(d settings.Def) bool {
	return s.Set.Shown(d) && !(d.Kind == settings.Choice && len(d.Options) < 2)
}

func clockOf(m float64, day bool) string {
	h, n := int(m)/60, int(m)%60
	if day {
		return fmt.Sprintf("%d:%02d", h, n)
	}
	half := "AM"
	if h >= 12 {
		half = "PM"
	}
	return fmt.Sprintf("%d:%02d %s", (h+11)%12+1, n, half)
}

func (s *Shell) drawSettings() []image.Rectangle {
	if s.typing != nil {
		return s.drawWriting()
	}
	k, u, w, h := s.look, s.u, float32(s.w), float32(s.h)
	var parts []part
	headH := 96 * u
	listX, listW := float32(0), w
	if s.wide() {
		listX = 372 * u
		listW = w - listX
	}
	if s.wide() && s.group == "" {
		s.group = settings.Pages[0].ID
	}

	// the pages
	group := func(i int, g settings.Page, x, y, gw, gh float32, lines bool) part {
		return part{id: "g" + g.ID, r: s.box(x, y, gw, gh), key: fmt.Sprint(s.group == g.ID, s.lit("g"+g.ID), y), roll: lines, tap: func() {
			s.group, s.roll, s.fling, s.roams = g.ID, 0, 0, false
		}, draw: func(c *paint.Canvas) {
			here := s.group == g.ID
			if here {
				c.Round(x, y, gw, gh, 24*u, k.accent.At(.20))
			} else if lines {
				c.Round(x, y, gw, gh, 26*u, s.press_(k.card, "g"+g.ID))
			} else if s.pressed == "g"+g.ID {
				c.Round(x, y, gw, gh, 24*u, k.card)
			}
			col := k.dim
			if here || lines {
				col = k.accent
			}
			c.Icon(g.Icon, x+42*u, y+gh/2, 38*u, col)
			if lines {
				c.Text(bold, 30*u, g.Name, x+86*u, y+gh*.34, 0, k.text)
				c.Text(plain, 23*u, paint.Fit(plain, 23*u, g.Line, gw-150*u), x+86*u, y+gh*.68, 0, k.dim)
				c.Icon("right", x+gw-38*u, y+gh/2, 30*u, k.dim)
				return
			}
			face, size := plain, 27*u
			if here {
				face = bold
			}
			if wide := paint.Width(bold, size, g.Name); wide > gw-94*u { // a long name gets smaller, not cut
				size *= (gw - 94*u) / wide
			}
			c.Text(face, size, g.Name, x+78*u, y+gh/2, 0, k.text)
		}}
	}
	groups := slices.DeleteFunc(slices.Clone(settings.Pages), func(p settings.Page) bool { return !s.hasPage(p) })
	if s.wide() {
		pitch := min(80*u, (h-headH-24*u)/float32(max(len(groups), 1)))
		for i, g := range groups {
			parts = append(parts, group(i, g, 20*u, headH+8*u+float32(i)*pitch, listX-40*u, pitch-6*u, false))
		}
	}

	// the rows of the page that is up, or in portrait the groups themselves
	y := headH + 8*u - float32(s.roll)
	top := y
	window := image.Rect(int(listX), int(headH), s.w, s.h)
	row := func(p part, tall float32) {
		if p.r = p.r.Intersect(window); !p.r.Empty() {
			draw := p.draw
			p.draw = func(c *paint.Canvas) { draw(c.In(window)) }
			p.roll = true
			parts = append(parts, p)
		}
		_ = tall
	}
	pad, sought := 28*u, 0.
	if s.group == "" {
		for i, g := range groups {
			row(group(i, g, pad, y, w-2*pad, 116*u, true), 0)
			y += 130 * u
		}
	} else {
		x, rw := listX+pad, listW-2*pad
		if s.group == "screensaver" {
			y0 := y
			row(part{id: "try", r: s.box(x, y0, rw, 88*u), key: fmt.Sprint(y0, s.lit("try")), tap: func() { s.Saver() }, draw: func(c *paint.Canvas) {
				c.Round(x, y0, rw, 88*u, 26*u, s.press_(k.accent.At(.92), "try"))
				c.Icon("play", x+rw/2-104*u, y0+44*u, 34*u, k.on)
				c.Text(bold, 29*u, "See it now", x+rw/2-70*u, y0+44*u, 0, k.on)
			}}, 0)
			y += 102 * u
		}
		if s.group == "battery" {
			y += s.powerRows(x, y, rw, row)
		}
		if s.group == "sensors" {
			y += s.senseRows(x, y, rw, row)
		}
		for _, p := range groups {
			if p.ID != s.group {
				continue
			}
			for _, t := range p.Parts {
				if t.ID != "about" && !s.hasPart(t.ID) {
					continue
				}
				if s.seek == t.ID && y > top {
					sought = float64(y - top)
				}
				if t.Name != "" {
					y += s.heading(t.ID, t.Name, x, y, rw, row)
				}
				if t.ID == "wifi" && (s.Do.Net != nil || s.Behind) {
					y += s.wifiRows(x, y, rw, row)
				}
				for _, d := range s.Set.Defs() {
					if d.Section() == t.ID && s.offers(d) {
						y += s.settingRow(d, x, y, rw, row) + 14*u
					}
				}
				if t.ID == "about" {
					y += s.aboutRows(x, y, rw, row)
				}
			}
			if p.ID == "about" {
				y += s.endRows(x, y, rw, row)
			}
		}
	}
	s.rollMost = float64(max(y-top+30*u-(h-headH), 0))
	if s.seek = ""; sought > 0 { // somebody came for one part of it
		s.roll = min(sought, s.rollMost)
	}
	if s.roll > s.rollMost && s.fling == 0 && len(s.fingers) == 0 {
		s.roll = s.rollMost
	}

	title, line := "Settings", "" // on a wide screen the page's own line stands over it; on a tall one it is in the list
	if !s.wide() && s.group != "" {
		for _, g := range groups {
			if g.ID == s.group {
				title = g.Name
			}
		}
	}
	if s.wide() {
		for _, g := range groups {
			if g.ID == s.group {
				line = g.Line
			}
		}
	}
	parts = append(parts, part{id: "title", r: s.box(0, 0, w, headH), key: title + line, draw: func(c *paint.Canvas) {
		c.Copy(s.sets.back.RGBA, 0, 0)
		x := 40 * u
		if !s.wide() && s.group != "" {
			x = 92 * u
		}
		c.Text(bold, 40*u, title, x, 50*u, 0, k.text)
		c.Text(plain, 24*u, paint.Fit(plain, 24*u, line, listW-pad-112*u), listX+pad, 50*u, 0, k.dim)
	}})
	button := func(id, icon string, x float32, tap func()) {
		parts = append(parts, part{id: id, r: s.box(x-34*u, 16*u, 68*u, 68*u), key: s.lit(id), tap: tap, draw: func(c *paint.Canvas) {
			c.Disc(x, 50*u, 32*u, s.press_(k.text.At(.09), id))
			c.Icon(icon, x, 50*u, 32*u, k.text)
		}})
	}
	button("close", "close", w-56*u, func() { s.setting.to = 0 })
	if !s.wide() && s.group != "" {
		button("back", "left", 48*u, s.back)
	}
	if s.rollMost > 0 {
		vis := (h - headH) / (float32(s.rollMost) + h - headH)
		tall := (h - headH - 20*u) * vis
		at := headH + 10*u + (h-headH-20*u-tall)*float32(min(max(s.roll/s.rollMost, 0), 1))
		parts = append(parts, part{id: "bar", r: s.box(w-12*u, at, 6*u, tall), key: fmt.Sprint(at), draw: func(c *paint.Canvas) { c.Round(w-12*u, at, 6*u, tall, 3*u, k.text.At(.22)) }})
	}
	parts = s.tip(parts, window)
	return s.sets.show(s.w, s.h, s.lookName+fmt.Sprint(s.wide()), func(c *paint.Canvas) {
		k.backdrop(c)
		if s.wide() {
			c.Fill(image.Rect(int(listX)-1, int(headH), int(listX), s.h), k.line)
		}
	}, parts)
}

// info is the small i behind a name that ends at x, with what the setting does: a touch shows it.
func (s *Shell) info(d settings.Def, x, y float32, slide func(hw.Phase, float32, float32), row func(part, float32)) {
	k, u, id := s.look, s.u, "i:"+d.Key
	if d.Tip() == "" {
		return
	}
	row(part{id: id, r: s.box(x-8*u, y-36*u, 76*u, 72*u), key: fmt.Sprint(x, y, s.tipOf == d.Key, s.lit(id)), slide: slide, tap: func() {
		s.fling = 0
		if s.tipOf == d.Key {
			s.tipOf = ""
			return
		}
		s.tipOf = d.Key
	}, draw: func(c *paint.Canvas) {
		col := k.dim
		if s.tipOf == d.Key || s.pressed == id {
			col = k.accent
		}
		c.Icon("info", x+24*u, y, 27*u, col)
	}}, 0)
}

// tipW is how much of a row's width the small i takes.
const tipW = 48

// tip lays what is behind the i that was touched over the rest, under it or else above it.
func (s *Shell) tip(parts []part, window image.Rectangle) []part {
	i := slices.IndexFunc(parts, func(p part) bool { return p.id == "i:"+s.tipOf })
	if s.tipOf == "" || i < 0 {
		s.tipOf = ""
		return parts
	}
	text := ""
	for _, d := range s.Set.Defs() {
		if d.Key == s.tipOf {
			text = d.Tip()
		}
	}
	k, u, at, edge := s.look, s.u, parts[i].r, 12*s.u
	size, gap, pad := 25*u, 35*u, 26*u
	left, right := float32(window.Min.X)+edge, float32(window.Max.X)-edge
	lines := paint.Wrap(plain, size, text, min(600*u, right-left-2*pad), 12)
	w := float32(0)
	for _, l := range lines {
		w = max(w, paint.Width(plain, size, l))
	}
	w += 2*pad + 2
	h := gap*float32(len(lines)) + 36*u
	x := max(min(float32(at.Min.X)+32*u-w/2, right-w), left)
	y := float32(at.Max.Y) - 4*u
	if y+h > float32(window.Max.Y)-edge {
		y = max(float32(at.Min.Y)+4*u-h, float32(window.Min.Y)+edge)
	}
	// a touch on it only puts it away, and presses nothing under it
	return append(parts, part{id: "tip", r: s.box(x, y, w, h), key: fmt.Sprint(text, x, y), roll: true, tap: func() {}, draw: func(c *paint.Canvas) {
		c.Round(x, y, w, h, 22*u, k.text)
		c.Block(plain, size, lines, x+pad, y+h/2, 0, gap, k.low)
	}})
}

// settingRow draws one setting and answers how high it is.
func (s *Shell) settingRow(d settings.Def, x, y, w float32, row func(part, float32)) float32 {
	k, u := s.look, s.u
	id := d.Key
	set := func(v any) {
		if _ = s.Set.Set(id, v); d.Sound != "" && s.Do.Try != nil {
			s.Do.Try(id)
		}
	}
	card := func(c *paint.Canvas, h float32) {
		c.Round(x, y, w, h, 26*u, s.press_(k.card, id))
	}
	// the name, with what belongs to it, and the i behind it: room is what the two may take
	mid := y + 44*u
	if d.Help != "" {
		mid = y + 32*u
	} else if d.Kind == settings.Text || d.Kind == settings.Time {
		mid = y + 48*u
	}
	short := func(room float32) string { return paint.Fit(plain, 28*u, d.Name, room-tipW*u) }
	name := func(c *paint.Canvas, room float32) {
		c.Text(plain, 28*u, short(room), x+28*u, mid, 0, k.text)
		if d.Help != "" {
			c.Text(plain, 21*u, paint.Fit(plain, 21*u, d.Help, room), x+28*u, y+64*u, 0, k.dim)
		}
	}
	about := func(room float32, slide func(hw.Phase, float32, float32)) {
		s.info(d, x+28*u+paint.Width(plain, 28*u, short(room)), mid, slide, row)
	}
	key := func(more ...any) string { return fmt.Sprint(append(more, y, s.lit(id))...) }
	switch d.Kind {
	case settings.Note:
		title, lines := paint.Wrap(plain, 28*u, d.Name, w-(56+tipW)*u, 3), paint.Wrap(plain, 22*u, d.Help, w-56*u, 9)
		first, line := 38*u, 31*u
		at := y + 34*u + float32(len(title))*first
		h := at + float32(len(lines))*line + 14*u - y
		row(part{id: id, r: s.box(x, y, w, h), key: fmt.Sprint(y), draw: func(c *paint.Canvas) {
			c.Round(x, y, w, h, 26*u, k.card)
			for i, t := range title {
				c.Text(plain, 28*u, t, x+28*u, y+36*u+float32(i)*first, 0, k.text)
			}
			for i, t := range lines {
				c.Text(plain, 22*u, t, x+28*u, at+float32(i)*line, 0, k.dim)
			}
		}}, 0)
		if n := len(title); n > 0 {
			s.info(d, x+28*u+paint.Width(plain, 28*u, title[n-1]), y+36*u+float32(n-1)*first, nil, row)
		}
		return h
	case settings.Switch:
		on := s.Set.Is(id)
		h := 88 * u
		row(part{id: id, r: s.box(x, y, w, h), key: key(on), tap: func() { set(!on) }, draw: func(c *paint.Canvas) {
			card(c, h)
			name(c, w-170*u)
			tx, ty := x+w-116*u, y+h/2-24*u
			if on {
				c.Round(tx, ty, 88*u, 48*u, 24*u, k.accent)
				c.Disc(tx+64*u, ty+24*u, 19*u, k.on)
			} else {
				c.Round(tx, ty, 88*u, 48*u, 24*u, k.text.At(.16))
				c.Disc(tx+24*u, ty+24*u, 19*u, k.text.At(.75))
			}
		}}, 0)
		about(w-170*u, nil)
		return h
	case settings.Range:
		v := s.Set.Num(id)
		h := 138 * u
		sx, sw := x+34*u, w-68*u
		say := d.Say(v)
		slide := func(p hw.Phase, px, _ float32) {
			was := s.Set.Num(id)
			to := d.At(float64((px - sx) / sw))
			if id == "sound.level" || id == "bright.level" {
				to = max(s.snap(was/100, to/100)*100, d.Min)
			}
			_ = s.Set.Set(id, to)
			s.notches(d.Along(was), d.Along(s.Set.Num(id)))
		}
		row(part{id: id, r: s.box(x, y, w, h), key: key(v), slide: slide, draw: func(c *paint.Canvas) {
			card(c, h)
			name(c, w-230*u)
			c.Text(bold, 28*u, say, x+w-28*u, y+44*u, 1, k.accent)
			t := float32(d.Along(v))
			ly := y + h - 38*u
			c.Round(sx, ly-6*u, sw, 12*u, 6*u, k.text.At(.14))
			c.Round(sx, ly-6*u, max(sw*t, 12*u), 12*u, 6*u, k.accent)
			c.Disc(sx+sw*t, ly+2*u, 23*u, ink(0).At(.22))
			c.Disc(sx+sw*t, ly, 21*u, ink(0xffffff))
			c.Disc(sx+sw*t, ly, 8*u, k.accent)
		}}, 0)
		about(w-230*u, slide)
		return h
	case settings.Time:
		v := s.Set.Num(id)
		h := 96 * u
		row(part{id: id, r: s.box(x, y, w, h), key: key(v), draw: func(c *paint.Canvas) {
			card(c, h)
			name(c, w-360*u)
			c.Text(bold, 28*u, clockOf(v, s.Set.Is("clock.24")), x+w-162*u, y+h/2, .5, k.accent)
		}}, 0)
		about(w-360*u, nil)
		for i, icon := range []string{"minus", "plus"} {
			bx, by := x+w-270*u+float32(i)*216*u, y+h/2
			bid := id + icon
			row(part{id: bid, r: s.box(bx-34*u, by-34*u, 68*u, 68*u), key: fmt.Sprint(y, s.lit(bid)), tap: func() { set(v + float64(30*(2*i-1))) }, draw: func(c *paint.Canvas) {
				c.Disc(bx, by, 32*u, s.press_(k.text.At(.10), bid))
				c.Icon(icon, bx, by, 30*u, k.text)
			}}, 0)
		}
		return h
	case settings.Choice, settings.Many, settings.Color:
		is := s.Set.Str(id)
		if d.Kind == settings.Color && strings.HasPrefix(is, "#") { // one made on the web page
			d.Options = append(slices.Clone(d.Options), settings.Option{Value: is, Name: "Your own", Color: is})
		}
		picked := func(v string) bool {
			if d.Kind == settings.Many {
				return slices.Contains(strings.Split(is, ","), v)
			}
			return v == is
		}
		if len(d.Options) == 0 { // it is not known yet what there is
			h, told := 96*u, "None there yet"
			if !s.Signed {
				told = "Sign in on the web page"
			}
			row(part{id: id, r: s.box(x, y, w, h), key: key(told), draw: func(c *paint.Canvas) {
				card(c, h)
				name(c, w*.5)
				c.Text(plain, 26*u, paint.Fit(plain, 26*u, told, w*.45), x+w-28*u, y+h/2, 1, k.dim)
			}}, 0)
			about(w*.5, nil)
			return h
		}
		// Many choices are folded away behind the one that is made.
		fold := len(d.Options) > 8 && d.Kind != settings.Color
		if fold && s.unfold != id {
			h := 88 * u
			now := is
			for _, o := range d.Options {
				if o.Value == is {
					now = o.Name
				}
			}
			if d.Kind == settings.Many {
				var l []string
				for _, o := range d.Options {
					if picked(o.Value) {
						l = append(l, o.Name)
					}
				}
				if now = strings.Join(l, ", "); now == "" {
					now = "None"
				}
			}
			room := max(w*.6, w-110*u-paint.Width(plain, 27*u, now)) // what a short choice leaves is the name's
			row(part{id: id, r: s.box(x, y, w, h), key: key(now), tap: func() { s.unfold = id }, draw: func(c *paint.Canvas) {
				card(c, h)
				used := paint.Width(plain, 28*u, short(room)) + tipW*u
				name(c, room)
				c.Text(plain, 27*u, paint.Fit(plain, 27*u, now, w-used-110*u), x+w-66*u, y+h/2, 1, k.accent)
				c.Icon("down", x+w-40*u, y+h/2, 26*u, k.dim)
			}}, 0)
			about(room, nil)
			return h
		}
		// the choices are laid in lines, as many as it takes
		type chip struct {
			settings.Option
			x, y, w float32
		}
		var chips []chip
		cx, cy := x+24*u, y+76*u
		if d.Help != "" {
			cy += 14 * u
		}
		for _, o := range d.Options {
			cw := paint.Width(plain, 26*u, o.Name) + 52*u
			if o.Color != "" {
				cw += 26 * u
			}
			if cx+cw > x+w-20*u && cx > x+24*u {
				cx, cy = x+24*u, cy+72*u
			}
			chips = append(chips, chip{o, cx, cy, cw})
			cx += cw + 12*u
		}
		h := cy + 82*u - y
		whole := part{id: id, r: s.box(x, y, w, h), key: key(h), draw: func(c *paint.Canvas) { card(c, h); name(c, w-60*u) }}
		if fold {
			whole.tap = func() { s.unfold = "" }
		}
		row(whole, 0)
		about(w-60*u, nil)
		for _, p := range chips {
			on, cid := picked(p.Value), id+"="+p.Value
			row(part{id: cid, r: s.box(p.x, p.y, p.w, 60*u), key: fmt.Sprint(on, y, s.lit(cid)), tap: func() {
				if d.Kind == settings.Many {
					all := strings.Split(is, ",")
					if on {
						all = slices.DeleteFunc(all, func(v string) bool { return v == p.Value })
					} else {
						all = append(all, p.Value)
					}
					set(strings.Join(all, ","))
					return
				}
				set(p.Value)
			}, draw: func(c *paint.Canvas) {
				fill, fg := k.text.At(.10), k.text
				if on {
					fill, fg = k.accent, k.on
				}
				c.Round(p.x, p.y, p.w, 60*u, 30*u, s.press_(fill, cid))
				if p.Color != "" { // a color shows itself
					n, _ := strconv.ParseUint(p.Color[1:], 16, 24)
					c.Disc(p.x+30*u, p.y+30*u, 13*u, ink(0x0c0e0e))
					c.Disc(p.x+30*u, p.y+30*u, 9*u, ink(uint32(n)))
					c.Text(plain, 26*u, p.Name, p.x+52*u, p.y+30*u, 0, fg)
					return
				}
				c.Text(plain, 26*u, p.Name, p.x+p.w/2, p.y+30*u, .5, fg)
			}}, 0)
		}
		return h
	}
	// words
	v := s.Set.Str(id)
	if v == "" {
		v = "Not set"
	}
	h := 96 * u
	row(part{id: id, r: s.box(x, y, w, h), key: key(v), tap: func() { s.write(d) }, draw: func(c *paint.Canvas) {
		card(c, h)
		name(c, w*.5)
		c.Text(plain, 26*u, paint.Fit(plain, 26*u, v, w*.42), x+w-28*u, y+h/2, 1, k.dim)
	}}, 0)
	about(w*.5, nil)
	return h
}

// senseRows are what the device measures.
func (s *Shell) senseRows(x, y, w float32, row func(part, float32)) float32 {
	k, u := s.look, s.u
	from := y
	for _, o := range s.Senses {
		y0, h := y, 76*u
		if o.More != "" {
			h = 96 * u
		}
		row(part{id: "sense" + o.ID, r: s.box(x, y0, w, h), key: fmt.Sprint(o.Say, o.More, y0), draw: func(c *paint.Canvas) {
			c.Round(x, y0, w, h, 24*u, k.card)
			mid := y0 + h/2
			if o.More != "" {
				mid = y0 + 34*u
				c.Text(plain, 21*u, paint.Fit(plain, 21*u, o.More, w-56*u), x+28*u, y0+67*u, 0, k.dim)
			}
			c.Text(plain, 27*u, paint.Fit(plain, 27*u, o.Name, w*.55), x+28*u, mid, 0, k.text)
			c.Text(bold, 27*u, paint.Fit(bold, 27*u, o.Say, w*.4), x+w-28*u, mid, 1, k.accent)
		}}, 0)
		y += h + 10*u
	}
	return y - from
}

// twice is a row whose first touch only asks. It answers how high it is.
func (s *Shell) twice(x, y, w float32, id, icon, say, more, sureSay, sureMore string, until *time.Time, do func(), row func(part, float32)) float32 {
	k, u, sure := s.look, s.u, s.now.Before(*until)
	if sure {
		say, more = sureSay, sureMore
	}
	h, at := 104*u, x+28*u
	if icon != "" {
		at = x + 84*u
	}
	row(part{id: id, r: s.box(x, y, w, h), key: fmt.Sprint(y, say, more, s.lit(id)), tap: func() {
		if s.now.Before(*until) {
			*until = time.Time{}
			do()
			return
		}
		*until = s.now.Add(6 * time.Second)
	}, draw: func(c *paint.Canvas) {
		c.Round(x, y, w, h, 24*u, s.press_(k.card, id))
		if icon != "" {
			c.Icon(icon, x+46*u, y+h/2, 36*u, k.accent)
		}
		c.Text(plain, 27*u, paint.Fit(plain, 27*u, say, x+w-28*u-at), at, y+38*u, 0, k.text)
		c.Text(plain, 21*u, paint.Fit(plain, 21*u, more, x+w-28*u-at), at, y+74*u, 0, k.dim)
	}}, 0)
	return h
}

// powerRows are the battery's level, and starting the device again or switching it off.
func (s *Shell) powerRows(x, y, w float32, row func(part, float32)) float32 {
	k, u, from := s.look, s.u, y
	if b := s.Battery; b != nil {
		y0, h := y, 112*u
		say, more := fmt.Sprintf("%d%%", b.Percent), "On battery"
		if b.Percent < 0 {
			say = fmt.Sprintf("%.2f V", b.Volts)
		}
		switch {
		case b.Charging:
			more = "Charging"
		case b.Care == "held":
			more = "Plugged in, held at a gentle level"
		case b.Plugged:
			more = "Plugged in"
		}
		full := k.accent
		if s.empty() {
			full = k.hot
		}
		row(part{id: "level", r: s.box(x, y0, w, h), key: fmt.Sprint(y0, say, more, b.Charging, s.empty()), draw: func(c *paint.Canvas) {
			c.Round(x, y0, w, h, 26*u, k.card)
			s.drawBattery(c, b, x+76*u, y0+h/2, 92*u, k.text, full)
			c.Text(bold, 36*u, say, x+146*u, y0+40*u, 0, k.text)
			c.Text(plain, 22*u, paint.Fit(plain, 22*u, more, w-180*u), x+146*u, y0+80*u, 0, k.dim)
		}}, 0)
		y += h + 14*u
	}
	y += s.twice(x, y, w, "restart", "restart", "Restart", "Takes about a minute.", "Touch again to restart", "It is back in about a minute.", &s.anew, func() {
		s.Say("restart", "Restarting")
		s.Do.Again()
	}, row) + 14*u
	if s.Do.Off != nil {
		more, sure := "To start it again, hold its power button.", "It stays off until somebody holds its power button."
		if b := s.Battery; b != nil && b.Plugged {
			more = "Unplug it first, or it starts again by itself."
			sure = more
		}
		y += s.twice(x, y, w, "poweroff", "power", "Power off", more, "Touch again to power off", sure, &s.surest, func() {
			s.Say("power", "Powering off")
			s.Do.Off()
		}, row) + 14*u
	}
	return y - from
}

func (s *Shell) aboutRows(x, y, w float32, row func(part, float32)) float32 {
	k, u := s.look, s.u
	from := y
	line := func(a, b string) {
		y0, h := y, 76*u
		row(part{id: "about" + a, r: s.box(x, y0, w, h), key: fmt.Sprint(b, y0), draw: func(c *paint.Canvas) {
			c.Round(x, y0, w, h, 24*u, k.card)
			c.Text(plain, 26*u, a, x+28*u, y0+h/2, 0, k.dim)
			c.Text(plain, 26*u, paint.Fit(plain, 26*u, b, w*.62), x+w-28*u, y0+h/2, 1, k.text)
		}}, 0)
		y += h + 12*u
	}
	house := "Connected"
	if !s.House {
		house = "Not connected"
	}
	signed := "Connected"
	if !s.Signed {
		signed = "Sign in on the web page"
	}
	line("Home Assistant", house)
	line("Photos and weather", signed)
	line("Web page", s.Address)
	if s.Code != "" {
		line("Access code", s.Code[:3]+" "+s.Code[3:])
	}
	for _, f := range s.Facts {
		line(f[0], f[1])
	}
	line("Igor", s.Version)
	return y - from
}

// endRows are the last ones of that page: what nobody should come upon by accident.
func (s *Shell) endRows(x, y, w float32, row func(part, float32)) float32 {
	u, from := s.u, y
	twice := func(id, say, more, sureSay, sureMore string, until *time.Time, do func()) {
		y += s.twice(x, y, w, id, "", say, more, sureSay, sureMore, until, do, row) + 12*u
	}
	if s.Paired && s.Do.Forget != nil {
		twice("forget", "Forget Home Assistant", "To add this device again. Its settings stay.", "Touch again to forget it", "Home Assistant loses this device until somebody adds it.", &s.sure, s.Do.Forget)
	}
	if s.Do.Erase != nil {
		twice("erase", "Factory reset", "Erases the Wi-Fi, Home Assistant and all settings.", "Touch again to erase everything", "It starts again as if it were new.", &s.surer, s.Do.Erase)
	}
	return y - from + float32(math.Ceil(float64(4*u)))
}
