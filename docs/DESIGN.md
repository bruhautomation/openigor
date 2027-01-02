# Igor: design

## 1. The goal

One system that turns almost any old device with a screen, a speaker or a microphone into a good Home
Assistant voice assistant, wall panel, or both.

It succeeds if:

- **A new device from a known chip family needs only a new folder.** No shared code changes.
- **Someone who isn't a developer can add a device** with the skill and a supported unlock.
- **Home Assistant finds the device by itself,** with nothing to install first.
- **What is claimed is true.** Every feature listed for a device was tested on that device.

It does not try to run on everything. Locked devices with no published unlock, and chips with no usable
drivers, are out of reach. The project says so early instead of wasting someone's weekend.

## 2. Ways onto a device

One image can't start on every device, because old tablets and Echos each start up differently. So there are
several ways in, and the same system behind all of them.

| Route | For | What is replaced | Effort per device |
|---|---|---|---|
| **PC image** | Old laptops, touchscreen PCs, mini PCs | The whole system | Almost none: PCs start the same way |
| **Android app** | Tablets whose Android still works | Nothing | Little: mostly testing |
| **Linux base** | Tablets and displays that can be unlocked | The whole system | A lot for a new chip, little for a known one |
| **Echo** | Echos with a published unlock | The whole system | A lot |

Rule of thumb: use the route that changes the least and still does what the owner wants.

## 3. The parts

```
            Home Assistant
                  |
          ESPHome connection
                  |
 +----------------+-----------------+
 |               CORE               |   the same program everywhere
 |  voice | screens | settings |    |
 |  updates | health | add-ons      |
 +----------------+-----------------+
                  |
          HARDWARE CONTRACT             one fixed list of what a device can offer
                  |
    +-------------+--------------+
    |                            |
 standard Linux drivers      Android app
 (set up by the device's     (uses Android's own sound,
  profile)                    screen and sensors)
    |
 BASE SYSTEM: startup, Wi-Fi, storage, charging, rollback
    |
 KERNEL AND FIRMWARE: per chip family and device
```

### 3.1 Core

One program, written in Go, that runs on ARM Linux, Android and PCs. Go was chosen because one source builds
for all of them, the result is a single file, and the room controls we already have are written in it.

The core never contains a device's name or a chip's name. An automatic check enforces this.

### 3.2 Hardware contract

The contract is the fixed list of things a device can offer. The core asks what exists and adapts.

| Area | What it carries |
|---|---|
| Screen | Size, density, which way up, draw, on and off |
| Backlight | Level |
| Touch and buttons | Fingers, key presses, mute switch |
| Speaker | Sound out, volume, how long sound takes to be heard |
| Microphone | Sound in, number of microphones, a copy of what is playing if the hardware gives one |
| Lights | Ring, bar or single light: how many, what colors |
| Sensors | Light, motion, temperature, presence, which way it is held |
| Power | Plugged in, battery level and temperature, allow or stop charging |
| Camera | Still pictures, video, lens cover |
| Radios | Wi-Fi state, Bluetooth: the line to the radio, `internal/bt` does the rest |
| Vibration | Short pulses |

Two things fulfil the contract:

- **Standard drivers by kind.** Linux already presents most hardware in common ways. We write one driver per
  *kind* (standard sound, framebuffer screen, touch input, sysfs backlight, and so on). The device's profile
  says which to use and with what numbers.
- **A helper program,** for hardware that fits no standard driver. It lives in the device's folder, runs as a
  separate process and speaks the contract over a local connection. It can't leak into the core.

The Android app is one large helper: Android does the hardware, and the app passes it on.

The contract has a version number. A device made for an older version keeps working.

### 3.3 Base system

For the Linux and Echo routes, and the PC image:

- Alpine Linux, because it is small and runs on old 32-bit and 64-bit ARM chips and on PCs.
- The system is read-only. Settings live in one separate place.
- Settings are written rarely, only when they change. Old flash storage is often near the end of its life.
- Where storage is badly worn, the whole system runs from memory.
- Wi-Fi reconnects by itself. The device restarts if it is stuck.
- Many radios stay with the first access point they find, however weak. So when the signal is weaker than −60 dBm, root looks for
  another of the same network, at first after half a minute and then ever less often, and moves for 10 dB more. When the router is
  silent for three minutes, it joins anew (`internal/setup/link.go`).
- A device that knows no network, or finds none it knows within three minutes of its start, opens one of its own (`internal/setup`).
  Losing the Wi-Fi later opens nothing: a router that is off for an hour is no reason to let strangers choose another.
- Any battery device needs charging limits in its profile. Old batteries kept full and warm can swell.

How a device starts Igor (`base/`):

- **`init`** runs from memory: a small Alpine with Wi-Fi, a firewall and nothing else. It mounts the system read-only and starts it.
- **The system** is one image with the program and all it reads. The first and every newer one lie beside the settings, two at most.
  **`pick`** chooses: a new one is on trial for two starts, and one that does not answer within seven minutes is given up.
- **`takeover`** puts Igor on a device that runs anything else, from a root shell there. It changes nothing but the start-up
  partition, of which it keeps a copy, so a device on which Igor does not run starts what it had before.
- **`settle`** comes a minute after Igor was accepted: it writes the system into the system partition and clears what the other
  system left. Only then is that gone.
- What a chip needs besides is in `chips/<id>/`: `hooks` for the start, `bootset` for where its bootloader looks, `chip` for what
  has to be saved from the unit first.

**Setup and factory reset** belong to `igord -watch`, a small part that runs as root beside the program. It has the radio while the
device's own network is open, serves the page that asks for the Wi-Fi, and lets a phone reach nothing else. It also watches the volume
buttons and does the reset, so both work when the program does not. It tells the program what it does in `/run/igor-setup/state.json`.
A touch screen lists the networks itself, and asks that same page for them over a socket, so there is one way in for both.
Once the device is in a network, a second socket, which only the program can open, shows that network, looks for others, starts the
Wi-Fi again and changes it. A new network is tried first and kept only when it works; otherwise the device goes back and says why.
The reset removes the settings, what Home Assistant and apps left, and the Wi-Fi. The maker's files for the radio and the sound stay, and
so does the system: it never writes to a system or start-up partition.

`install.py` does all of that over a cable, and `tools/virtual.py` rehearses it on a device that is not there.

### 3.4 Kernels

Kernels are grouped by **chip family**, not by device. Devices of one family share a kernel and add only a
hardware description. We use close-to-current Linux kernels where they exist, since makers stopped fixing
theirs years ago. postmarketOS, msm8916-mainline and msm8953-mainline are good starting points.

A maker's old kernel is acceptable only when nothing newer works, and the device's page says so.

## 4. Home Assistant

### 4.1 ESPHome's connection

Devices speak the protocol ESPHome devices use (the "native API"). Home Assistant's built-in ESPHome
integration then does the work. It gives us:

- automatic discovery, encryption, and a suggested room. Home Assistant connects to the device, never the other way round. A device nobody
  connects to tells Igor Hub where it is, and the app sends Home Assistant there (`cmd/igord/home.go`, `internal/panel/knock.go`)
- voice: talking to Assist, timers, announcements, starting a conversation, and choosing wake words
- media player, camera, sensors, switches, selects, numbers and buttons
- update buttons with progress
- Bluetooth proxy, where the hardware can do it
- a link to the device's own setup page

Our name and the device model appear in Home Assistant, not "ESPHome", through the protocol's project name
field.

**Why not build with ESPHome itself?** On a microcontroller we do: there Igor is a component of ESPHome's firmware (`base/esp`).
But it is made for those. On Linux we found no speaker or
microphone support, its wake word engine is for ESP32 chips only, and its updates replace one program, not a
system. Its device code is also GPLv3, which would then apply to ours. We use the published protocol, not that
code.

**Why not our own integration?** It would have to rebuild all of the above, and every user would have to
install it first.

### 4.2 Optional companion

ESPHome's connection doesn't carry everything. A companion app for Home Assistant can add:

- room pages and layouts, edited in one place for all devices
- dashboards drawn on the server and sent to devices too weak to draw them
- an overview of all devices: versions, health, battery wear

Igor Hub (`homeassistant/`) is the third of these. It lists all devices, adds new ones with their room, and
changes any setting on many of them at once. It finds them through Home Assistant and speaks to each device's own
settings page, with the code the device gives to Home Assistant. Which settings are on which page, and under which heading, is in
`internal/settings/pages.go`, for the screen, the device's own page and the app alike; the pages are in alphabetical order. It also serves the panels and has their editor.

**One connection, set up once.** Photos, calendars, the weather and live video are not in ESPHome's protocol. A device used to
sign in to Home Assistant a second time for them. Now the app passes these questions on (`/line/` on port 8098), with a key it
gives each device by itself. It lets through only what devices ask for: a short list of requests, and of all states only those of media
players. A device that somebody signed in by hand keeps that.

**Keys are nobody's work.** Home Assistant makes a device's encryption key and keeps it. When it has lost it, the device has to forget it
too, or nobody gets in. So a device forgets its key when its owner says so: on its screen, on its page, or through the app. The app proves
that it may ask by the cookie it has from before, by the code on the device's screen, or by a button held for five seconds.

Everything basic must work without a companion: voice, clock, timers, media, sensors and updates. That is why the
app does not take the place of ESPHome's connection: an app cannot give Home Assistant a voice satellite, a media
player or sensors. Only an integration can, and the ESPHome one is there already, encrypted.

### 4.3 If the protocol changes

The protocol belongs to ESPHome and can change. The connection is kept in one small part of the core, and it
is tested against current and beta Home Assistant versions.

## 5. What people see

### 5.1 Voice

1. The microphone's sound is cleaned of whatever the device itself is playing. While it plays nothing, several microphones
   turn towards whoever speaks: see [MICROPHONES.md](MICROPHONES.md).
2. The wake word is recognized on the device. Nothing is sent before that.
3. The question goes to Home Assistant.
4. The answer is played, and the screen shows it if there is one.

Also: two wake words for two assistants, "stop" without a wake word, follow-up questions, and only one device
answering when several hear it.

### 5.2 Screens

Layouts depend on the **size and shape** of the screen, never on the model: none, small, wide and tall.

- **Built-in:** clock, weather, voice, timers, alarms, media, cameras, photos, settings.
- **Room pages:** lights, climate, locks and scenes for the room, quick to the touch.
- **Your dashboards:** drawn by Android's or a PC's browser where that is fast enough, otherwise drawn by the
  companion and sent as pictures.

### 5.3 What the hardware decides

| The device has | It becomes |
|---|---|
| Speaker and microphone, no screen | Voice speaker |
| Screen, no microphone | Touch panel |
| Everything | Full assistant and panel |
| A battery | Same, with charging limits |

No settings are shown for hardware that isn't there.

### 5.4 Demo mode

A built-in tour of what this device can do: screens, touch, lights, sound and a voice question. It uses
made-up rooms and names. It helps people decide, and it produces the pictures for the device's page without
showing anyone's home.

### 5.5 Add-ons

Extras run separately from the core with only the permissions the owner accepted. If one crashes, voice keeps
working. This comes after the first devices work.

## 6. Updates

An update is one of two kinds, so that a change to the program doesn't mean rebuilding every device:

- **Igor**, the program: one per processor type. Igor Hub carries it and brings it to the devices,
  so the two have one version. It takes seconds, without a restart of the device.
- **Igor OS**, the system: everything around it for one device: base system, kernel, firmware. It changes rarely. Images
  to install come with each release on GitHub. Igor Hub can carry them too, for the devices named in `homeassistant/systems.txt`. What belongs to the maker or to one unit, such as Amazon's kernel and a speaker's
  tuning, is never in them: the installer takes it from the unit itself, and there it stays.

On a device with a ring of lights, `base/init` shows the start from its first moment with `igorstart ring`, in the owner's color as soon as the
settings can be read, and `igord` goes on with the same picture until the device can answer (`internal/lights/start`). Its end moves with Igor's own sound, `sound.start`, as the splash does on a screen: who changes the times in one changes them in all three. What the ring shows before
that is the bootloader's, which stays as it is. A maker's kernel may have a show of its own: `chips/mt8163/bootset` takes the order
for it out of the device tree (`igorstart bootimage -without`). A new start-up system is put in by the one before it, so the new one looks
again when it is accepted (`igorstart without`): one update is enough, and the show is gone from the start after that.

People see both, under the names in [WHATS-WHAT.md](WHATS-WHAT.md), and use those names everywhere: a current Igor on an old Igor OS lacks what needs the newer one.
A microcontroller has both in one piece, and the apps run on the device's own system: those show one version.

One button brings what a device needs: Igor OS first when Igor Hub has a newer one, then Igor. The changelog decides what counts as newer. A device is
offered Igor only when a version with a part **Igor** is newer than what it has. When the changelog has a newer **Igor OS** than the device and Igor Hub has none to
bring, it says so.

**Two numbers.** `VERSION` is the release: Igor Hub, Igor and the apps, which are built from one commit and belong together. `OS` is Igor OS, a whole number that goes up
when Igor OS changes. On a device, `/opt/igor/version` is the Igor that came with Igor OS, and `/opt/igor/os` the number of Igor OS. Programs are compared with the first and
systems with the second. The number in files is longer, `1.0.920` for Igor OS 1 with Igor 0.9.20 in it (`tools/os-version`), because devices from before take no
number without dots, and because an installation over the cable with a newer Igor in the same Igor OS has to count as newer. Devices without `/opt/igor/os` are from
before Igor OS 1 and had one number for both, which is lower than all of these.

Rules:

1. A system is signed, and a device refuses one that is not. It runs with all rights.
2. A program is not signed. It is taken only from someone with the device's key, which Home Assistant's app has, and it
   runs as a user without rights over the system.
3. Every system names its device. A device refuses another's.
4. A new version is on trial. If it doesn't start, stay up and answer, the old one comes back by itself.
5. The trial also covers the kernel, wherever the device's startup allows it.
6. The signing key stays off the build server, with a backup kept somewhere else. Losing it means
   reinstalling every device by hand.

The Android app updates as an app.

## 7. Security and privacy

- Each device makes its own encryption key. There is no shared or default password.
- A new device can be paired only for a short time after starting.
- No open root console or remote login in released versions. Test versions say clearly that they have one.
- Mute really stops the microphone being read, and the screen or light shows it.
- The camera is off until turned on.
- No usage reports are sent to us. A help report is made only when asked for, with private details removed.

## 8. Testing

| Level | Runs on | Proves |
|---|---|---|
| 1. Simulated device | Any PC, every change | The core works with every mix of hardware |
| 2. Virtual machine | Any PC, every change | The real system starts, updates and goes back |
| 3. Self-test | The device | Screen, touch, sound, microphone, Wi-Fi, sensors, charging, restarts |
| 4. A person | The device | What only eyes, ears and hands can judge |

Self-tests must check the real thing. Our own tablets taught us that:

- Small network pings passed while large transfers failed. **Send several megabytes both ways.**
- Charging worked when started from a PC and not from storage. **Test after a normal, unaided start.**
- A sensor's driver failed at most starts. **Test over several cold starts.**

### Badges

A device's page shows only badges it earned on this system: **Screen, Touch, Speaker, Voice, Sensors,
Camera, Battery-safe, Updates.** Each links to its test result and version.

## 9. What we reuse

This is our own project, but some things took others years to get right.

| Need | Starting point | License |
|---|---|---|
| Wake word models | microWakeWord models | Apache 2.0 |
| Wake word engine in Go | zserge/microwakeword | MIT |
| Echo cancellation | SpeexDSP's method | BSD |
| Echo hardware knowledge | What others have published, see NOTICE | MIT |
| Bootloader for older Qualcomm chips | lk2nd | MIT, BSD and GPL-2.0 parts |
| Room pages | Our own room controls | Ours |
| Linux voice reference | Open Home Foundation's Linux Voice Assistant | Apache 2.0 |

Rules for reuse: check the license first, keep the author's notice, write down where it came from, and copy
the smallest useful piece. Unlock tools and makers' software are linked to, never copied into the project.

## 10. Build order

Each stage ends with something that can be shown. Don't start the next one before that.

| Stage | Build | Finished when |
|---|---|---|
| **1. It talks** | Core on a PC with a microphone and speaker | Home Assistant finds it, and it answers a spoken question |
| **2. It shows** | Clock, voice and media screens; simulated device | Every mix of hardware passes on a PC |
| **3. It starts** | Base system and PC image, updates with rollback | A deliberately broken update goes back by itself |
| **4. First tablet** | Device format, standard drivers, Vizio folder | The Vizio earns its badges with no Vizio code in the core |
| **5. The skill** | Porting skill, written from stage 4 | It passes on the Vizio from the beginning |
| **6. Proof** | A third device, added by a fresh agent session using only the skill | It works with no change to shared code |
| **7. Open it** | Installer, website list, contribution checks | Someone else adds a device |
| **8. Android app** | The contract, fulfilled by Android | A stock tablet works without unlocking |
| **9. Echos** | Ring lights, several microphones, no screen | An Echo runs Igor and nothing else, and goes back by itself when it does not work |

**Good third device:** a Samsung Galaxy Tab A 9.7 (SM-T550). Its chip is from the same family as the Vizio's,
and lk2nd lists it. Stage 6 tests the format and the skill, not a new chip.

If stage 6 needs changes to shared code, the design is wrong somewhere. Fix that before adding more devices.

## 11. Risks

| Risk | What we do |
|---|---|
| Voice quality is worse than expected | Test it in stage 1 with music playing, before building on it |
| Each Linux device adds upkeep | Share kernels by chip family. A device with nobody to test it is marked "unmaintained". |
| Someone breaks a device | Backups first, clear warnings, and a way back tested where one exists |
| A battery fails | Charging limits required. A swollen or failing battery ends the port. |
| Glassworks grows into the same space | Focus on what it doesn't cover: Echos, a real Linux system, guided unlocking |
| ESPHome changes its protocol | Section 4.3 |

## 12. Sources

- [ESPHome on Linux ("host")](https://esphome.io/components/host.html)
- [ESPHome license](https://github.com/esphome/esphome/blob/dev/LICENSE)
- [Home Assistant voice satellites](https://developers.home-assistant.io/docs/core/entity/assist-satellite)
- [Glassworks device folders](https://github.com/GlassworksHQ/glassworks/blob/main/frames/README.md)
- [Linux Voice Assistant](https://github.com/OHF-Voice/linux-voice-assistant)
- [lk2nd's device list](https://github.com/msm8916-mainline/lk2nd/blob/main/Documentation/devices.md)
- [postmarketOS device files](https://gitlab.postmarketos.org/postmarketOS/pmaports)
