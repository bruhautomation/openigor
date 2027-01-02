package settings

import "slices"

// Everything that can be set, described once. The settings screens, the web page and what Home Assistant
// is offered are all made from this list, so a new setting is one entry here.

// Kind is what a setting holds.
type Kind string

const (
	Switch Kind = "switch" // bool
	Range  Kind = "range"  // a number between Min and Max
	Choice Kind = "choice" // one of Options
	Many   Kind = "many"   // any of Options, as a comma-separated string
	Time   Kind = "time"   // minutes after midnight
	Text   Kind = "text"
	Color  Kind = "color" // one of Options, or a color of one's own: "#rrggbb"
	Note   Kind = "note"  // holds nothing: something to know about the page it is on
)

// Option is one of a choice. Color, "#rrggbb", is for those that are one.
type Option struct {
	Value, Name string
	Color       string `json:",omitempty"`
	Needs       string `json:"-"` // hardware without which it is not offered
}

// Def describes one setting.
type Def struct {
	Key, Group string
	Name, Help string
	Kind       Kind
	Default    any
	Min, Max   float64
	Step       float64
	Unit       string
	Stops      []float64 // the only values, in order, where even steps would not do
	None       string    // what 0 is called, where it means none
	Options    []Option
	// When hides it unless another setting has one of these values: "key=a|b"; "key=*" is any but none.
	When string
	// Needs is hardware without which it makes no sense: screen, light, motion, mic, mics (several that it can tell apart), speaker, buzzer,
	// ring, camera, near, and app: a device that can look for Igor Hub, guest: a system of its own that this program is a guest of, also by its name: android, ios. "a|b" is one of them, "a&b" both.
	Needs string
	// Acts makes its options everything a swipe or a button can do on this device.
	Acts bool
	// HA offers it to Home Assistant too.
	HA bool
	// Own is one that no two devices share, such as the name.
	Own bool
	// Uses is the sensor it goes by: light, motion, near or battery. The page of the sensors shows it too.
	Uses string
	// Open is one whose options are not all known here: it keeps what is none of them.
	Open bool
	// Was is what a choice there was once has become.
	Was map[string]string
	// Sound says that the options are sounds, and which kind: see sounds.go.
	Sound string
	// Mine is which of the owner's own faces and themes are offered too: home, screensaver or theme.
	Mine string
}

// spans are the stops of a slider over time, in minutes: every one to 10, every fifth to an hour, every
// tenth after that.
func spans(from, to float64) (out []float64) {
	for m := 0.; m <= to; {
		if m >= from {
			out = append(out, m)
		}
		switch {
		case m < 10:
			m++
		case m < 60:
			m += 5
		default:
			m += 10
		}
	}
	return out
}

// waits are the stops for how long a room has to stay dark or bright, in seconds.
var waits = []float64{0, 1, 2, 3, 5, 10, 15, 20, 30, 45, 60, 90, 120, 180, 300, 600, 900, 1800}

// lows are the stops for how dark is dark, in lux.
var lows = func() []float64 {
	out := []float64{0, .5}
	for l := 1.; l <= 50; l++ {
		out = append(out, l)
	}
	return out
}()

// Groups are what belongs together. Where each one is found is in Pages.
var Groups = []struct{ ID, Name, Icon, Line string }{
	{"screensaver", "Screensaver", "image", "What shows when nobody is using it"},
	{"display", "Display", "sun", "Brightness, colors and rotation"},
	{"night", "Night", "moon", "When it is night, and what changes then"},
	{"home", "Home screen", "home", "Clock, weather and where it returns to"},
	{"calendar", "Calendar", "calendar", "Home Assistant's calendars, and where they show"},
	{"gestures", "Gestures", "hand", "What swipes and taps do"},
	{"buttons", "Buttons", "power", "What the device's own buttons do"},
	{"lights", "Lights", "sun", "The ring that shows it is listening"},
	{"voice", "Voice", "mic", "Wake words and replies"},
	{"intercom", "Intercom", "call", "Talking from one device to another"},
	{"camera", "Camera", "camera", "The device's own camera, off until you turn it on"},
	{"sound", "Volume", "volume", "How loud everything is, vibration, and music from elsewhere"},
	{"sounds", "Sounds", "music", "What you hear when you touch, talk, or a timer ends"},
	{"bluetooth", "Bluetooth", "bluetooth", "Sensors nearby for Home Assistant, and music from phones"},
	{"battery", "Power", "battery", "Restart, power off, and the battery"},
	{"app", "This app", "grid", "Starting by itself, and staying in front"},
	{"sensors", "Sensors", "gauge", "What the device measures now"},
	{"about", "About", "info", "Name, connections and version"},
}

func opts(pairs ...string) (out []Option) {
	for i := 0; i < len(pairs); i += 2 {
		out = append(out, Option{Value: pairs[i], Name: pairs[i+1]})
	}
	return out
}

// retired are settings there once were: what a touch does was another matter on the screensaver and at night, and a
// slider ticked. Night mode had a switch of its own.
var retired = []string{"gesture.wake", "night.touch", "night.on", "sound.hello", "sound.notch"}

// Renew carries over what a setting that is gone said, where another one says it now.
func Renew(kept map[string]any) {
	if kept["night.on"] == false {
		kept["night.by"] = "hand"
	}
	delete(kept, "night.on")
	if was := kept["touch.step"]; was == "zoom" || was == "dynamic" {
		delete(kept, "touch.step")
	}
}

// Retired says whether a setting is gone for good. What somebody chose for it means nothing any more.
func Retired(key string) bool { return slices.Contains(retired, key) }

// wakes are what something that comes close to a screen that is resting can do.
var wakes = opts("wake", "Wake the screen", "talk", "Wake it and listen", "home", "Wake it at the clock", "room", "Wake it at the room page", "panel", "Wake it with the quick panel")

var savers = opts("photos", "Photos", "clock", "Clock", "aurora", "Aurora", "stars", "Stars", "calendar", "Calendar")

func colors(l ...string) (out []Option) {
	for i := 0; i < len(l); i += 3 {
		out = append(out, Option{Value: l[i], Name: l[i+1], Color: l[i+2]})
	}
	return out
}

// tones are what a screen is colored with, and lamps what lights are: a light needs far more color to
// look like the same one.
var (
	tones = colors("green", "Green", "#4fd6a0", "teal", "Teal", "#5fd3dc", "blue", "Blue", "#7fb0ff", "violet", "Violet", "#c3a0ff",
		"pink", "Pink", "#ff9ec6", "red", "Red", "#ff8d7d", "amber", "Amber", "#ffb066", "yellow", "Yellow", "#f2d479", "white", "White", "#dfe5e2")
	lamps = colors("green", "Green", "#0ef078", "teal", "Teal", "#00dcdc", "blue", "Blue", "#3c82ff", "violet", "Violet", "#aa5aff",
		"pink", "Pink", "#ff4696", "red", "Red", "#ff180c", "amber", "Amber", "#ff8c1e", "yellow", "Yellow", "#ffc814", "white", "White", "#ffebd7")
	alike = append(opts("same", "The same"), lamps...)
)

// slides are what several fingers can do along one line: set something that follows them, or two actions.
var slides = []Option{{Value: "nothing", Name: "Nothing"}, {Value: "volume", Name: "Slide: volume", Needs: "speaker"}, {Value: "bright", Name: "Slide: brightness"}, {Value: "swipe", Name: "Swipe: an action each way"}}

// List is every setting.
var List = []Def{
	{Key: "saver.on", Group: "screensaver", Name: "Screensaver", Kind: Switch, Default: true, HA: true, Needs: "screen"},
	{Key: "saver.kind", Group: "screensaver", Name: "Show", Kind: Choice, Mine: "screensaver", Default: "photos", HA: true, When: "saver.on=true",
		Options: append(append([]Option{}, savers...), opts("mix", "A mix", "dark", "Nothing (screen off)")...)},
	{Key: "saver.mix", Group: "screensaver", Name: "In the mix", Kind: Many, Default: "photos,aurora,stars", Options: savers, When: "saver.kind=mix"},
	{Key: "saver.mix_every", Group: "screensaver", Name: "Change every", Kind: Range, Default: 10., Min: 1, Max: 180, Step: 1, Stops: spans(1, 180), Unit: "min", When: "saver.kind=mix"},
	{Key: "saver.after", Group: "screensaver", Name: "Start after", Kind: Range, Default: 5., Min: 1, Max: 180, Step: 1, Stops: spans(1, 180), Unit: "min", HA: true, When: "saver.on=true"},
	{Key: "saver.bright", Group: "screensaver", Name: "Brightness", Help: "Compared to normal", Kind: Range, Default: 70., Min: 5, Max: 100, Step: 5, Unit: "%", When: "saver.on=true"},
	{Key: "saver.info", Group: "screensaver", Name: "Time and weather on top", Kind: Choice, Default: "corner", When: "saver.on=true",
		Options: opts("none", "Hide", "time", "Time only", "corner", "Time and weather")},
	{Key: "saver.event", Group: "screensaver", Name: "Next event on top", Help: "Under the time, from the calendars", Kind: Switch, Default: false, When: "saver.info=time|corner"},
	{Key: "saver.info_at", Group: "screensaver", Name: "Where", Kind: Choice, Default: "left", When: "saver.info=time|corner",
		Options: opts("left", "Bottom left", "right", "Bottom right", "roam", "Moves around")},
	{Key: "aurora.speed", Group: "screensaver", Name: "Aurora speed", Help: "100% is slow and calm", Kind: Range, Default: 100., Min: 0, Max: 400, Step: 10, Unit: "%", None: "Still", When: "saver.kind=aurora|mix"},
	{Key: "aurora.strength", Group: "screensaver", Name: "Aurora intensity", Kind: Range, Default: 100., Min: 20, Max: 200, Step: 10, Unit: "%", When: "saver.kind=aurora|mix"},
	{Key: "stars.speed", Group: "screensaver", Name: "Stars speed", Help: "100% is slow and calm", Kind: Range, Default: 100., Min: 0, Max: 400, Step: 10, Unit: "%", None: "Still", When: "saver.kind=stars|mix"},
	{Key: "stars.strength", Group: "screensaver", Name: "Stars intensity", Kind: Range, Default: 100., Min: 20, Max: 200, Step: 10, Unit: "%", When: "saver.kind=stars|mix"},
	{Key: "photos.every", Group: "screensaver", Name: "New photo every", Kind: Range, Default: 20., Min: 5, Max: 3600, Step: 5, Stops: []float64{5, 10, 15, 20, 25, 30, 40, 50, 60, 90, 120, 180, 240, 300, 600, 900, 1800, 3600}, Unit: "s", HA: true, When: "saver.kind=photos|mix"},
	{Key: "photos.order", Group: "screensaver", Name: "Photo order", Kind: Choice, Default: "shuffle", When: "saver.kind=photos|mix",
		Options: opts("shuffle", "Shuffled", "name", "In order")},
	{Key: "photos.only", Group: "screensaver", Name: "Which photos", Kind: Choice, Default: "all", When: "saver.kind=photos|mix",
		Options: opts("all", "All", "match", "Only those that match the screen", "landscape", "Only landscape", "portrait", "Only portrait")},
	{Key: "photos.fit", Group: "screensaver", Name: "Photo size", Kind: Choice, Default: "smart", When: "saver.kind=photos|mix",
		Options: opts("smart", "Smart", "fill", "Fill the screen", "whole", "Whole photo")},
	{Key: "photos.pair", Group: "screensaver", Name: "Two photos together", Help: "Side by side, or top and bottom on an upright screen", Kind: Choice, Default: "auto", When: "saver.kind=photos|mix",
		Options: opts("auto", "When they fit", "always", "Always", "never", "Never")},
	{Key: "photos.change", Group: "screensaver", Name: "Photo change", Kind: Choice, Default: "fade", When: "saver.kind=photos|mix",
		Options: opts("fade", "Fade", "slide", "Slide", "none", "Cut")},
	{Key: "photos.move", Group: "screensaver", Name: "Slow movement", Kind: Switch, Default: false, When: "saver.kind=photos|mix"},
	{Key: "photos.from", Group: "screensaver", Name: "Photo folder", Help: "A folder in Home Assistant's media", Kind: Text, Default: "photos", When: "saver.kind=photos|mix"},
	{Key: "clock.saver", Group: "screensaver", Name: "Clock face", Kind: Choice, Default: "big", Needs: "screen",
		Options: opts("big", "Big numbers", "dial", "Dial", "words", "In words")},
	{Key: "saver.off_after", Group: "screensaver", Name: "Screen off after", Help: "Once the screensaver has been on for so long", Kind: Range, Default: 0., Min: 0, Max: 180, Step: 1, Stops: spans(0, 180), None: "Never", Unit: "min", When: "saver.on=true"},
	{Key: "near.wake", Group: "screensaver", Name: "When something comes close", Help: "To the glass, without touching it", Kind: Choice, Default: "nothing", HA: true, Needs: "near", Uses: "near",
		Options: append(opts("nothing", "Nothing"), wakes...)},
	{Key: "near.how", Group: "screensaver", Name: "How close", Kind: Choice, Default: "close", When: "near.wake=wake|talk|home|room|panel", Needs: "near", Uses: "near",
		Options: opts("very", "Almost touching", "close", "Close", "far", "From further away")},
	{Key: "near.off", Group: "screensaver", Name: "Also when the screen is off", Kind: Switch, Default: true, When: "near.wake=wake|talk|home|room|panel", Needs: "near", Uses: "near"},
	{Key: "near.night", Group: "screensaver", Name: "Also in night mode", Kind: Switch, Default: true, When: "near.wake=wake|talk|home|room|panel", Needs: "near", Uses: "near"},

	{Key: "bright.auto", Group: "display", Name: "Follow the room's light", Help: "The screen gets darker as the room does", Kind: Switch, Default: true, HA: true, Needs: "light", Uses: "light"},
	{Key: "bright.level", Group: "display", Name: "Brightness", Kind: Range, Default: 80., Min: 5, Max: 100, Step: 1, Unit: "%", HA: true, Needs: "screen"},
	{Key: "bright.least", Group: "display", Name: "Never darker than", Kind: Range, Default: 8., Min: 1, Max: 50, Step: 1, Unit: "%", When: "bright.auto=true", Needs: "light", Uses: "light"},
	{Key: "look.color", Group: "display", Name: "Color", Kind: Color, Default: "green", HA: true, Needs: "screen", Options: tones},
	{Key: "look.ground", Group: "display", Name: "Background", Kind: Choice, Default: "dark", HA: true, Needs: "screen",
		Options: opts("dark", "Dark", "black", "Black", "light", "Light")},
	{Key: "look.theme", Group: "display", Name: "Theme", Help: "Colors you added, in place of the two above. Night keeps its warm colors.", Kind: Choice, Mine: "theme", Default: "none", Needs: "screen",
		Options: opts("none", "None")},
	{Key: "look.size", Group: "display", Name: "Display size", Help: "Everything on the screen, smaller or larger", Kind: Range, Default: 100., Min: 70, Max: 110, Step: 5, Unit: "%", Needs: "screen"},
	{Key: "look.turn", Group: "display", Name: "Screen rotation", Help: "Automatic turns the picture with the device. Landscape and Portrait keep it fixed.", Kind: Choice, Default: "auto", Needs: "screen", Uses: "motion",
		Options: opts("auto", "Automatic", "landscape", "Landscape", "portrait", "Portrait", "landscape-flipped", "Landscape, upside down", "portrait-flipped", "Portrait, upside down")},
	{Key: "night.by", Group: "night", Name: "Turn night mode on", Kind: Choice, Default: "clock", Needs: "screen|ring", Uses: "light",
		Options: append(opts("clock", "At set times", "sun", "From sunset to sunrise", "always", "Always", "hand", "Only by hand"), Option{Value: "dark", Name: "When the room is dark", Needs: "light"})},
	{Key: "night.dark", Group: "night", Name: "Dark means at most", Help: "0 lux is no light at all, a dark bedroom 3 or less, one lamp in a corner about 10, a lit room 50 or more", Kind: Range, Default: 3., Min: 0, Max: 50, Step: 1, Stops: lows, Unit: "lux", When: "night.by=dark", Needs: "light", Uses: "light"},
	{Key: "night.dark.for", Group: "night", Name: "Turn on after it was dark for", Help: "So that a shadow changes nothing", Kind: Range, Default: 45., Min: 0, Max: 1800, Step: 1, Stops: waits, Unit: "s", None: "At once", When: "night.by=dark", Needs: "light", Uses: "light"},
	{Key: "night.light.for", Group: "night", Name: "Turn off after it was bright for", Help: "So that a lamp turned on for a moment changes nothing", Kind: Range, Default: 45., Min: 0, Max: 1800, Step: 1, Stops: waits, Unit: "s", None: "At once", When: "night.by=dark", Needs: "light", Uses: "light"},
	{Key: "night.from", Group: "night", Name: "Starts", Kind: Time, Default: 22. * 60, When: "night.by=clock"},
	{Key: "night.to", Group: "night", Name: "Ends", Kind: Time, Default: 7. * 60, When: "night.by=clock"},
	{Key: "night.bright", Group: "night", Name: "Screen brightness", Kind: Range, Default: 12., Min: 1, Max: 100, Step: 1, Unit: "%", Needs: "screen"},
	{Key: "night.red", Group: "night", Name: "Warm colors", Kind: Switch, Default: true, Needs: "screen"},
	{Key: "night.saver", Group: "night", Name: "Screensaver", Kind: Choice, Mine: "screensaver", Default: "clock", Needs: "screen",
		Options: append(append(opts("same", "The same as by day"), savers...), opts("dark", "Nothing (screen off)")...)},
	{Key: "night.aurora.speed", Group: "night", Name: "Aurora speed", Help: "100% is slow and calm", Kind: Range, Default: 100., Min: 0, Max: 400, Step: 10, Unit: "%", None: "Still", When: "night.saver=aurora"},
	{Key: "night.aurora.strength", Group: "night", Name: "Aurora intensity", Kind: Range, Default: 100., Min: 20, Max: 200, Step: 10, Unit: "%", When: "night.saver=aurora"},
	{Key: "night.stars.speed", Group: "night", Name: "Stars speed", Help: "100% is slow and calm", Kind: Range, Default: 100., Min: 0, Max: 400, Step: 10, Unit: "%", None: "Still", When: "night.saver=stars"},
	{Key: "night.stars.strength", Group: "night", Name: "Stars intensity", Kind: Range, Default: 100., Min: 20, Max: 200, Step: 10, Unit: "%", When: "night.saver=stars"},
	{Key: "lights.night", Group: "night", Name: "Brightness of the lights", Kind: Range, Default: 30., Min: 5, Max: 100, Step: 5, Unit: "%", Needs: "ring"},
	{Key: "night.volume", Group: "night", Name: "Never louder than", Help: "Alarms keep their own volume", Kind: Range, Default: 100., Min: 5, Max: 100, Step: 5, Unit: "%", Needs: "speaker"},
	{Key: "night.calls", Group: "night", Name: "No calls or announcements from other devices", Kind: Switch, Default: false, Needs: "mic&speaker"},
	{Key: "night.quiet", Group: "night", Name: "No clicks or chimes", Kind: Switch, Default: false, Needs: "speaker"},

	{Key: "home.style", Group: "home", Name: "Style", Help: "What the home screen shows, and where", Kind: Choice, Mine: "home", Default: "clock", HA: true, Needs: "screen",
		Options: opts("clock", "Clock", "big", "Big clock", "corner", "Clock in the corner", "events", "Clock and events", "weather", "Clock and weather",
			"all", "Clock, weather and events", "today", "Today's plan", "week", "The week")},
	{Key: "calendar.home", Group: "home", Name: "Next events", Help: "Today's and tomorrow's, from the calendars", Kind: Switch, Default: true, When: "calendar.of=*", Needs: "screen"},
	{Key: "clock.face", Group: "home", Name: "Clock face", Kind: Choice, Default: "big", HA: true, Needs: "screen",
		Options: opts("big", "Big numbers", "dial", "Dial", "words", "In words")},
	{Key: "clock.24", Group: "home", Name: "24-hour clock", Kind: Switch, Default: false, Needs: "screen"},
	{Key: "weather.on", Group: "home", Name: "Weather", Kind: Switch, Default: true, Needs: "screen"},
	{Key: "weather.of", Group: "home", Name: "Weather from", Help: "A weather entity in Home Assistant", Kind: Text, Default: "weather.forecast_home", When: "weather.on=true"},
	{Key: "home.page", Group: "home", Name: "Go back to", Kind: Choice, Default: "clock", Needs: "screen",
		Options: opts("clock", "The clock", "calendar", "The calendar", "room", "The room's first page", "stay", "Wherever it was")},
	{Key: "home.after", Group: "home", Name: "Go back after", Kind: Range, Default: 3., Min: 1, Max: 180, Step: 1, Stops: spans(1, 180), Unit: "min", When: "home.page=clock|calendar|room"},
	{Key: "cast.at", Group: "home", Name: "Room pages from", Help: "Where BRUH Cast is: address:port", Kind: Text, Default: "", Needs: "screen"},

	{Key: "calendar.of", Group: "calendar", Name: "Calendars", Help: "From Home Assistant", Kind: Many, Default: "", Open: true, Needs: "screen"},
	{Key: "calendar.page", Group: "calendar", Name: "Calendar page", Help: "One swipe away from the clock", Kind: Switch, Default: true, When: "calendar.of=*", Needs: "screen"},
	{Key: "calendar.view", Group: "calendar", Name: "Opens with", Kind: Choice, Default: "month", When: "calendar.page=true", Needs: "screen",
		Options: opts("month", "Month", "week", "Week", "next", "Coming up")},
	{Key: "calendar.starts", Group: "calendar", Name: "Weeks start on", Kind: Choice, Default: "sunday", When: "calendar.page=true", Needs: "screen",
		Options: opts("sunday", "Sunday", "monday", "Monday")},

	{Key: "gesture.top", Group: "gestures", Name: "Swipe down from the top", Kind: Choice, Default: "panel", Acts: true, Needs: "screen"},
	{Key: "gesture.bottom", Group: "gestures", Name: "Swipe up from the bottom", Kind: Choice, Default: "home", Acts: true, Needs: "screen"},
	{Key: "gesture.tap", Group: "gestures", Name: "Tap", Help: "On the clock or the screensaver", Kind: Choice, Default: "talk", Acts: true, Needs: "screen"},
	{Key: "gesture.double", Group: "gestures", Name: "Tap twice", Kind: Choice, Default: "saver", Acts: true, Needs: "screen"},
	{Key: "gesture.hold", Group: "gestures", Name: "Touch and hold", Help: "Anywhere but on a control, and on the screensaver too", Kind: Choice, Default: "talk", Acts: true, Needs: "screen"},
	{Key: "gesture.two.tap", Group: "gestures", Name: "Tap with two fingers", Kind: Choice, Default: "nothing", Acts: true, Needs: "screen"},
	{Key: "gesture.two", Group: "gestures", Name: "Two fingers up or down", Kind: Choice, Default: "bright", Needs: "screen", Options: slides},
	{Key: "gesture.two.up", Group: "gestures", Name: "Swipe two fingers up", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.two=swipe", Needs: "screen"},
	{Key: "gesture.two.down", Group: "gestures", Name: "Swipe two fingers down", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.two=swipe", Needs: "screen"},
	{Key: "gesture.two.across", Group: "gestures", Name: "Two fingers left or right", Kind: Choice, Default: "nothing", Needs: "screen", Options: slides},
	{Key: "gesture.two.left", Group: "gestures", Name: "Swipe two fingers left", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.two.across=swipe", Needs: "screen"},
	{Key: "gesture.two.right", Group: "gestures", Name: "Swipe two fingers right", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.two.across=swipe", Needs: "screen"},
	{Key: "gesture.three.tap", Group: "gestures", Name: "Tap with three fingers", Kind: Choice, Default: "nothing", Acts: true, Needs: "screen"},
	{Key: "gesture.three", Group: "gestures", Name: "Three fingers up or down", Kind: Choice, Default: "swipe", Needs: "screen", Options: slides},
	{Key: "gesture.three.up", Group: "gestures", Name: "Swipe three fingers up", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.three=swipe", Needs: "screen"},
	{Key: "gesture.three.down", Group: "gestures", Name: "Swipe three fingers down", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.three=swipe", Needs: "screen"},
	{Key: "gesture.three.across", Group: "gestures", Name: "Three fingers left or right", Kind: Choice, Default: "swipe", Needs: "screen", Options: slides},
	{Key: "gesture.three.left", Group: "gestures", Name: "Swipe three fingers left", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.three.across=swipe", Needs: "screen"},
	{Key: "gesture.three.right", Group: "gestures", Name: "Swipe three fingers right", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.three.across=swipe", Needs: "screen"},
	{Key: "gesture.four.tap", Group: "gestures", Name: "Tap with four fingers", Kind: Choice, Default: "nothing", Acts: true, Needs: "screen"},
	{Key: "gesture.four", Group: "gestures", Name: "Four fingers up or down", Kind: Choice, Default: "nothing", Needs: "screen", Options: slides},
	{Key: "gesture.four.up", Group: "gestures", Name: "Swipe four fingers up", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.four=swipe", Needs: "screen"},
	{Key: "gesture.four.down", Group: "gestures", Name: "Swipe four fingers down", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.four=swipe", Needs: "screen"},
	{Key: "gesture.four.across", Group: "gestures", Name: "Four fingers left or right", Kind: Choice, Default: "nothing", Needs: "screen", Options: slides},
	{Key: "gesture.four.left", Group: "gestures", Name: "Swipe four fingers left", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.four.across=swipe", Needs: "screen"},
	{Key: "gesture.four.right", Group: "gestures", Name: "Swipe four fingers right", Kind: Choice, Default: "nothing", Acts: true, When: "gesture.four.across=swipe", Needs: "screen"},
	{Key: "touch.step", Group: "gestures", Name: "Slider steps", Help: "Move your finger a little to the side for steps of 1%. A step you choose also holds for the volume and the brightness of the device", Kind: Choice, Default: "usual", Needs: "screen",
		Options: opts("usual", "Standard (10%)", "1", "Steps of 1%", "5", "Steps of 5%", "10", "Steps of 10%", "20", "Steps of 20%", "25", "Steps of 25%", "50", "Steps of 50%")},
	{Key: "gesture.pages", Group: "gestures", Name: "Swipe between pages", Kind: Switch, Default: true, Needs: "screen"},

	{Key: "motion.lift", Group: "buttons", Name: "When picked up", Kind: Choice, Default: "nothing", Acts: true, Needs: "motion", Uses: "motion"},
	{Key: "motion.down", Group: "buttons", Name: "When laid on its face", Kind: Choice, Default: "nothing", Acts: true, Needs: "motion", Uses: "motion"},

	{Key: "lights.on", Group: "lights", Name: "Lights", Help: "A closed microphone and an alarm always show", Kind: Switch, Default: true, HA: true, Needs: "ring"},
	{Key: "lights.bright", Group: "lights", Name: "Brightness", Kind: Range, Default: 70., Min: 10, Max: 100, Step: 5, Unit: "%", HA: true, Needs: "ring"},
	{Key: "lights.color", Group: "lights", Name: "Color", Kind: Color, Default: "green", HA: true, Needs: "ring", Options: lamps},
	{Key: "lights.speed", Group: "lights", Name: "Movement", Kind: Choice, Default: "normal", Needs: "ring",
		Options: opts("slow", "Slow", "normal", "Normal", "fast", "Fast")},
	{Key: "lights.listen", Group: "lights", Name: "Listening", Kind: Choice, Default: "gather", Needs: "ring", When: "lights.on=true",
		Options: opts("gather", "Gathers at the front", "voice", "Follows the voice", "breathe", "Breathes", "spin", "Runs round", "steady", "Steady")},
	{Key: "lights.listen_color", Group: "lights", Name: "Listening: color", Kind: Color, Default: "same", Needs: "ring", When: "lights.on=true", Options: alike},
	{Key: "lights.think", Group: "lights", Name: "Thinking", Kind: Choice, Default: "spin", Needs: "ring", When: "lights.on=true",
		Options: opts("spin", "Runs round", "wave", "Two waves", "sparkle", "Sparkles", "breathe", "Breathes", "steady", "Steady")},
	{Key: "lights.think_color", Group: "lights", Name: "Thinking: color", Kind: Color, Default: "same", Needs: "ring", When: "lights.on=true", Options: alike},
	{Key: "lights.reply", Group: "lights", Name: "Answering", Kind: Choice, Default: "voice", Needs: "ring", When: "lights.on=true",
		Options: opts("voice", "Follows the voice", "breathe", "Breathes", "wave", "Two waves", "steady", "Steady")},
	{Key: "lights.reply_color", Group: "lights", Name: "Answering: color", Kind: Color, Default: "same", Needs: "ring", When: "lights.on=true", Options: alike},
	{Key: "lights.ring", Group: "lights", Name: "Alarm or timer", Kind: Choice, Default: "pulse", Needs: "ring",
		Options: opts("pulse", "Pulses", "flash", "Flashes", "spin", "Runs round", "wave", "Two waves")},
	{Key: "lights.ring_color", Group: "lights", Name: "Alarm or timer: color", Kind: Color, Default: "same", Needs: "ring", Options: alike},
	{Key: "lights.mute", Group: "lights", Name: "Microphone off", Kind: Choice, Default: "all", Needs: "ring",
		Options: opts("all", "Every light", "front", "One light")},
	{Key: "lights.mute_color", Group: "lights", Name: "Microphone off: color", Kind: Color, Default: "red", Needs: "ring", Options: lamps},
	{Key: "lights.idle", Group: "lights", Name: "When nothing happens", Kind: Choice, Default: "off", Needs: "ring", When: "lights.on=true",
		Options: opts("off", "Off", "steady", "Glows", "breathe", "Breathes", "wave", "Two waves", "sparkle", "Sparkles", "rainbow", "All colors")},
	{Key: "lights.idle_color", Group: "lights", Name: "When nothing happens: color", Kind: Color, Default: "amber", Needs: "ring", When: "lights.idle=steady|breathe|wave|sparkle", Options: lamps},
	{Key: "lights.idle_bright", Group: "lights", Name: "When nothing happens: brightness", Kind: Range, Default: 30., Min: 5, Max: 100, Step: 5, Unit: "%", Needs: "ring", When: "lights.idle=steady|breathe|wave|sparkle|rainbow"},
	{Key: "lights.lost", Group: "lights", Name: "Show when Home Assistant is away", Kind: Switch, Default: true, Needs: "ring", When: "lights.on=true"},

	{Key: "voice.mute", Group: "voice", Name: "Microphone off", Kind: Switch, Default: false, HA: true, Needs: "mic"},
	{Key: "voice.word", Group: "voice", Name: "Wake word", Kind: Choice, Default: "hey_igor", Needs: "mic"},
	{Key: "voice.word2", Group: "voice", Name: "Second wake word", Kind: Choice, Default: "", Needs: "mic"},
	{Key: "voice.sense", Group: "voice", Name: "How easily it wakes", Kind: Choice, Default: "normal", HA: true, Needs: "mic",
		Options: opts("low", "Less easily", "normal", "Normal", "high", "More easily")},
	{Key: "voice.focus", Group: "voice", Name: "Turn towards who speaks", Help: "All microphones together", Kind: Switch, Default: true, Needs: "mics"},
	{Key: "voice.one", Group: "voice", Name: "Only the closest device answers", Help: "When several hear the wake word", Kind: Switch, Default: true, Needs: "mic"},
	{Key: "voice.follow", Group: "voice", Name: "Keep listening after a question", Kind: Switch, Default: true, Needs: "mic"},
	{Key: "voice.words", Group: "voice", Name: "Show what was said", Kind: Switch, Default: true, Needs: "mic&screen"},
	{Key: "voice.look", Group: "voice", Name: "Listening display", Kind: Choice, Default: "edge", Needs: "mic&screen",
		Options: opts("edge", "Glowing edge", "wave", "Waves", "orb", "Orb", "bars", "Bars")},
	{Key: "voice.stay", Group: "voice", Name: "Replies stay for", Kind: Range, Default: 5., Min: 1, Max: 30, Step: 1, Unit: "s", When: "voice.words=true"},

	{Key: "intercom.answer", Group: "intercom", Name: "When another device calls", Kind: Choice, Default: "ask", HA: true, Needs: "mic&speaker",
		Options: opts("ask", "Ring until somebody answers", "auto", "Answer by itself", "off", "Do not take calls")},
	{Key: "intercom.all", Group: "intercom", Name: "Play what is said to everyone", Kind: Switch, Default: true, HA: true, Needs: "mic&speaker"},
	{Key: "intercom.words", Group: "intercom", Name: "Start a call by voice", Help: "After the wake word: “call the kitchen” or “talk to everyone”", Kind: Switch, Default: true, Needs: "mic&speaker"},
	{Key: "intercom.stop", Group: "intercom", Name: "End a call by voice", Help: "Say “stop”, and nothing after it. No wake word is needed.", Kind: Switch, Default: true, Needs: "mic&speaker"},
	{Key: "intercom.to", Group: "intercom", Name: "A button for the intercom calls", Kind: Choice, Default: "everyone", Own: true, Needs: "mic&speaker"},

	{Key: "battery.show", Group: "battery", Name: "Battery on the home screen", Help: "How its level shows in the corner", Kind: Choice, Default: "both", HA: true, Needs: "battery&screen", Uses: "battery",
		Options: opts("both", "Icon and percent", "percent", "Percent", "icon", "Icon", "low", "Only when it runs low")},
	{Key: "battery.care", Group: "battery", Name: "Charge", Help: "A battery that stays plugged in lasts longer when it is not kept full", Kind: Choice, Default: "limit", HA: true, Needs: "rest",
		Options: opts("limit", "Up to a limit", "full", "Always full")},
	{Key: "battery.limit", Group: "battery", Name: "Stop at", Kind: Range, Default: 80., Min: 50, Max: 95, Step: 5, Unit: "%", HA: true, Needs: "rest", When: "battery.care=limit"},
	{Key: "battery.again", Group: "battery", Name: "Charge again below", Kind: Range, Default: 60., Min: 30, Max: 90, Step: 5, Unit: "%", Needs: "rest", When: "battery.care=limit"},
	{Key: "battery.once", Group: "battery", Name: "Fill it up once", Help: "Before you carry it around. Then the limit holds again.", Kind: Switch, Default: false, HA: true, Needs: "rest", When: "battery.care=limit"},
	{Key: "battery.warm", Group: "battery", Name: "Pause charging above", Help: "The device's own safety limits always hold", Kind: Range, Default: 38., Min: 30, Max: 45, Step: 1, Unit: "°C", Needs: "charge", Uses: "battery"},
	{Key: "battery.save", Group: "battery", Name: "Save power when unplugged and low", Help: "A darker screen below 20%", Kind: Switch, Default: true, Needs: "battery&screen", Uses: "battery"},

	{Key: "battery.plug", Group: "battery", Name: "This device charges as its own system decides", Help: "Neither Android nor iPadOS and iOS let an app stop the charging. If this device is always plugged in, a smart plug can hold the battery between two levels: Igor Hub sets that up.", Kind: Note, Default: "", Needs: "battery&guest"},

	{Key: "app.boot", Group: "app", Name: "Start after a restart", Kind: Switch, Default: true, Needs: "android"},
	{Key: "app.front", Group: "app", Name: "Stay in front", Help: "For a device on the wall that does nothing else", Kind: Switch, Default: false, HA: true, Needs: "android&screen"},
	{Key: "app.off", Group: "app", Name: "When the screen goes off", Kind: Choice, Default: "dark", Needs: "android&screen",
		Options: opts("dark", "Black, a touch wakes it", "off", "Off, its power button wakes it")},
	{Key: "app.guided", Group: "app", Name: "Guided Access keeps it in front", Help: "Turn it on in the device's own settings, under Accessibility. Then, with Igor open, press the top or side button three times. Igor only listens while it is in front.", Kind: Note, Default: "", Needs: "ios"},

	{Key: "bluetooth.lend", Group: "bluetooth", Name: "Bluetooth for Home Assistant", Help: "Home Assistant hears sensors near this device, and reaches devices through it", Kind: Switch, Default: true, Needs: "bluetooth"},
	{Key: "bluetooth.play", Group: "bluetooth", Name: "Play music from phones", Help: "Phones and computers can use this device as a speaker", Kind: Switch, Default: true, Needs: "phones&speaker"},
	{Key: "bluetooth.pair", Group: "bluetooth", Name: "Let a phone pair", Help: "Then choose this device in the phone's Bluetooth settings. It turns off by itself after three minutes.", Kind: Switch, Default: false, HA: true, Needs: "phones&speaker", When: "bluetooth.play=true"},
	{Key: "bluetooth.forget", Group: "bluetooth", Name: "Forget all phones", Help: "None of them can play here until it is paired again", Kind: Switch, Default: false, Needs: "phones&speaker", When: "bluetooth.play=true"},

	{Key: "camera.on", Group: "camera", Name: "Camera", Help: "Pictures for Home Assistant and this page, only while somebody looks", Kind: Switch, Default: false, HA: true, Needs: "camera"},
	{Key: "camera.which", Group: "camera", Name: "Which camera", Help: "The one Home Assistant and this page see", Kind: Choice, Default: "front", HA: true, Needs: "cameras", When: "camera.on=true",
		Options: opts("front", "Front", "back", "Back")},

	{Key: "sound.level", Group: "sound", Name: "Volume", Kind: Range, Default: 60., Min: 0, Max: 100, Step: 1, Unit: "%", Needs: "speaker"},
	{Key: "sound.buzz", Group: "sound", Name: "Touch vibration", Kind: Choice, Default: "medium", Needs: "buzzer",
		Options: opts("off", "Off", "light", "Light", "medium", "Medium", "strong", "Strong")},
	{Key: "sound.ring", Group: "sound", Name: "Alarm volume", Kind: Range, Default: 50., Min: 5, Max: 100, Step: 5, Unit: "%", HA: true, Needs: "speaker"},
	{Key: "sound.duck", Group: "sound", Name: "Music while talking", Kind: Range, Default: 15., Min: 0, Max: 100, Step: 5, Unit: "%", Needs: "speaker"},
	{Key: "music.assistant", Group: "sound", Name: "Play for Music Assistant", Help: "It finds this device by itself; allow it there once", Kind: Switch, Default: true, Needs: "speaker"},
	{Key: "music.delay", Group: "sound", Name: "Play later by", Help: "When other speakers of the group are behind this one", Kind: Range, Default: 0., Min: 0, Max: 500, Step: 5, Unit: "ms", Needs: "speaker", When: "music.assistant=true"},

	{Key: "sound.theme", Group: "sounds", Name: "Sound theme", Help: "One instrument for everything you hear", Kind: Choice, Default: "mechanical", Needs: "speaker", Sound: Theme, Options: Themes},
	{Key: "sound.click", Group: "sounds", Name: "Touch sounds", Kind: Switch, Default: true, Needs: "speaker&screen"},
	{Key: "sound.tap", Group: "sounds", Name: "When you press", Kind: Choice, Default: AsTheme, Needs: "speaker&screen", When: "sound.click=true", Sound: Press, Options: themed("sound.tap", taps),
		Was: map[string]string{"click": "clicky", "soft": "laptop", "wood": "thock", "drop": "tactile", "glass": "typewriter"}},
	{Key: "sound.let", Group: "sounds", Name: "When you let go", Kind: Choice, Default: "same", Needs: "speaker&screen", When: "sound.click=true", Sound: Release, Options: some(opts("same", "The same, coming up"), none, taps)},
	{Key: "sound.swipe", Group: "sounds", Name: "When you swipe", Kind: Choice, Default: "none", Needs: "speaker&screen", When: "sound.click=true", Sound: Swipe, Options: themed("sound.swipe", taps)},
	{Key: "sound.step", Group: "sounds", Name: "When the volume changes", Kind: Choice, Default: AsTheme, Needs: "speaker", Sound: Tone, Options: themed("sound.step", []Option{{Value: "tap", Name: "Like a touch", Needs: "screen"}}, chimes)},
	{Key: "voice.sound", Group: "sounds", Name: "Sound when it hears you", Kind: Switch, Default: true, HA: true, Needs: "mic"},
	{Key: "sound.heard", Group: "sounds", Name: "When it starts to listen", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", When: "voice.sound=true", Sound: Tone, Options: themed("sound.heard", chimes)},
	{Key: "sound.done", Group: "sounds", Name: "When it has heard you", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", When: "voice.sound=true", Sound: Tone, Options: themed("sound.done", chimes)},
	{Key: "sound.sorry", Group: "sounds", Name: "When something goes wrong", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Tone, Options: themed("sound.sorry", chimes)},
	{Key: "sound.timer", Group: "sounds", Name: "When a timer ends", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Loop, Options: themed("sound.timer", rings)},
	{Key: "sound.announce", Group: "sounds", Name: "Before an announcement", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Tone, Options: themed("sound.announce", opts("home", "Home Assistant’s own"), chimes)},
	{Key: "sound.call", Group: "sounds", Name: "When the intercom rings", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Loop, Options: themed("sound.call", rings)},
	{Key: "sound.open", Group: "sounds", Name: "When a call begins", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Tone, Options: themed("sound.open", chimes)},
	{Key: "sound.close", Group: "sounds", Name: "When a call ends", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Tone, Options: themed("sound.close", chimes)},
	{Key: "sound.mute", Group: "sounds", Name: "When the microphone turns off", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Tone, Options: themed("sound.mute", chimes)},
	{Key: "sound.unmute", Group: "sounds", Name: "When the microphone turns on", Kind: Choice, Default: AsTheme, Needs: "mic&speaker", Sound: Tone, Options: themed("sound.unmute", chimes)},
	{Key: "sound.note", Group: "sounds", Name: "When a message shows", Kind: Choice, Default: "none", Needs: "speaker&screen", Sound: Tone, Options: themed("sound.note", chimes)},
	{Key: "sound.battery", Group: "sounds", Name: "When the battery is low", Kind: Choice, Default: "none", Needs: "speaker&battery", Sound: Tone, Options: themed("sound.battery", chimes)},
	{Key: "sound.lost", Group: "sounds", Name: "When Home Assistant is gone", Kind: Choice, Default: "none", Needs: "speaker", Sound: Tone, Options: themed("sound.lost", chimes)},
	{Key: "sound.back", Group: "sounds", Name: "When Home Assistant is back", Kind: Choice, Default: "none", Needs: "speaker", Sound: Tone, Options: themed("sound.back", chimes)},
	{Key: "sound.start", Group: "sounds", Name: "When it starts", Kind: Choice, Default: "igor", Needs: "speaker", Sound: Tone, Options: append(opts("igor", "Igor"), themed("sound.start", chimes)...)},

	{Key: "device.name", Group: "about", Name: "Name", Kind: Text, Default: "Igor", Own: true},
	{Key: "device.room", Group: "about", Name: "Room", Kind: Text, Default: "", Own: true},
	{Key: "device.home", Group: "about", Name: "Home Assistant's address", Help: "Only if it does not find this device by itself", Kind: Text, Default: "", Own: true, Needs: "app"},
}
