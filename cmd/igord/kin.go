package main

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/bruhautomation/igor/internal/kin"
	"github.com/bruhautomation/igor/internal/lights"
	"github.com/bruhautomation/igor/internal/settings"
	"github.com/bruhautomation/igor/internal/ui"
	"github.com/bruhautomation/igor/internal/voice"
)

// family joins this device to the others of the house.
func (g *igor) family(state, at string) {
	k, err := kin.Open(state, g.id.Node, at)
	g.kin = k
	if err != nil {
		slog.Error("The other devices cannot be heard", "err", err)
	}
	k.Tell = g.others
	g.others()
	if g.ears == nil {
		return
	}
	k.Call.Deaf = func() bool { return g.set.Is("voice.mute") }
	k.Call.Tell = g.called
	k.Call.Ask = func(all bool) kin.Answer {
		if g.ringing.Load() || g.ears.State().Phase.Busy() || g.set.Is("night.calls") && g.set.Night(time.Now()) {
			return kin.Never
		}
		if all {
			if g.set.Is("intercom.all") {
				return kin.AtOnce
			}
			return kin.Never
		}
		return map[string]kin.Answer{"ask": kin.Ask, "auto": kin.AtOnce, "off": kin.Never}[g.set.Str("intercom.answer")]
	}
	k.Call.Voice = func(next func([]float32) bool, over func()) { g.mix.Talker(next, func(bool) { over() }) }
	g.ears.Tap = k.Call.Say
	g.ears.Mine = func(said string) bool {
		if !g.set.Is("intercom.words") {
			return false
		}
		who, is := k.Asked(said)
		if !is {
			return false
		}
		if who == "" {
			who = g.set.Str("intercom.to")
		}
		slog.Info("Asked for the intercom")
		time.AfterFunc(400*time.Millisecond, func() { g.call("call", who) }) // once Home Assistant is told to stop
		return true
	}
	g.ears.Taken = func() bool { return k.Call.State().Phase != kin.Off }
	g.ears.Ends = func() (is, talks bool) {
		p := k.Call.State().Phase
		return p != kin.Off && g.set.Is("intercom.stop"), p.On()
	}
	g.ears.Hang = func() { go g.call("end", "") }
	g.ears.Rival = func(score float64) <-chan bool {
		if !g.set.Is("voice.one") {
			return nil
		}
		return k.Claim(score)
	}
}

// others offers the devices there are as whom to call.
func (g *igor) others() {
	all := g.kin.Peers()
	o := []settings.Option{{Value: "everyone", Name: "Everyone"}}
	var calls []kin.Peer
	for _, p := range all {
		if p.Speaker {
			o = append(o, settings.Option{Value: p.ID, Name: p.Name})
			calls = append(calls, p)
		}
	}
	g.set.Offer("intercom.to", o)
	g.post(func(s *ui.Shell) { s.Others = calls })
}

// called is told how the intercom goes.
func (g *igor) called(c kin.CallState) {
	g.hurry()
	g.mix.Hush(c.Phase == kin.Telling) // whatever plays here would be heard everywhere; a voice hushes it by itself
	switch c.Phase {
	case kin.Ringing:
		g.mix.Alarm(g.sound("sound.call"))
	case kin.Hearing, kin.Talking, kin.Telling: // for the one who speaks to all it says: now
		g.mix.Alarm(nil)
		if !c.Deaf {
			g.chime("sound.open")
		}
	case kin.Off:
		g.mix.Alarm(nil)
		g.chime("sound.close")
	}
	g.shine(func(l *lights.State) {
		l.Ringing = c.Phase == kin.Ringing || g.ringing.Load()
		l.Phase = map[kin.Phase]voice.Phase{kin.Calling: voice.Thinking, kin.Talking: voice.Listening, kin.Telling: voice.Listening, kin.Hearing: voice.Replying}[c.Phase]
	})
	if g.say["intercom"] != nil {
		s := c.Phase.String()
		if c.With.Name != "" && c.Phase != kin.Off {
			s += ": " + c.With.Name
		}
		g.say["intercom"].Set(s)
	}
	g.post(func(s *ui.Shell) { s.Called(c) })
}

// call does what a button, the screen or Home Assistant wants of the intercom.
func (g *igor) call(what, who string) {
	if g.ears == nil {
		return
	}
	c := g.kin.Call
	switch what {
	case "accept":
		c.Accept()
	case "end":
		c.End()
	case "everyone":
		if g.set.Is("voice.mute") {
			g.sorry("The microphone is off")
			return
		}
		if len(g.kin.Peers()) == 0 {
			g.sorry("There is no other device yet")
			return
		}
		g.ears.Cancel()
		c.Everyone()
	case "call":
		if who == "everyone" {
			g.call("everyone", "")
			return
		}
		p, ok := g.kin.Peer(who)
		if !ok {
			g.sorry("That device is not there")
			return
		}
		g.ears.Cancel()
		c.Start(p)
	}
}

func (g *igor) sorry(why string) {
	slog.Info("The intercom did not begin", "why", why)
	g.chime("sound.sorry")
	g.post(func(s *ui.Shell) { s.Say("call", why) })
}

// inCall does with a call what the button for talking is pressed for; false when there is none.
func (g *igor) inCall() bool {
	if g.ears == nil {
		return false
	}
	switch g.kin.Call.State().Phase {
	case kin.Off:
		return false
	case kin.Ringing:
		go g.call("accept", "")
	default:
		go g.call("end", "")
	}
	return true
}

// houseTold is the panel saying who the other devices are.
func (g *igor) houseTold(w http.ResponseWriter, r *http.Request) {
	var h struct {
		kin.House
		Latest string    `json:"latest"` // the newest version there is
		News   string    `json:"news"`   // and what it brings
		OS     string    `json:"os"`     // the newest Igor OS there is
		Brings bool      `json:"brings"` // and whether it has that for this device
		Rise   time.Time `json:"rise"`
		Set    time.Time `json:"set"`
		Zone   string    `json:"zone"`
		Pages  struct {
			Port int    `json:"port"`
			Key  string `json:"key"`
		} `json:"pages"` // the panel it is to show
		Line *struct {
			Port int    `json:"port"`
			Key  string `json:"key"`
		} `json:"line"` // where the app passes on what is asked of Home Assistant; nil from an app that does not
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 100000)).Decode(&h); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := g.kin.Told(h.House); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	g.renew.told(h.Latest, h.News)
	g.renew.mu.Lock()
	g.renew.newOS, g.renew.brings = h.OS, h.Brings
	g.renew.mu.Unlock()
	g.zoned(h.Zone)
	if !h.Rise.IsZero() && !h.Set.IsZero() {
		minute := func(t time.Time) float64 { t = t.In(time.Local); return float64(t.Hour()*60 + t.Minute()) }
		g.set.Sun(minute(h.Rise), minute(h.Set))
	}
	if err := g.paneled(r, h.Pages.Port, h.Pages.Key); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
	if h.Line != nil {
		at, err := doorOf(r, h.Line.Port, h.Line.Key)
		if err == nil {
			err = g.line.Given("http://"+at+"/line", h.Line.Key)
		}
		if err != nil {
			slog.Warn("The app's line to Home Assistant could not be kept", "err", err)
		}
	}
}
