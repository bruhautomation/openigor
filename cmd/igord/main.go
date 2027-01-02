// Command igord is Igor: everything a device does once its system has started. It reads the
// device's folder to learn what hardware there is, and adapts to that.
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	esphome "github.com/ygelfand/go-esphome-device"
	"github.com/ygelfand/go-esphome-device/api"

	"github.com/bruhautomation/igor/internal/audio"
	"github.com/bruhautomation/igor/internal/cast"
	"github.com/bruhautomation/igor/internal/face"
	"github.com/bruhautomation/igor/internal/ha"
	"github.com/bruhautomation/igor/internal/hw"
	"github.com/bruhautomation/igor/internal/hw/helper"
	"github.com/bruhautomation/igor/internal/kin"
	"github.com/bruhautomation/igor/internal/lights"
	"github.com/bruhautomation/igor/internal/photos"
	"github.com/bruhautomation/igor/internal/profile"
	"github.com/bruhautomation/igor/internal/sendspin"
	"github.com/bruhautomation/igor/internal/settings"
	"github.com/bruhautomation/igor/internal/setup"
	"github.com/bruhautomation/igor/internal/surface"
	"github.com/bruhautomation/igor/internal/ui"
	"github.com/bruhautomation/igor/internal/update"
	"github.com/bruhautomation/igor/internal/voice"
	"github.com/bruhautomation/igor/internal/web"
)

// Version is set when it is built.
var Version = "0.1.0-dev"

// igor is the parts and how they are joined.
type igor struct {
	joins joins
	ctx   context.Context
	stop  context.CancelFunc
	dev   *hw.Device
	set   *settings.Store
	id    *ha.Identity
	house *ha.Device
	line  *ha.Client
	plans atomic.Pointer[context.CancelFunc] // ends asking for the calendars
	mix   *audio.Mixer
	woke  sync.Once
	shelf *audio.Library
	faces *face.Shelf
	radio radio
	ears  *voice.Engine
	shell *ui.Shell // nil without a screen
	album *photos.Album
	cast  atomic.Pointer[cast.Link]
	pages pages
	kin   *kin.Kin
	far   *sendspin.Player // Music Assistant's side; nil without a speaker
	web   *web.Server
	mu    sync.Mutex

	timers   []ui.Timer
	dry      atomic.Int64 // until when what a finger does stays on the glass
	ringing  atomic.Bool
	signs    atomic.Bool  // the screen says that the camera is on
	held     atomic.Int32 // the turn the device was last held in, and one more; 0 is not known
	hushed   atomic.Bool  // the speaker is muted
	farAgain chan struct{}
	rootless bool         // nobody is there who does what only root may do
	reboot   func() error // has root start the device again; nil on a system that cannot be asked
	away     atomic.Bool  // Home Assistant is not there
	rang     time.Time
	music    struct {
		stop   context.CancelFunc
		n      int
		paused bool
		on     bool
	}
	player *esphome.MediaPlayer
	volume *esphome.Number
	say    map[string]*esphome.TextSensor
	num    map[string]*esphome.Sensor
	screen *esphome.Switch
	near   *esphome.BinarySensor
	jack   *esphome.BinarySensor
	close  atomic.Bool // something is in front of the screen
	night  *esphome.Switch
	events map[string]*esphome.Event
	lights *lights.Lights
	renew  renewal
	began  time.Time
	home   chan struct{} // say where the device is, now
	homed  atomic.Value  // what came of it, in words
	homeAt string        // the file with where Home Assistant came from
	port   string        // of the web page, ":8080", or "" for the usual one
	demo   bool          // show the panel without a Home Assistant, for a first look
	low    bool          // the battery is, and that was said
	gone   struct {
		wait *time.Timer
		said bool
	}
}

func main() {
	device := flag.String("device", "", "the device's folder")
	state := flag.String("state", "", "where settings are kept")
	flag.StringVar(&decoder, "ffmpeg", "", "where ffmpeg is, for live video; beside this program when empty")
	models := flag.String("models", "", "where the wake words are")
	port := flag.String("web", ":80", "the web page's address")
	near := flag.String("kin", ":6054", "where it listens for the other devices")
	music := flag.String("music", ":8928", "where it listens for Music Assistant; nowhere when empty")
	sim := flag.String("sim", "", "a pretend device with a screen this large, such as 1280x720, or with a ring of lights, such as ring12")
	app := flag.String("helper", "", "where the app listens that does the hardware, on a device that keeps its own system")
	demo := flag.Bool("demo", false, "show the panel without a Home Assistant, for a first look")
	over := flag.Bool("watch", false, "bring the device into a Wi-Fi network when it knows none, and take it back to how it came when the volume buttons are held: runs as root")
	lends := flag.Bool("radio", false, "lend the kernel's Bluetooth radio to the program, which is an ordinary user: the only thing here that needs root")
	needs := flag.Bool("needs", false, "say which files it must be allowed to use")
	version := flag.Bool("version", false, "say the version")
	base := flag.String("base", "", "the folder of the system this is part of")
	in := flag.String("in", "", "where a new version is left for base/update")
	parcel := flag.String("take", "", "check and unpack this update, print its version, and end; with -device, -kind and -to")
	kind := flag.String("kind", "", "with -take: program or system")
	to := flag.String("to", "", "with -take: the folder it goes into")
	flag.Parse()
	if *version {
		fmt.Println(Version)
		return
	}
	if *parcel != "" {
		if err := take(*parcel, *kind, *to, *device); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		return
	}
	if *over {
		slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
		slog.Error("Nobody brings it into a network or erases it any more", "err", watchOver(*device, *state, *in))
		os.Exit(1)
	}
	if *lends {
		slog.Error("The Bluetooth radio is not lent any more", "err", lend())
		os.Exit(1)
	}
	if *needs {
		f, err := profile.Read(*device)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		for _, n := range f.Needs() {
			fmt.Println(n)
		}
		return
	}
	// Photos come and go by the megabyte; the rest is small.
	debug.SetGCPercent(60)
	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, nil)))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, *device, *app, *state, *models, *port, *near, *music, *sim, *base, *in, *demo); err != nil {
		slog.Error("Igor could not start", "err", err)
		os.Exit(1)
	}
}

// leave ends the program some time after it was told to stop, in case something in it does not.
var leave = func(after time.Duration) { time.AfterFunc(after, func() { os.Exit(0) }) }

func run(ctx context.Context, device, app, state, models, port, near, music, sim, base, in string, demo bool) error {
	g := &igor{began: time.Now(), say: map[string]*esphome.TextSensor{}, num: map[string]*esphome.Sensor{}, home: make(chan struct{}, 1), demo: demo}
	g.ctx, g.stop = context.WithCancel(ctx)
	defer g.stop()
	if err := os.MkdirAll(state, 0o700); err != nil {
		return err
	}
	if sim != "" {
		g.dev = pretend(sim)
	} else if app != "" {
		var err error
		if g.dev, err = helper.Open(app); err != nil {
			return fmt.Errorf("the app at %s: %w", app, err)
		}
		defer g.dev.Host.Close()
	} else {
		f, err := profile.Read(device)
		if err != nil {
			return err
		}
		g.dev = f.Open()
	}
	if port != ":80" {
		if n := portOf(port); n > 0 {
			g.port = ":" + strconv.Itoa(n)
		}
	}
	d := g.dev
	has := map[string]bool{"app": true, "screen": d.Screen != nil, "light": d.Light != nil, "motion": d.Motion != nil, "mic": d.Mic != nil, "mics": voice.Several(d.Mic), "speaker": d.Speaker != nil, "buzzer": d.Buzzer != nil, "ring": d.Ring != nil, "battery": d.Power != nil, "camera": d.Camera != nil, "cameras": d.Camera != nil && d.Behind != nil, "near": d.Near != nil && d.Screen != nil, "bluetooth": d.Bluetooth != nil, "phones": d.Bluetooth != nil}
	if d.Host != nil {
		has["guest"], has[d.ID] = true, true
	}
	if k, ok := d.Power.(hw.Keeper); ok {
		has["charge"], has["rest"] = true, k.Rests()
	}
	var err error
	if g.set, err = settings.Open(state, func(w string) bool { return has[w] }, d.Buttons...); err != nil {
		return err
	}
	defer func() { _ = g.set.Save() }()
	if g.id, err = ha.WhoAmI(state, d.Short, address); err != nil {
		return err
	}
	if g.id.First != "" {
		g.set.Begin("device.name", g.id.First)
	}
	if d.Edge > 0 {
		g.set.Begin("look.size", fitting(d.Edge))
	}
	g.zone(state)

	if d.Speaker != nil {
		g.mix = audio.New(d.Speaker)
		defer g.mix.End()
		g.mix.Volume(g.loud())
		g.mix.Duck(g.set.Num("sound.duck") / 100)
		g.shelve(state)
	}
	g.renewals(base, in, d.ID)
	g.line = ha.NewClient(state)
	g.house = ha.NewDevice(g.id, g.set)
	ha.Peer = g.house.Peer
	g.web = &web.Server{Set: g.set, Name: func() string { return g.set.Str("device.name") }, Node: g.id.Node, Model: d.Maker + " " + d.Model, Version: Version,
		Up: func() bool { return g.house.Sat.Subscribed() }, House: g.line.Base, Through: g.line.Through, SignIn: g.line.SignIn, Forget: g.forget, Here: g.here, More: g.bench(), Kin: portOf(near), Can: has,
		Family: g.houseTold, Renew: g.receive, Renewal: g.renew.state, Senses: g.senses, Lost: func() bool { return !g.id.Paired() }, Homed: func() string { s, _ := g.homed.Load().(string); return s }}
	if g.shelf != nil {
		g.web.Sounds = tunes{g}
	}
	if c, ok := d.Speaker.(hw.Constant); ok && c.Constant() {
		g.web.Late = c.Late
	}
	if d.Screen == nil && d.Keys != nil {
		g.web.Press = &web.Press{Show: g.asks}
	}
	if sim == "" {
		g.web.Door, g.web.Erase, g.web.Off = g.door(), g.root(in, setup.AskErase), g.root(in, setup.AskOff)
		g.reboot = g.root(in, setup.AskRestart)
		if in != "" {
			g.web.Wifi = g.nets()
		}
		g.web.Again = func() { time.AfterFunc(700*time.Millisecond, g.restart) }
	}
	if err := g.web.Setup(state); err != nil {
		return err
	}
	g.album = &photos.Album{Set: g.set, List: g.line.Photos, Fetch: g.line.Fetch}
	g.album.Setup()

	if d.Mic != nil && d.Speaker != nil {
		g.ears = &voice.Engine{Set: g.set, Mix: g.mix, Sat: g.house.Sat, Full: g.full, Alarm: g.ringing.Load, Quiet: g.quiet, Tell: g.told, Chime: g.chime, Intro: g.intro}
		g.ears.Setup(models, filepath.Join(state, "models"))
		g.web.Words = words{g}
		g.house.Sat.OnTimer = g.timer
	}
	g.light()
	if d.Screen != nil {
		do := g.hands()
		do.Live = g.watchLive()
		if g.web.Erase != nil {
			do.Erase = func() { _ = g.web.Erase() }
		}
		if g.web.Wifi != nil {
			do.Net = func(what string, c setup.Choice) { go g.net(what, c) }
		}
		if g.web.Off != nil {
			do.Off = func() { _ = g.web.Off() }
		}
		g.gallery(state)
		g.shell = ui.New(d, g.set, do)
		g.shell.Own, g.web.Own = g.faces, owned{g.faces, g}
		g.shell.Version, g.shell.Paired, g.shell.Code, g.shell.Signed = Version, g.id.Paired(), g.web.Code(), g.line.Base() != ""
		if g.ears != nil {
			g.shell.Phrase = g.ears.Phrase()
		}
		g.shell.Zone = time.Local
		g.shell.System, g.shell.As = update.OSName(g.renew.os), map[string]string{"android": "Igor for Android", "ios": "Igor for iPad and iPhone"}[d.ID]
		if in != "" && g.web.Wifi == nil {
			_, g.shell.Behind = g.rooted()
		}
		g.web.Shot, g.web.Glass = g.shell.Shot, g.shell.Glass
	}
	if d.Camera != nil {
		g.web.Eye = g.picture
	}
	g.bluetooth(state)
	g.family(state, near)
	if err := g.entities(); err != nil {
		return err
	}
	g.set.Watch(g.changed)
	g.hosted()
	defer g.speaker(state, music)()
	g.house.Up = func(up bool) {
		g.away.Store(!up && g.id.Paired())
		g.linked(up)
		g.shine(g.lit)
		if up {
			g.awake()
		}
		g.post(func(s *ui.Shell) {
			s.House = up || g.demo
			s.Paired = s.Paired || up && g.id.Paired()
		})
	}
	g.line.Up = g.lined

	if !g.id.Paired() { // Home Assistant does not know it yet, and it waits for being added
		g.awake()
	}
	if sim == "" {
		go g.setups()
	}
	go g.line.Run(g.ctx)
	go g.house.Run(g.ctx)
	go g.album.Run(g.ctx)
	go g.kin.Run(g.ctx)
	go g.homing(state)
	go g.watch()
	go g.dusk()
	if g.dev.Near != nil {
		go g.nearby()
	}
	go func() {
		srv := &http.Server{Addr: port, Handler: g.web.Handler(), ReadHeaderTimeout: 5 * time.Second}
		context.AfterFunc(g.ctx, func() { _ = srv.Close() })
		for g.ctx.Err() == nil {
			if err := srv.ListenAndServe(); g.ctx.Err() == nil {
				slog.Error("The web page ended", "err", err)
				time.Sleep(10 * time.Second)
			}
		}
	}()
	if d.Keys != nil {
		go g.buttons(g.events)
	}
	if d.Shutter != nil {
		go g.shutter()
	}
	if d.Motion != nil {
		go g.moves()
	}
	if g.ears != nil {
		go func() {
			runtime.LockOSThread() // the microphone waits for nobody
			hurried()
			g.ears.Run(g.ctx, d.Mic)
		}()
	}
	go func() { // base/alive restarts what stops doing this
		for {
			_ = os.WriteFile(filepath.Join(state, "alive.log"), []byte(strconv.FormatInt(int64(time.Since(g.began)/time.Second), 10)+" "+strconv.Itoa(os.Getpid())+"\n"), 0o600)
			select {
			case <-g.ctx.Done():
				return
			case <-time.After(10 * time.Second):
			}
		}
	}()
	slog.Info("Igor is up", "version", Version, "device", d.ID, "name", g.set.Str("device.name"), "after", time.Since(g.began).Round(time.Millisecond))
	if g.shell == nil {
		<-g.ctx.Done()
		return nil
	}
	if g.demo {
		go g.example()
	} else {
		g.room(state)
	}
	g.shell.Run(g.ctx)
	return nil
}

// address is that of the Wi-Fi. On the first start of a device its radio may take a while, and some drivers give every
// unit the same one until the start-up system has put that right: it says when it has.
func address() string {
	for range 60 {
		if b, err := os.ReadFile("/run/igor.mac"); err == nil {
			return strings.TrimSpace(string(b))
		}
		if _, err := os.Stat("/run/igor.on"); err != nil {
			return "" // not on a device
		}
		time.Sleep(time.Second)
	}
	if i, err := net.InterfaceByName("wlan0"); err == nil {
		return i.HardwareAddr.String()
	}
	return ""
}

// here shows which device it is.
func (g *igor) here() {
	if g.lights != nil {
		g.lights.Here()
	}
	g.post(func(s *ui.Shell) { s.Wake(); s.Say("info", "This is "+g.set.Str("device.name")) })
}

// forget lets go of Home Assistant, so that it can be added again.
func (g *igor) forget() error {
	if err := g.house.Forget(); err != nil {
		return err
	}
	g.post(func(s *ui.Shell) { s.Say("check", "Ready to be added again") })
	return nil
}

// asks is the device waiting for somebody to hold a button, or no longer.
func (g *igor) asks(on bool) {
	if g.lights != nil {
		g.lights.Ask(on)
	}
}

func (g *igor) post(f func(*ui.Shell)) {
	if g.shell != nil {
		g.shell.Post(f)
	}
}

// full makes one of Home Assistant's own addresses whole.
func (g *igor) full(u string) string {
	if strings.HasPrefix(u, "/") {
		if g.line.Base() != "" && !g.line.Through() {
			return g.line.Full(u)
		}
		if p := g.house.Peer(); p != "" { // what is to be heard comes the shortest way
			return "http://" + p + ":8123" + u
		}
	}
	return u
}

// zone sets the clock's zone: the one kept from last time, until Home Assistant says.
func (g *igor) zone(state string) {
	if b, err := os.ReadFile(filepath.Join(state, "zone")); err == nil {
		if z := place(strings.TrimSpace(string(b))); z != nil {
			time.Local = z
		}
	}
}

// zoned is Home Assistant saying which zone it is in: over the signed-in line, or through the panel.
func (g *igor) zoned(name string) {
	z := place(name)
	if z == nil || name == time.Local.String() {
		return
	}
	time.Local = z
	g.post(func(s *ui.Shell) { s.Zone = z })
	_ = settings.Write(filepath.Join(g.set.Dir(), "zone"), []byte(name))
}

// place is a time zone by its name, or by the rule that some systems write instead, such as
// EST5EDT,M3.2.0,M11.1.0; nil when it is neither.
func place(name string) *time.Location {
	if name == "" {
		return nil
	}
	if z, err := time.LoadLocation(name); err == nil {
		return z
	}
	// A zone file with nothing in it but the rule: two headers, the second for 64-bit times.
	head := func(types, chars byte) []byte {
		b := make([]byte, 44)
		copy(b, "TZif2")
		b[39], b[43] = types, chars
		return b
	}
	body := []byte{0, 0, 0, 0, 0, 0, 'U', 'T', 'C', 0}
	b := slices.Concat(head(1, 4), body, head(1, 4), body, []byte("\n"+name+"\n"))
	z, err := time.LoadLocationFromTZData(name, b)
	if err != nil || !strings.ContainsAny(name, "0123456789") {
		return nil
	}
	if at, _ := time.Now().In(z).Zone(); !strings.HasPrefix(name, at) && !strings.Contains(name, at) { // it did not understand it
		return nil
	}
	return z
}

// lined is told when the signed-in line comes and goes.
func (g *igor) lined(up bool) {
	if !up {
		return
	}
	ctx, done := context.WithTimeout(g.ctx, time.Minute)
	defer done()
	g.zoned(g.line.Zone(ctx))
	g.post(func(s *ui.Shell) { s.Signed = true })
	if of := g.set.Str("weather.of"); g.set.Is("weather.on") && of != "" {
		err := g.line.Weather(g.ctx, of, func(w ha.Weather) { g.post(func(s *ui.Shell) { s.Weather = &w }) })
		if err != nil {
			slog.Warn("No weather", "from", of, "err", err)
		}
	}
	g.calendars()
}

// example keeps the made-up house on the screen, and its clock right.
func (g *igor) example() {
	for g.ctx.Err() == nil {
		g.post((*ui.Shell).Demo)
		select {
		case <-g.ctx.Done():
		case <-time.After(5 * time.Second):
		}
	}
}

// calendars follows the chosen ones, and lets go of those before.
func (g *igor) calendars() {
	if g.shell == nil {
		return
	}
	ctx, stop := context.WithCancel(g.ctx)
	if was := g.plans.Swap(&stop); was != nil {
		(*was)()
	}
	var ids []string
	if of := g.set.Str("calendar.of"); of != "" {
		ids = strings.Split(of, ",")
	} else {
		g.post(func(s *ui.Shell) { s.Agenda = nil })
	}
	go g.line.Follow(ctx, ids, func() *time.Location { return time.Local }, func(all []ha.Calendar) {
		var o []settings.Option
		for _, c := range all {
			o = append(o, settings.Option{Value: c.ID, Name: c.Name, Color: c.Color})
		}
		slices.SortFunc(o, func(a, b settings.Option) int { return strings.Compare(a.Name, b.Name) })
		g.set.Offer("calendar.of", o)
	}, func(a *ha.Agenda) {
		g.post(func(s *ui.Shell) {
			if ctx.Err() == nil {
				s.Agenda = a
			}
		})
	})
}

// hands is what the screen may do.
func (g *igor) hands() ui.Do {
	return ui.Do{
		Forget: func() {
			go func() {
				if err := g.forget(); err != nil {
					slog.Error("Home Assistant could not be forgotten", "err", err)
					g.post(func(s *ui.Shell) { s.Say("info", "That did not work") })
				}
			}()
		},
		Measure: func() {
			go func() {
				all := g.senses().All
				g.post(func(s *ui.Shell) { s.Senses = all })
			}()
		},
		Rooms: func() {
			go func() {
				if all, err := g.line.Rooms(g.ctx); err == nil {
					g.post(func(s *ui.Shell) { s.Rooms = all })
				}
			}()
		},
		Named: func() {
			go func() {
				icon, say := "check", "Home Assistant has it too"
				if err := g.line.Rename(g.ctx, g.id.MAC, g.set.Str("device.name"), g.set.Str("device.room")); err != nil {
					slog.Warn("Home Assistant did not take the name and the room", "err", err)
					icon, say = "info", "Saved here, but Home Assistant did not take it"
				}
				g.post(func(s *ui.Shell) { s.Say(icon, say) })
			}()
		},
		Talk: func() {
			if g.ears != nil {
				g.ears.Talk()
			}
		},
		Cancel: func() {
			if g.ears != nil {
				go g.ears.Cancel()
			}
		},
		Quiet: func() { go g.quiet() },
		Act:   g.actOn,
		Call:  func(what, who string) { go g.call(what, who) },
		Music: func(w string) { go g.command(w) },
		Tick:  g.touched,
		Lift:  g.lift,
		Sound: g.chime,
		Try:   func(key string) { go g.try(g.set.Sound(key), g.set.Kind(key)) },
		Level: func() float64 {
			if g.ears == nil {
				return 0
			}
			if p := g.kin.Call.State().Phase; p == kin.Talking {
				return max(g.mix.Level(), g.ears.Voice())
			} else if g.ears.State().Phase == voice.Replying || p == kin.Hearing {
				return g.mix.Level()
			}
			return g.ears.Voice()
		},
		Photo: func(w, h int) *ui.Photo {
			if r := g.album.Next(w, h); r != nil {
				return &ui.Photo{Image: r.Image, Whole: r.Whole}
			}
			return nil
		},
		Turn: g.album.Turn,
		Warm: g.album.Warm,
		Cast: func(v any) {
			if c, is := v.(surface.Command); is && time.Now().UnixNano() < g.dry.Load() {
				slog.Info("A test's finger moved something; the house was not told", "id", c.ID)
				return
			}
			if l := g.cast.Load(); l != nil {
				l.Send(v)
			}
		},
		Join: func(c setup.Choice) { go g.tell("/setup/join", c) },
		Networks: func(look bool) {
			if look {
				go g.tell("/setup/look", nil)
			} else {
				go g.networks()
			}
		},
		Again: func() { time.AfterFunc(700*time.Millisecond, g.restart) },
		Awake: func(on bool) {
			if g.screen != nil {
				g.screen.Set(on)
			}
		},
	}
}

// restart starts the whole device again, or at least the program on a system that cannot be asked for more.
func (g *igor) restart() {
	if g.reboot != nil {
		err := g.reboot()
		if err == nil {
			return
		}
		slog.Warn("The device could not be started again", "err", err)
	}
	g.again()
}

// again starts the program anew; what started it does the rest.
func (g *igor) again() {
	_ = g.set.Save()
	g.stop()
	leave(3 * time.Second)
}

// told is told how the conversation goes.
func (g *igor) told(s voice.State) {
	g.hurry()
	g.post(func(u *ui.Shell) { u.Voice = s })
	g.shine(func(l *lights.State) { l.Phase = s.Phase })
	if s.Heard != "" && g.say["last_heard"].Get() != s.Heard {
		g.say["last_heard"].Set(s.Heard)
	}
	if s.Reply != "" && g.say["last_reply"].Get() != s.Reply {
		g.say["last_reply"].Set(s.Reply)
	}
}

// changed passes a setting on to who it is for.
func (g *igor) changed(k string) {
	if lightKey(k) {
		g.shine(g.lit)
	}
	if strings.HasPrefix(k, "night.") {
		g.nightly()
	}
	g.speakerSet(k)
	g.hostSet(k)
	g.sounded(k)
	switch k {
	case homeKey:
		if g.set.Str(k) != "" {
			select {
			case g.home <- struct{}{}:
			default:
			}
		}
	case "bluetooth.lend", "bluetooth.play", "bluetooth.pair", "bluetooth.forget", "device.name":
		g.radio.changed()
	case "camera.on", "voice.mute":
		if g.dev.Camera != nil && g.sees() != nil {
			g.blind()
		}
	case "camera.which":
		g.blind()
	case "sound.level":
		if g.mix != nil {
			g.radio.level(g.set.Num(k) / 100)
			g.mute(false)
			v := g.set.Num(k) / 100
			if !g.ringing.Load() {
				g.mix.Volume(g.loud())
			}
			g.player.SetVolume(float32(v))
			g.volume.Set(float32(v * 100))
			if g.lights != nil {
				g.lights.Volume(v)
			}
		}
	case "sound.ring":
		if g.ringing.Load() {
			g.mix.Volume(g.set.Num(k) / 100)
		}
	case "sound.duck":
		if g.mix != nil {
			g.mix.Duck(g.set.Num(k) / 100)
		}
	case "voice.word":
		if g.ears != nil {
			p := g.ears.Phrase()
			g.post(func(s *ui.Shell) { s.Phrase = p })
		}
	case "cast.at":
		if g.pages.change != nil {
			g.pages.again()
		}
	case "calendar.of":
		if g.line.Base() != "" {
			g.calendars()
		} else if g.set.Str(k) == "" {
			g.post(func(s *ui.Shell) { s.Agenda = nil })
		}
	case "weather.of", "weather.on":
		go func() {
			if !g.set.Is("weather.on") {
				g.post(func(s *ui.Shell) { s.Weather = nil })
				return
			}
			g.lined(g.line.Base() != "")
		}()
	}
}

// timer is Home Assistant about a timer somebody asked for here.
func (g *igor) timer(e esphome.TimerEvent) {
	g.mu.Lock()
	i := slices.IndexFunc(g.timers, func(t ui.Timer) bool { return t.ID == e.TimerID })
	left := time.Duration(e.SecondsLeft) * time.Second
	t := ui.Timer{ID: e.TimerID, Name: e.Name, Ends: time.Now().Add(left), Left: left, Total: time.Duration(e.TotalSeconds) * time.Second, Held: !e.IsActive}
	switch e.Type {
	case api.VoiceAssistantTimerEvent_VOICE_ASSISTANT_TIMER_STARTED, api.VoiceAssistantTimerEvent_VOICE_ASSISTANT_TIMER_UPDATED:
		if i < 0 {
			g.timers = append(g.timers, t)
		} else {
			g.timers[i] = t
		}
	default:
		if i >= 0 {
			g.timers = slices.Delete(g.timers, i, i+1)
		}
	}
	slices.SortFunc(g.timers, func(a, b ui.Timer) int { return a.Ends.Compare(b.Ends) })
	all := slices.Clone(g.timers)
	g.mu.Unlock()
	g.post(func(s *ui.Shell) { s.Timers = all })
	g.num["timers"].Set(float32(len(all)))
	next := "None"
	if len(all) > 0 {
		next = all[0].Ends.Format("15:04:05")
	}
	g.say["next_timer"].Set(next)
	if e.Type == api.VoiceAssistantTimerEvent_VOICE_ASSISTANT_TIMER_FINISHED {
		name := e.Name
		if name == "" {
			name = "Timer"
		}
		go func() {
			// Not over somebody who is speaking: Home Assistant would hear the bell too.
			for range 60 {
				if g.ears == nil || !g.ears.State().Phase.Busy() {
					break
				}
				time.Sleep(500 * time.Millisecond)
			}
			g.ring(name)
		}()
	}
}

// loud is how loud everything but an alarm may be now.
func (g *igor) loud() float64 {
	if g.hushed.Load() {
		return 0
	}
	v := g.set.Num("sound.level")
	if most, ok := g.set.Get("night.volume").(float64); ok && g.set.Night(time.Now()) {
		v = min(v, most)
	}
	return v / 100
}

// nightly passes on that night came or went, or that what it means was changed.
func (g *igor) nightly() {
	is := g.set.Night(time.Now())
	if g.night != nil {
		g.night.Set(is)
	}
	if g.mix != nil && !g.ringing.Load() {
		g.mix.Volume(g.loud())
	}
	g.shine(g.lit)
}

// hurry has the processor run fast while there is something to listen through: at its lowest speed the
// echo canceller and "stop" together take nearly all the time there is.
func (g *igor) hurry() {
	if g.dev.Boost != nil && g.ears != nil {
		p := g.ears.State().Phase
		g.dev.Boost("voice", g.ringing.Load() || p == voice.Listening || p == voice.Replying || g.kin != nil && g.kin.Call.State().Phase != kin.Off)
	}
}

func (g *igor) ring(name string) {
	g.ringing.Store(true)
	g.hurry()
	g.mix.Volume(g.set.Num("sound.ring") / 100)
	g.mix.Alarm(g.sound("sound.timer"))
	g.post(func(s *ui.Shell) { s.Ringing = name })
	g.shine(func(s *lights.State) { s.Ringing = true })
	time.AfterFunc(10*time.Minute, g.quiet) // nobody is there
}

func (g *igor) quiet() {
	if g.ringing.Swap(false) {
		g.hurry()
		g.mix.Alarm(nil)
		g.mix.Volume(g.loud())
		g.post(func(s *ui.Shell) { s.Ringing = "" })
		g.shine(func(s *lights.State) { s.Ringing = false })
	}
}

func readNumber(p string) (float64, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	return v, err == nil
}

// wifi is how well the Wi-Fi is heard, in dBm.
func (g *igor) wifi() (float64, bool) {
	if g.dev.Signal != nil {
		return g.dev.Signal()
	}
	b, _ := os.ReadFile("/proc/net/wireless")
	for _, l := range strings.Split(string(b), "\n") {
		if f := strings.Fields(l); len(f) > 4 && strings.HasSuffix(f[0], ":") {
			v, err := strconv.ParseFloat(strings.TrimSuffix(f[3], "."), 64)
			if v > 63 { // written without its sign
				v -= 256
			}
			return v, err == nil && v < 0
		}
	}
	return 0, false
}

// dusk looks when it is night: twice a second where the room's light says so, so that it can be at once.
func (g *igor) dusk() {
	was := false
	for {
		wait := 5 * time.Second
		if g.dev.Light != nil && g.set.Str("night.by") == "dark" {
			wait = 500 * time.Millisecond
		}
		if g.dev.Light != nil {
			if v, err := g.dev.Light.Lux(); err == nil {
				g.set.Gloom(v, time.Now())
			}
		}
		if is := g.set.Night(time.Now()); is != was {
			was = is
			g.nightly()
		}
		select {
		case <-g.ctx.Done():
			return
		case <-time.After(wait):
		}
	}
}

// watch looks at what changes slowly.
func (g *igor) watch() {
	t := time.NewTicker(5 * time.Second)
	defer t.Stop()
	tend := &care{}
	for i := 0; ; i++ {
		ips := ha.Addresses()
		at := "http://" + g.id.Node + ".local" + g.port
		if len(ips) > 0 {
			at = "http://" + ips[0] + g.port
			if is := ips[0] + g.port; g.say["ip_address"].Get() != is { // Home Assistant's app finds the page by it
				g.say["ip_address"].Set(is)
			}
		}
		var bat *hw.Battery
		if g.dev.Power != nil {
			if b, err := g.dev.Power.Battery(); err == nil {
				bat = &b
				if i%3 == 0 {
					g.keep(tend, b)
				}
			}
		}
		facts := [][2]string{} // what it measures is on the page for that
		sig, heard := g.wifi()
		if g.dev.Host != nil {
			facts = append(facts, g.dev.Host.Facts()...)
		}
		facts = append(facts, [2]string{"Device", g.dev.Maker + " " + g.dev.Model})
		if g.shell != nil {
			paired := g.id.Paired()
			igor, system := g.renew.stand()
			g.post(func(s *ui.Shell) {
				s.Address, s.NoNetwork, s.Battery, s.Facts, s.Paired, s.IgorIs, s.SystemIs = at, len(ips) == 0, bat, facts, paired, igor, system
			})
		}
		if i%6 == 0 {
			if heard {
				g.num["wifi_signal"].Set(float32(sig))
			}
			if g.dev.Light != nil {
				if v, err := g.dev.Light.Lux(); err == nil {
					g.num["lux"].Set(float32(v))
				}
			}
			if g.jack != nil {
				g.jack.Set(g.dev.Jack())
			}
			if g.dev.Near != nil {
				if v, ok := g.dev.Near(); ok {
					g.num["proximity"].Set(float32(v))
				}
			}
			if bat != nil {
				g.drained(bat.Percent, bat.Plugged)
				g.num["battery"].Set(float32(max(bat.Percent, 0)))
				if g.num["battery_voltage"] != nil {
					g.num["battery_voltage"].Set(float32(bat.Volts))
					g.num["battery_temperature"].Set(float32(bat.Celsius))
				}
			}
			if v, ok := readNumber("/sys/class/thermal/thermal_zone0/temp"); ok && g.dev.Host == nil {
				if v > 1000 {
					v /= 1000
				}
				g.num["processor_temperature"].Set(float32(v))
			}
		}
		select {
		case <-g.ctx.Done():
			return
		case <-t.C:
		}
	}
}

func portOf(at string) int {
	_, p, _ := strings.Cut(at, ":")
	n, _ := strconv.Atoi(p)
	return n
}
