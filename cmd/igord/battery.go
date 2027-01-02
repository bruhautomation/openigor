package main

import (
	"errors"
	"fmt"
	"log/slog"
	"math"
	"time"

	"github.com/bruhautomation/igor/internal/hw"
)

// care decides when a battery that is plugged in all the time is charged. A battery ages fastest while it is
// full and warm, so it rests between two levels, and waits while it is warm. What is unsafe is not decided
// here: the device's own guard and its charger do that, whatever this says.
type care struct {
	rests, warm bool
	full        time.Time // since when it has been full, while it is filled up once
	was         string
}

// wish is how somebody wants the battery kept.
type wish struct {
	full, once         bool
	limit, again, warm float64
}

// decide says whether charging is to pause, and why; done is that it has been filled up as asked.
func (c *care) decide(b hw.Battery, w wish, now time.Time) (pause, done bool, line string) {
	if b.Celsius >= w.warm {
		c.warm = true
	} else if b.Celsius <= w.warm-2 {
		c.warm = false
	}
	if !b.Plugged {
		c.rests, c.full = false, time.Time{}
		return false, false, "On battery"
	}
	p := float64(b.Percent)
	switch {
	case w.full, b.Percent < 0:
		c.rests = false
	case w.once:
		c.rests = false
		if p < 98 {
			c.full = time.Time{}
		} else if c.full.IsZero() {
			c.full = now
		}
		// The last part takes a while after the volts are there.
		done = !c.full.IsZero() && now.Sub(c.full) > 45*time.Minute
	case p >= w.limit:
		c.rests = true
	case p <= min(w.again, w.limit-5):
		c.rests = false
	}
	if !w.once {
		c.full = time.Time{}
	}
	switch {
	case b.Care == "hot", b.Care == "cold":
		line = "Too " + b.Care + " to charge"
	case b.Care == "fault":
		line = "Not charging: check the battery"
	case c.warm:
		line = "Cooling down"
	case c.rests:
		line = fmt.Sprintf("Resting, charges again below %.0f%%", min(w.again, w.limit-5))
	case b.Charging:
		line = "Charging"
	default:
		line = "Plugged in"
	}
	return c.warm || c.rests, done, line
}

// keep looks after the battery, now and then.
func (g *igor) keep(c *care, b hw.Battery) {
	k, ok := g.dev.Power.(hw.Keeper)
	if !ok {
		return
	}
	w := wish{full: g.set.Str("battery.care") == "full", once: g.set.Is("battery.once"), limit: g.set.Num("battery.limit"), again: g.set.Num("battery.again"), warm: g.set.Num("battery.warm")}
	if math.IsNaN(b.Celsius) || w.warm == 0 {
		return
	}
	if !k.Rests() { // its charger holds the battery at a gentle level by itself, and the cable runs the device
		w.full, w.once = true, false
	}
	pause, done, line := c.decide(b, w, time.Now())
	if !k.Rests() && line == "Charging" && b.Percent >= 97 {
		line = "Held at its limit, runs from the cable"
	}
	if done {
		_ = g.set.Set("battery.once", false)
	}
	if err := k.Hold(pause); errors.Is(err, errors.ErrUnsupported) {
		line = "Needs a newer Igor OS"
	} else if err != nil {
		slog.Warn("The battery's charging could not be set", "err", err)
	}
	if line != c.was {
		c.was = line
		slog.Info("Battery", "is", line, "percent", b.Percent)
		g.say["battery_status"].Set(line)
	}
}
