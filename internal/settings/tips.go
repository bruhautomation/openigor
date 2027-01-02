package settings

import "strings"

// tips explain each setting in a sentence or two: what it does, and what its choices mean. The page of
// the settings and the screen itself show them behind the small i beside a name.
var tips = map[string]string{
	"saver.on":        "Shows something calm while nobody uses the screen. Off keeps the last page on.",
	"saver.kind":      "What the screensaver shows. Aurora and Stars move slowly. A mix takes turns between those you choose. Nothing turns the screen off.",
	"saver.mix":       "Which ones take turns.",
	"saver.mix_every": "How long each one of the mix shows before the next.",
	"saver.after":     "How long nobody has to touch the screen before the screensaver starts.",
	"saver.bright":    "How bright the screensaver is, as a part of the screen's normal brightness. 100% is just as bright.",
	"aurora.speed":    "How fast the northern lights move. Still keeps them where they are.",
	"aurora.strength": "How bright the northern lights are. The time and the weather on top stay as they are.",
	"stars.speed":     "How fast the stars come towards you. Still leaves them where they are, and they only twinkle.",
	"stars.strength":  "How many stars there are, and how bright they shine.",
	"saver.info":      "What is written over the photos, the aurora or the stars.",
	"saver.event":     "The next thing in the chosen calendars, today's or tomorrow's. Off keeps your plans from everybody who passes by.",
	"saver.info_at":   "Which corner the time and weather are in. Moving around keeps them from burning into the screen.",
	"photos.every":    "How long each photo stays.",
	"photos.order":    "Shuffled shows them at random. In order goes by file name.",
	"photos.only":     "Those that match the screen are landscape photos while the screen is wide, and portrait photos while it is upright.",
	"photos.fit":      "Smart fills the screen unless more than about a third of the photo would be cut off. Whole photo cuts nothing, and puts a blur of the photo around it.",
	"photos.pair":     "Two upright photos side by side on a wide screen, or two wide ones above each other on an upright screen. When they fit does it for photos that would leave much of the screen empty.",
	"photos.change":   "How one photo gives way to the next.",
	"photos.move":     "Photos that fill the screen drift slowly while they show.",
	"photos.from":     "The folder under Media in Home Assistant that the photos come from. The device has to be signed in to Home Assistant for this.",
	"clock.saver":     "How the clock looks when it is the screensaver. The one on the home screen is set on the Home screen page.",
	"near.wake":       "What a hand in front of the screen does while it rests. The sensor sits beside the light sensor. Home Assistant gets it too, as Something close, for automations.",
	"near.how":        "How much the sensor has to notice. From further away reacts first, and may also react to somebody walking past.",
	"near.off":        "Off leaves a dark screen dark. Then it only ends the screensaver.",
	"near.night":      "Off leaves the screen alone while night mode is on.",
	"saver.off_after": "Turns the screen fully off once the screensaver has shown for this long. A touch wakes it.",

	"bright.auto":  "Uses the light sensor: full brightness in a lit room, less as it gets dark. Off keeps the brightness fixed.",
	"bright.level": "How bright the screen is. When it follows the room's light, this is the brightest it gets.",
	"bright.least": "The darkest the screen gets when the room is dark. Raise it if you cannot read the screen in the evening.",
	"look.color":   "The color of buttons, marks and everything that is on. The last circle lets you choose any color.",
	"look.theme":   "Colors somebody made, for everything Igor draws itself: yours, or one from Igor's gallery. Panels keep their own.",
	"look.ground":  "What is behind everything. Black is darker than Dark, and Light is best in bright rooms.",
	"look.size":    "How large text, buttons and pictures are. Smaller leaves more room around them, and lists show more at once.",
	"look.turn":    "Automatic turns the picture when the device is turned. Landscape keeps it wide and Portrait keeps it upright, however the device is held. The upside down ones are for a device mounted with its top at the bottom.",

	"night.by":              "What starts and ends night mode: a time, the sun where you live, or how dark the room is. Only by hand leaves it to you, and to the Night mode switch in Home Assistant.",
	"night.dark":            "When the room's light is at this or less, night mode starts. At 0 it takes complete darkness. It ends when it is clearly brighter again. The bar above shows the light in the room now.",
	"night.dark.for":        "How long the room has to stay dark before night mode turns on.",
	"night.light.for":       "How long the room has to stay bright before night mode turns off.",
	"night.from":            "When night mode starts each evening.",
	"night.to":              "When night mode ends each morning.",
	"night.bright":          "The brightest the screen gets at night.",
	"night.red":             "Turns the screen's colors to warm red and amber at night, which is easier on eyes in the dark.",
	"night.saver":           "What the screen shows at night while nobody uses it.",
	"night.aurora.speed":    "How fast the northern lights move at night. By day they have their own speed, on the Screensaver page.",
	"night.aurora.strength": "How bright the northern lights are at night.",
	"night.stars.speed":     "How fast the stars come towards you at night. By day they have their own speed, on the Screensaver page.",
	"night.stars.strength":  "How many stars there are at night, and how bright they shine.",
	"lights.night":          "The brightest the ring of lights gets at night.",
	"night.volume":          "The loudest replies and music get at night.",
	"night.calls":           "At night this device takes no calls, and stays silent when somebody talks to everyone.",
	"night.quiet":           "Turns off the clicks of the screen and the sound it makes when it hears you, at night only.",

	"home.style":      "How the home screen is laid out. The styles with a list of events take them from the calendars chosen under Calendar, and those with a forecast need the weather below. Timers and music show up in all of them.",
	"clock.face":      "How the clock looks on the home screen. Today's plan and The week have a small clock of their own.",
	"clock.24":        "Writes 18:30 in place of 6:30.",
	"weather.on":      "Shows the weather on the home screen, and the forecast when you touch it.",
	"calendar.of":     "Which of Home Assistant's calendars this screen shows. The device has to be signed in to Home Assistant for this. Each keeps the color it has in Home Assistant.",
	"calendar.page":   "A page with the month, the week or what comes up. Swipe to it from the clock. Without it, touching the date still opens the calendar.",
	"calendar.view":   "What the calendar page starts with. The buttons on the page switch between them at any time.",
	"calendar.starts": "The first day of a week on the calendar page.",
	"calendar.home":   "Shows what is next on the home screen, in the styles that have no list of events of their own. Timers and music go first. Touch an event, or the date, to open the calendar.",
	"weather.of":      "Which weather in Home Assistant to show. Its name there starts with weather.",
	"home.page":       "Where the screen returns to by itself after somebody has used it.",
	"home.after":      "How long nobody has to touch the screen before it goes back.",
	"cast.at":         "Only for room pages that still come from the BRUH Cast app. Leave it empty to use the panels made here.",

	"gesture.top":          "What happens when you swipe down from the top edge.",
	"gesture.bottom":       "What happens when you swipe up from the bottom edge.",
	"gesture.two.tap":      "What happens when you tap with two fingers at once, anywhere on a page or on the screensaver.",
	"gesture.two":          "A slide sets the volume or the brightness while two fingers move up and down. A swipe does one thing for up and another for down.",
	"gesture.two.across":   "A slide sets the volume or the brightness while two fingers move left and right. A swipe does one thing for left and another for right.",
	"gesture.two.up":       "What happens when you swipe up with two fingers, anywhere on a page or on the screensaver.",
	"gesture.two.down":     "What happens when you swipe down with two fingers, anywhere on a page or on the screensaver.",
	"gesture.two.left":     "What happens when you swipe left with two fingers, anywhere on a page or on the screensaver.",
	"gesture.two.right":    "What happens when you swipe right with two fingers, anywhere on a page or on the screensaver.",
	"gesture.three.tap":    "What happens when you tap with three fingers at once, anywhere on a page or on the screensaver.",
	"gesture.three":        "A slide sets the volume or the brightness while three fingers move up and down. A swipe does one thing for up and another for down.",
	"gesture.three.across": "A slide sets the volume or the brightness while three fingers move left and right. A swipe does one thing for left and another for right.",
	"gesture.three.up":     "What happens when you swipe up with three fingers, anywhere on a page or on the screensaver.",
	"gesture.three.down":   "What happens when you swipe down with three fingers, anywhere on a page or on the screensaver.",
	"gesture.three.left":   "What happens when you swipe left with three fingers, anywhere on a page or on the screensaver.",
	"gesture.three.right":  "What happens when you swipe right with three fingers, anywhere on a page or on the screensaver.",
	"gesture.four.tap":     "What happens when you tap with four or more fingers at once, anywhere on a page or on the screensaver.",
	"gesture.four":         "A slide sets the volume or the brightness while four or more fingers move up and down. A swipe does one thing for up and another for down.",
	"gesture.four.across":  "A slide sets the volume or the brightness while four or more fingers move left and right. A swipe does one thing for left and another for right.",
	"gesture.four.up":      "What happens when you swipe up with four or more fingers, anywhere on a page or on the screensaver.",
	"gesture.four.down":    "What happens when you swipe down with four or more fingers, anywhere on a page or on the screensaver.",
	"gesture.four.left":    "What happens when you swipe left with four or more fingers, anywhere on a page or on the screensaver.",
	"gesture.four.right":   "What happens when you swipe right with four or more fingers, anywhere on a page or on the screensaver.",
	"gesture.tap":          "What happens when you tap the clock, or the screensaver, which wakes the screen too. A screen that is off only turns on. On a page with controls, a tap beside them does nothing, and a tap on the screensaver above it only wakes the screen.",
	"gesture.double":       "What happens when you tap twice on an empty place, or on the screensaver.",
	"gesture.hold":         "What happens when you press and keep your finger down. Not on a button or slider.",
	"touch.step":           "How far a slider or knob moves at a time. For steps of 1%, move your finger a little to the side while you slide, or off the rim of a knob. Standard is 10% on panels, and leaves the volume and the brightness of the device as they are.",
	"gesture.pages":        "Swipe left and right between the clock, the room page and the pages beside them. The room page's own pages change with the buttons at its bottom.",

	"motion.lift": "What happens when somebody picks the device up.",
	"motion.down": "What happens when the device is laid with its screen down.",

	"bluetooth.lend":   "Makes this device a Bluetooth proxy. Thermometers, plant sensors, locks and the like that are near it show up in Home Assistant, as if Home Assistant stood here itself.",
	"bluetooth.play":   "A paired phone finds this device among its speakers. The phone's volume buttons work here, and the song shows on the screen. Off lets no phone in.",
	"bluetooth.pair":   "Only while this is on can a new phone find this device. One phone is let in at a time, then it turns off.",
	"bluetooth.forget": "For when you give the device away, or no longer know who is paired. It turns off again once that is done.",
	"camera.on":        "Lets Home Assistant and the Igor page ask for pictures. It is on only while somebody looks, and a small camera shows on the screen then. Turning the microphone off turns the camera off too.",
	"camera.which":     "Front looks at whoever stands before the screen, Back at what is behind the device. Only the chosen one is ever on.",

	"lights.on":           "Lets the ring show what the device does. When off, it still lights for a closed microphone and for alarms.",
	"lights.bright":       "How bright the ring is when it shows something.",
	"lights.color":        "The ring's color, wherever a color below says The same.",
	"lights.speed":        "How fast the ring's patterns move.",
	"lights.listen":       "What the ring does while it listens to you.",
	"lights.listen_color": "The color while it listens.",
	"lights.think":        "What the ring does while Home Assistant works out the answer.",
	"lights.think_color":  "The color while it thinks.",
	"lights.reply":        "What the ring does while it speaks.",
	"lights.reply_color":  "The color while it answers.",
	"lights.ring":         "What the ring does when an alarm or a timer goes off.",
	"lights.ring_color":   "The color for alarms and timers.",
	"lights.mute":         "How the ring shows that the microphone is off.",
	"lights.mute_color":   "The color while the microphone is off.",
	"lights.idle":         "What the ring shows the rest of the time, like a small lamp. Home Assistant can change this too.",
	"lights.idle_color":   "The color the rest of the time.",
	"lights.idle_bright":  "How bright the ring is the rest of the time.",
	"lights.lost":         "The ring gives a sign when the device cannot reach Home Assistant.",

	"voice.mute":   "Stops the device from listening, for wake words and everything else, until you turn this off.",
	"voice.word":   "What you say to get its attention.",
	"voice.word2":  "Another one that works as well.",
	"voice.sense":  "More easily hears you from further away, but wakes by mistake more often. Less easily is for rooms with a television.",
	"voice.focus":  "Its microphones work together to hear whoever speaks to it, and less of a television or a fan. While it makes sound itself, they only listen side by side.",
	"voice.one":    "When several devices hear you, they agree on the one that heard you best, and only that one answers.",
	"voice.sound":  "Plays a short sound when it starts to listen, and another when it has heard you.",
	"voice.follow": "When the assistant asks you something, you can answer without the wake word.",
	"voice.words":  "Writes what you said, and the answer, on the screen.",
	"voice.look":   "What the screen shows while it listens, thinks and answers, and during intercom calls. All of them move with the voice.",
	"voice.stay":   "How long an answer stays on the screen after it was spoken.",

	"intercom.answer": "Ringing waits for somebody to accept. Answering by itself opens the call at once, so whoever calls can hear the room.",
	"intercom.all":    "Lets this device play what somebody says to every device.",
	"intercom.words":  "Lets you start a call from this device by asking for it.",
	"intercom.stop":   "“Stop” hangs up, ends what you say to everyone, or turns a call away. Within a sentence, such as “stop running”, it does not count.",
	"intercom.to":     "Which device is called when you press a button, or swipe, that is set to Intercom.",

	"battery.show":  "Shows how full the battery is, next to the signs for the microphone and Wi-Fi.",
	"battery.care":  "Up to a limit is easier on a battery that is always plugged in. Always full suits a device you carry around.",
	"battery.limit": "Charging stops when the battery reaches this.",
	"battery.again": "Charging starts again when the battery falls to this.",
	"battery.once":  "Charges to 100% one time.",
	"battery.warm":  "Charging pauses while the battery is warmer than this. Heat ages a battery faster than anything else.",
	"battery.plug":  "A battery that is always full and warm ages fast and can swell. Some devices have a charge limit in their own settings; use that if this one has it.",
	"app.boot":      "Opens by itself when the device has started. Android asks for one permission for that, which the app shows on its first page.",
	"app.front":     "Home and the other apps are out of reach until this is turned off. Android may ask on the device first. The app's page in the documentation says how to make it complete.",
	"app.guided":    "The orange dot in the corner is the system's own sign that an app listens. It cannot be turned off. After a restart of the device, open Igor and turn Guided Access on again.",
	"app.off":       "Black keeps the panel on without light, so that a touch works. Off saves more, but then only the power button, a wake word or Home Assistant wakes it.",
	"battery.save":  "Makes the screen half as bright when the battery is below 20% and nothing charges it.",

	"sound.level":     "How loud replies and music are. The volume buttons change the same.",
	"sound.click":     "A quiet sound when you touch something on the screen. A slider is heard as you take hold of it and let go. The home page is silent: what you touch there lights up.",
	"sound.theme":     "Sets all sounds that follow it, so that they belong together: touches, listening, timers and the intercom. Below, each one can still be another.",
	"sound.tap":       "What a button on the screen sounds like when you press it. A swipe that begins on one makes no sound.",
	"sound.swipe":     "Turning a page, going back, and gestures with one or more fingers. Silent unless you choose a sound.",
	"sound.let":       "What it sounds like as your finger comes up again.",
	"sound.step":      "Lets you hear how loud it is now.",
	"sound.heard":     "Plays after the wake word, or when you press a button to talk.",
	"sound.done":      "Plays when you have finished speaking and it works out the answer.",
	"sound.sorry":     "Plays when it could not answer, or a call did not begin.",
	"sound.timer":     "Repeats until you stop it. How loud it is has a setting of its own: Alarm volume.",
	"sound.announce":  "Plays before Home Assistant says something by itself, where it asks for a sound at all.",
	"sound.call":      "Repeats while another device calls, until somebody answers.",
	"sound.open":      "Says that the others hear you now.",
	"sound.close":     "Says that nobody hears you any more.",
	"sound.mute":      "Plays when the microphone goes off, however that came about.",
	"sound.unmute":    "Plays when the microphone is on again.",
	"sound.note":      "Plays when Home Assistant shows a message on the screen.",
	"sound.battery":   "Plays once when the battery falls below 20% and nothing charges it.",
	"sound.lost":      "Plays when the device has not reached Home Assistant for half a minute.",
	"sound.back":      "Plays when it reaches Home Assistant again after that.",
	"sound.start":     "Plays when the device has started. In night mode it starts without a sound.",
	"sound.buzz":      "How strongly the device shakes when you touch something.",
	"sound.ring":      "How loud alarms and timers are, whatever the volume is.",
	"sound.duck":      "How loud music stays while you talk and it answers. 0% makes it silent, and 100% changes nothing.",
	"music.assistant": "Makes the device a player in Music Assistant, which can play the same music in several rooms at once.",
	"music.delay":     "Makes this device play a little later. Use it when you hear an echo between rooms and this one is first.",

	"device.name": "What the device is called here, in Home Assistant, and when you call it by voice.",
	"device.home": "For example 192.168.1.20. The Igor app has to run in Home Assistant.",
	"device.room": "The room the device is in. Home Assistant uses it to know which lights you mean.",
}

// Tip explains a setting.
func (d Def) Tip() string {
	if t := tips[d.Key]; t != "" {
		return t
	}
	if b, ok := strings.CutPrefix(d.Key, "button."); ok {
		b, how, _ := strings.Cut(b, ".")
		is := "the " + strings.ToLower(ButtonName(b)) + " button"
		switch how {
		case "press":
			return "What happens when you press " + is + " once."
		case "double":
			return "What happens when you press " + is + " twice, quickly. With Nothing here, a single press works faster."
		case "hold":
			return "What happens when you keep " + is + " pressed. Repeat does what a press does, again and again."
		case "saver.press":
			return "What a press does while the screensaver shows. Photos can be turned this way."
		case "saver.hold":
			return "What keeping it pressed does while the screensaver shows."
		}
	}
	return ""
}
