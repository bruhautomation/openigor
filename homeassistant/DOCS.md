# Igor Hub

A page in the side bar for all your Igor devices.

## Adding a device

1. Put Igor on the device: plug it into your computer, open [Claude Code](https://claude.com/claude-code) and say *"Clone
   https://github.com/bruhautomation/igor and install Igor on the device I plugged in."* Or run its
   [installer](https://github.com/bruhautomation/igor#install) yourself.
2. Open **Igor Hub** in the side bar. The device shows up under **New on your network**.
3. Choose its room and select **Add**. That is all: Home Assistant gives it an encryption key of its own, and photos, calendars and the
   weather come to its screen through Igor Hub. Nobody types a key or signs a device in.

### In another house, or on another Wi-Fi

A device that does not find a network it knows opens one of its own after three minutes. A new one does so at once.

**On a touch screen**, choose your Wi-Fi from the list and type its password. **Another network** is for one that hides its name.

**Without one**, or if you would rather use your phone:

1. On your phone, open the Wi-Fi settings and join the network with the device's name, such as **Echo Dot 4F2A**. It has no password. A
   screen shows a code to scan instead.
2. A page opens by itself. If not, open `http://192.168.4.1`.
3. Choose your Wi-Fi, type its password, and select **Connect**. The device's own network goes away as it joins yours.

If the password was wrong, the list comes back and says so.

Then add the device to that house's Home Assistant. The networks it knew before are kept, so it also works again where it came from.

If your router is off for a while, nothing opens: that happens only after a start. A Voice Preview Edition is the exception: it opens its
network whenever it has been without one for three minutes, joins yours again by itself, and its page looks different.

### Factory reset

This erases everything on the device: its name, settings, networks and its link to Home Assistant. Igor itself stays.

- **By hand:** hold both volume buttons for twelve seconds. After two seconds the screen or the ring counts down. Let go to stop. On a
  device with one button, hold that one: 25 seconds on most, 15 on a Voice Preview Edition.
- **On its screen:** Settings, About, **Factory reset**, touched twice.
- **In a browser:** open the device's own address, **About**, **Factory reset**.

It starts again and opens a network of its own. In Home Assistant, remove the old entry under Settings, Devices & services.

### Adding one again

Remove a device from Home Assistant, or move to a new Home Assistant, and it shows up under **New on your network** again. Select
**Add** as before. If Home Assistant does not know its key any more, the device lets go of it and gets a new one:

- One Igor Hub has known before does that by itself.
- One with a screen asks for the **access code** on its screen, under **Settings**, **About**.
- One without a screen asks you to **hold any button on it for 5 seconds**. Its lights show that it waits.

Its settings stay. You can also start from the device: **Forget Home Assistant** on its screen under **Settings**, **About**, or on
its own web page.

**Encryption key** under **About** shows the key of a device, should you want a copy. Igor Hub does not need it.

Two devices look the same? Under **About**, select **Show which one it is**, and that one lights up.

## Changing settings

The list of devices can be sorted by room, name, model or status, which puts those that need attention first. Your browser
remembers it. Choose one device, several, or all of them. Everything you change is collected first and sent when you select
**Apply**.

- **Search** at the top finds a setting by its name or by what it does, and you change it right in the results. It finds devices,
  panels and wake words too. **/** starts it, **Esc** closes it.
- The small **i** beside a setting says what it does.
- Settings are in sections: those that all the chosen devices have, then those only some have, such as devices with a
  screen or with a light ring.
- **Mixed** means that the devices differ. What you do not touch stays different. The small button beside a setting opens
  it for each device by itself.
- **House settings**, at the top of the list, are how every device should be set. They begin with Igor's defaults, and you change them on
  the same pages as a device. That is saved at once and changes no device. The small house beside a setting there says that it is the same for all of them; select it
  to let each device have its own. Names and rooms are never house settings, and the volume, the microphone, the camera and where things come from only are
  when you make them so.
- **A device that differs** says so in the list, such as **1 setting differs**. Select that to see which, and what it would become. **Use house
  settings** sets it at once, and **Undo** at the bottom takes it back.
- **Compare devices**, below the list, shows where a device is set differently from another one, or from most of them, and takes over what you
  leave ticked. That is the quick way to bring a new device into line. Names and rooms are left alone, and what depends on the
  place, such as the volume or a microphone that is off, is not ticked beforehand.

The preview shows screensavers, clocks, night and the light ring as they will look. Select it for full size.

**About** has each device's name and room, which change in Home Assistant too, its versions, and updates.

## Home screen

**Style** under **Home screen** chooses what a device with a screen shows when nothing else is going on: Clock, Big clock, Clock in the
corner, Clock and events, Clock and weather, Clock, weather and events, Today's plan, or The week. The weather is the one the device
gets from Home Assistant, the events are from the calendars below, and timers and music show up in every style. Touch the date to open
the calendar, and the weather for the forecast.

### Your own home screen, screensaver and colors

Faces and themes from the [gallery](https://github.com/bruhautomation/igor/tree/main/gallery), or ones an AI agent makes for you, are brought to a device over
your network. Then they are at the end of the list under **Style**, under **Show** in **Screensaver**, and as **Theme** under **Display**. A face that
cannot be drawn is left out, and Igor shows its own. Home Assistant's own list of choices learns of a new one when the device starts the next time.

## Calendars

Choose Home Assistant's calendars under **Home screen**, **Calendar**, for the screens that should show them. Each keeps its color from Home
Assistant. They have a page of their own beside the clock, with the month, the week, and what is coming up; tap a day to see it.
**Next events** under **Home screen** puts the next ones on the home screen, in the styles without a list of their own. Under **Screensaver**, they can be the screensaver, or
the next event a line on another one. They come through Igor Hub. The device looks for changes
every few minutes, and does not change events.

## Gestures

Swipe left and right between the clock, the room page and the pages beside them. The buttons at the bottom of the room page
change its own pages, and a swipe back from any of them leads to the clock.

Under **Buttons and gestures** you choose what taps with one to four fingers, a finger that stays, and swipes do. It is the same on the
clock, on the screensaver and at night. On a screen that rests, a touch wakes it too and presses nothing that is below; when
the screen was off, one tap only turns it on.

Two, three and four fingers can also slide: choose **Slide: volume** or **Slide: brightness** for up and down, or for left and
right, and the value follows your fingers. About the whole screen is all of it. With **Swipe: an action each way**, two more
settings say what each direction does.

## Sliders

Sliders go in steps of 10%. For an exact value, keep sliding and move your finger a little to the side: the slider lights up and says
**1% steps**, and goes more slowly than your finger. Move back over the slider for big steps again. On a knob, move your finger off the rim.

**Slider steps**, under **Buttons and gestures**, sets the size of the big steps for a screen. A size you choose also holds for the screen's own
volume and brightness. In the panel editor, **Steps** does the same for one slider, dial, blind, player or volume button.

## Wi-Fi

**Wi-Fi and Bluetooth** shows the network each device is in and how strong it is there. **Choose another network** lists those in reach,
and **Restart the Wi-Fi** leaves the network and joins it again. Both are also on the screen of a device with touch, under **Settings**,
and on its own web page.

If the new network does not work, such as with a wrong password, the device goes back to the one it was in and says why. A network that
Home Assistant does not reach also takes the device out of this list.

Where several access points share a name, a device looks for the strongest by itself, and moves when another is clearly better.

## Sensors

**Sensors** shows what each device measures right now: light, how it is held, battery, temperatures inside it, sound, and
Wi-Fi. Under each sensor are the settings that use it.

## Night mode

Each device has a **Night mode** switch in Home Assistant, for automations and for you; the quick panel on a screen has the same.
Night mode also starts by itself: at set times, at sunset, or when the room is dark. With **Only by hand** it never does, and a
restart leaves it as it was.

For a dark room, **Dark means at most** is
the light, in lux, up to which the room counts as dark. 0 is no light at all. How long it has to stay dark, and then bright again,
are two settings of their own. It ends when it is clearly brighter than that; the page says from how much. The
**Night** page shows the light in the room now, on a bar with the dark part marked, and says what changes at night.

## Voice

A device can listen for two wake words. Each has a **voice agent** of its own: one of the assistants you made in Home
Assistant under Settings, Voice assistants. With *"Hey Igor"* for one and *"Hey Jarvis"* for the other, each can answer with a
voice and a character of its own.

**Listening display** is what a screen shows while it listens, thinks and answers.

## Sounds

**Sound theme** sets everything at once: Mechanical, Felt piano, Wood, Kalimba, Chimes or Soft. A theme is one instrument: one press sound
that every button has, and the short tunes that belong to it. The triangle plays a little of it.

Below it is a line for each moment in which a device makes a sound, such as a press, a start, a timer that ends, or the intercom. Each follows
the theme until you choose something else. Select its name to hear the others and choose one. The line under the theme brings back those
that do not follow it.

A slider is heard as you take hold of it and as you let go. The home page is silent: what you touch lights up. **Play on** plays the sounds
on a device instead of in your browser, which tells you best how they will sound.

**Add your own sound** takes any file your browser can play, such as an MP3 or a WAV, up to 30 seconds. It is made as loud as the
others, silence at its ends is cut off, and every device gets it. Then you can choose it for any moment. Your sounds stay in Igor Hub and
on your devices.

## Wake words

Under **Wake words** you make one of your own. Write the phrase, select **Record** and choose a device: it chimes, shows the
phrase, and records you saying it. Twenty recordings by everybody who will use it, from near and far, are a good start.
**Train** then hands them to a PC in your house, and the finished wake word goes to every device by itself. Choose it under
**Settings**, **Voice and intercom**. [What the PC needs, and how long it takes](https://github.com/bruhautomation/igor/blob/main/docs/WAKE-WORDS.md).

The recordings are kept in Igor Hub, so they are part of Home Assistant's backups. **Delete** removes a wake word and its
recordings, and takes it off the devices.

## Panels

A panel is the pages a screen shows for a room. Open **Panels** at the top.

1. **New panel**, choose a room, and start with what is in it.
2. Drag things where you want them, and pull a corner to resize. They snap to each other. Hold Alt to place freely.
3. Add more under **Add from your home**: search for a light, a scene, a camera, and select it.
4. Select a part to change what a tap does, its name, its color, or when it shows.
5. **Save**, and choose the screens. They change within seconds.

**Upright** makes a second version of a page for a screen that hangs upright. Without one, the wide page is used.
**Edit as text** shows the whole layout, for what the editor has no button for, and to paste one from BRUH Cast.

A thing can only be worked from a panel in the ways the panel offers. New panels leave out locks and alarms: add them
yourself, where you want them.

## Intercom

The **Intercom** page of the settings says how each device starts a call, and lets you give it to a button or a swipe.
By voice it is *"Hey Igor, call the kitchen"* or *"Hey Igor, talk to everyone"*.

To end it, say *"stop"*. It needs no wake word, and it also ends what you say to everyone, or turns away a call that rings. Say nothing for a
moment after it: in *"stop running"* it does not count. A press on the device or **Hang up** on the screen does the same. In a loud room, use
those. **End a call by voice** turns it off.

Sound goes straight from device to
device, encrypted. Wait for the tone before you speak. A voice arrives about as loud as a reply, from near and from across the room; the volume of the
device that plays it sets the rest. Devices take turns, so that they do not hear themselves, and get quieter when they stand in the same room.

## Music

With Music Assistant, each device shows up there as a player by itself, and keeps time with the other players of a
group. If Music Assistant asks, allow it once. Whatever Music Assistant can play or receive reaches the devices this
way. If a device is behind or ahead of other speakers, set **Play later
by** on the **Volume** page, or turn the player off there.

## Bluetooth

A device with Bluetooth is a **Bluetooth proxy** for Home Assistant: thermometers, plant sensors, locks and the like that are near
it show up in Home Assistant under **Settings > Devices & services**. There is nothing to set up. To stop it, turn off **Bluetooth for
Home Assistant** on the **Bluetooth** page. The Voice Preview Edition is not one: it needs its memory for speaking.

**To play music from a phone**, turn on **Let a phone pair** on the same page, then choose the device in the phone's Bluetooth settings.
The phone's volume buttons work here. New phones find the device only while the switch is on, for three minutes at most. **Forget all
phones** removes those that are paired.

## Power

On a device's screen, **Settings**, **Power** has **Restart**, and on tablets **Power off** and the battery's level. Both ask once more before they
do it. They are on the device's own web page too, and **Restart or power off** can be given to a button or a swipe.

Unplug a tablet before you power it off: on the cable, it starts again by itself. To start it, hold its power button.

**Battery on the home screen** chooses what the corner shows: an icon, the percentage, both, or only when it runs low.

### Batteries

A tablet on the wall is always plugged in, and a battery that is kept full ages fast. Charging pauses while the battery is warm. On a device
that can run from the cable meanwhile, you also set where charging stops and starts again. The Vizio remote cannot, so its charger holds the
battery at about 80% instead. The device's own safety limits always hold, whatever is set here, and a battery that is low is always charged.

## Updates

Igor comes in pieces with a name each:

- **Igor Hub**: this app. It looks after the devices and brings them updates.
- **Igor**: what you see and talk to on a device.
- **Igor OS**: the system under Igor. It starts the device, joins the Wi-Fi and runs Igor. There is one for each model, and it changes seldom.
- **Igor for Android** and **Igor for iPad and iPhone**: Igor as an app, on a device that keeps its own system. They are updated as apps.

Igor Hub, Igor and the apps are released together and share one number, such as 0.9.20. Igor OS has a number of its own, such as 1, which goes up only when
Igor OS changes. One from before that has a number like 0.9.3. [What's what](https://github.com/bruhautomation/igor/blob/main/docs/WHATS-WHAT.md) has it all in one picture.

**About** shows both numbers of a device, and beside each whether it is **Up to date**, **Update ready**, or **Update needed**. The last one means that there is a newer
Igor OS which Igor Hub does not have for this model yet. Igor still works and gets its own updates; only what needs the newer Igor OS is missing, such as
choosing another Wi-Fi network. A Voice Preview Edition has one number, because there the two are one piece.

When something is new for a device, the list says so: select **Update** or **Update all**, or use Home Assistant's update page.
That brings everything the device needs. Most updates take seconds; one of Igor OS restarts the device. A device tries what is new, and goes back to
what it had by itself when that does not start properly. After a version of Igor Hub that changed nothing on the devices, there is nothing to update.

**The version beside the name** at the top of the page opens **What's new**: the versions of Igor Hub and of every device, and what changed in each piece.

The Vizio remote gets a new system only from who built it, because the maker's own files are in it. Who builds Igor themselves signs one and
sends it with **Install a file you built**, under **About**.

An Android tablet or phone, or an iPad or iPhone, with one of the Igor apps decides about its charging by itself, and no app can change that. For
those, the page offers a **smart plug** instead: choose the plug the charger is in and two levels, and it makes an automation
in Home Assistant that turns the plug on below the one and off above the other. If the device says nothing for ten
minutes, the plug is turned on. You find the automation in Home Assistant's own list, and **Remove** takes it away.

## brAIn

With brAIn installed as well, you can ask it to change settings, rooms and panels. It uses a key Igor Hub makes for
itself, shown as `brain_key` in Igor Hub's configuration. Nothing here needs brAIn.

## How it reaches the devices

The devices are in Home Assistant through its ESPHome integration, encrypted. That carries voice, sound and all
controls, and works without Igor Hub. For the settings, Igor Hub opens each device's own web page on your network with
the code that the device gives to Home Assistant. That page is not encrypted, so keep the devices on a network you
trust. Only administrators see Igor Hub.

The screens get their panels from Igor Hub at port 8098, each with a key of its own.

## When a device is not found

Devices say their name on the network, and Home Assistant finds them by it. Some networks do not pass that on. Then tell the device where
Home Assistant is:

1. On the device's screen, or on its own page in a browser, choose **About**, **Home Assistant's address**.
2. Type the address of Home Assistant, such as `192.168.1.20`.
3. Open **Igor Hub**. A new device is under **New on your network**. One that was added before connects by itself.

While you choose a device's Wi-Fi on your phone, the same field is under **Home Assistant is not found by itself**.

A device remembers where Home Assistant was. When nobody connects to it for half a minute, such as after a restart or with another address,
it tells Igor Hub where it is. Both need Igor Hub, and port 8098 open between the device and Home Assistant.

## When a device is not reached

This page looks again every few seconds, so a device that restarts is back by itself.

- **It does not answer:** it is off, or on a network Home Assistant cannot reach.
- **It is on, but Home Assistant asks for its encryption key**, or shows everything on it as unavailable: the two no longer have the same key.
  On the device's screen, or on its own page in a browser, choose **About**, **Forget Home Assistant**. Then reload the device in Home
  Assistant under Settings, Devices & services, ESPHome. It gets a new key by itself, and keeps its settings and its place in Home Assistant.
- **Its Igor is too old for this panel:** put a newer one on the device.
- **Its address is not known:** Home Assistant has no connection to it at the moment. If that stays, see above.
