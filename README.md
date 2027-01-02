<picture><source media="(prefers-color-scheme: dark)" srcset="docs/logo/igor-dark.svg"><img src="docs/logo/igor.svg" alt="Igor" height="72"></picture>

*Bring your old hardware back to life.*

Igor turns an old Echo or tablet into a voice assistant and wall panel for Home Assistant. It replaces the maker's software. On an iPad or an
Android tablet, it is [an app](https://www.bruhautomation.com/igor/tablet-apps/) that erases nothing.

**[Documentation](https://www.bruhautomation.com/igor/)** · [Quick Start](https://www.bruhautomation.com/igor/quickstart/) · [Devices](https://www.bruhautomation.com/igor/devices/) · [What's new](https://www.bruhautomation.com/igor/changelog/)

<img src="docs/pictures/igor.webp" alt="Three screens running Igor: a clock over northern lights, a kitchen panel with scenes, two light sliders, music and the forecast, and an upright living room panel with a blind and the TV" width="100%">

- **It hears you without a cloud in between.** The device recognizes its wake word by itself, and Home Assistant's own assistant answers.
- **Every room gets its page.** Drag lights, scenes, cameras and music into place, and the screen changes within seconds.
- **One page for all devices.** Add them, set them up together and update them from Home Assistant's sidebar.
- **The rooms talk to each other.** Say *"Hey Igor, call the kitchen"*, or play the same music everywhere.
- **It looks after itself.** Igor is a whole system of its own, updates over Wi-Fi, and goes back by itself when an update does not work.

## Install

You need [a device Igor runs on](#devices), and Home Assistant OS or Supervised with a voice assistant that already works. Igor is young: read your
device's page first.

> [!WARNING]
> This erases the device, and an Echo no longer works with Alexa. An Echo also has to be unlocked once, which can break it for good if the
> power goes at the wrong moment. Keep it off the Wi-Fi until you begin: Amazon may update it to a version that cannot be unlocked.

**1. Put Igor on the device.** Plug it into your computer with a cable that carries data, open an AI coding agent — [Claude Code](https://claude.com/claude-code),
Codex, OpenCode, Grok and others all work — and paste this. An AI coding agent runs on your computer and can run commands; each needs an account with its own provider.

```text
Clone https://github.com/bruhautomation/igor and install Igor on the device I plugged in.
```

The agent finds out which device it is, unlocks it with you if it has to, and stays until it answers in Home Assistant. It asks before anything is erased.

<details>
<summary><b>Without an AI agent</b></summary>
<br>

You need [Python](https://www.python.org/downloads/) (tick *Add to PATH*) and [Git](https://git-scm.com/downloads). Unlock an Echo first, with the guide in
[the table below](#devices). On Mac and Linux, write `python3`.

```sh
git clone https://github.com/bruhautomation/igor
cd igor
python install.py
```

It says which device it found and asks before it goes on.

</details>

**2. Add Igor Hub to Home Assistant.** Add this repository, install **Igor Hub** from the app store, and select **Start**. It appears in the sidebar.

[![Add this repository to Home Assistant](https://my.home-assistant.io/badges/supervisor_add_addon_repository.svg)](https://my.home-assistant.io/redirect/supervisor_add_addon_repository/?repository_url=https%3A%2F%2Fgithub.com%2Fbruhautomation%2Figor)

**3. Add the device.** Open **Igor Hub**, choose the device's room under **New on your network**, and select **Add**. Then say *"Hey Igor, turn on the kitchen lights"*.

The [Quick Start](https://www.bruhautomation.com/igor/quickstart/) has every step, with pictures.

### What's what

| | |
|---|---|
| **Igor Hub** | The app in Home Assistant that adds, sets up and updates your devices |
| **Igor** | What runs on a device: voice, screen, intercom |
| **Igor OS** | The system under Igor, made for each model. It has a number of its own |
| **Igor for Android**, **Igor for iPad and iPhone** | Igor as an app that leaves the device's system as it is |

[What's what](docs/WHATS-WHAT.md) has a picture of how they fit together, and explains the version numbers.

## Devices

Every device Igor runs on, and the ones prepared for whoever has one, grouped by kind then generation. **Start here** is the first step for that device, and **Status** is whether Igor has run on real hardware yet. The [full notes](docs/DEVICES.md) add the chips and what each one needs.

### Echo speakers

| Device | Model | Start here | Status |
|---|---|---|---|
| Echo Dot, 2nd gen (2016) | RS03QR | [Install](devices/amazon-biscuit/install.md) | Runs now |
| Echo, 2nd gen (2017) | XC56PY | [Install](devices/amazon-radar/install.md) | Runs now |
| Echo Dot, 3rd gen (2018) | D9N29T | [Head start](devices/amazon-donut) | Prepared |
| Echo Dot, 3rd gen (2019) | C78MP8 | [Head start](devices/amazon-crumpet) | Prepared |
| Echo Dot, 4th gen (2020) | B7W64E | [Head start](devices/amazon-brownie) | Prepared |
| Echo Dot, 5th gen (2022) | C2N6L4 | [Head start](devices/amazon-cannoli) | Prepared |

### Echo Show & Spot

| Device | Model | Start here | Status |
|---|---|---|---|
| Echo Show 8, 2nd gen (2021) | A8H3N2 | [Install](devices/amazon-athena/install.md) | Runs now |
| Echo Show 8, 1st gen (2019) | C7H6N3 | [Head start](devices/amazon-crown) | Prepared |
| Echo Show 5, 1st gen (2019) | H23K37 | [Head start](devices/amazon-checkers) | Prepared |
| Echo Show 5, 2nd gen (2021) | C76N8S | [Head start](devices/amazon-cronos) | Prepared |
| Echo Spot, 1st gen (2017) | VN94DQ | [Head start](devices/amazon-rook) | Prepared |

### Fire tablets

| Device | Model | Start here | Status |
|---|---|---|---|
| Fire HD 8 (2017) | KFDOWI | [Head start](devices/amazon-douglas) | Prepared |
| Fire HD 8 (2018) | KFKAWI | [Head start](devices/amazon-karnak) | Prepared |
| Fire 7 (2019) | KFMUWI | [Head start](devices/amazon-mustang) | Prepared |
| Fire HD 10 (2021) | KFTRWI | [Head start](devices/amazon-trona) | Prepared |

### Lenovo displays & tablets

| Device | Model | Start here | Status |
|---|---|---|---|
| ThinkSmart View | CD-18781Y | [Head start](devices/lenovo-cd-18781y) | Prepared |
| Smart Display 8 | SD-8501F | [Head start](devices/lenovo-sd-8501f) | Prepared |
| Smart Clock, 1st gen | CD-24501F | [Head start](devices/lenovo-cd-24501f) | Prepared |
| Tab M10 FHD Plus, 2nd gen (2020) | TB-X606F | [Build guide](devices/lenovo-tb-x606f) | Runs now |

### Panels & remotes

| Device | Model | Start here | Status |
|---|---|---|---|
| Sonoff NSPanel Pro 86 | — | [Head start](devices/sonoff-nspanel-pro) | Prepared |
| Vizio XR6M10 remote (6") | XR6M10 | [Build guide](devices/vizio-xr6m10) | Runs now |

### Voice hardware

| Device | Model | Start here | Status |
|---|---|---|---|
| Home Assistant Voice Preview Edition | — | [Install](devices/nabucasa-voice-pe/install.md) | Runs now |
| ESP32-S3-BOX-3 | — | [Head start](devices/espressif-s3box3) | Prepared |

**Yours is not here?** Paste this into an AI coding agent with the device beside you. [Many more](docs/DEVICES.md) have notes to begin with.

```text
Clone https://github.com/bruhautomation/igor.
I have an old tablet, can it run Igor? If it can, let's add it.
```

## What it looks like

| | |
|:---:|:---:|
| <img src="docs/pictures/screen-home.webp" width="420" alt="The home screen: a large clock, the weather, a pasta timer and what is playing"><br>**Home screen**, in [eight styles](https://www.bruhautomation.com/igor/settings/#home-screen) | <img src="docs/pictures/screen-room.webp" width="420" alt="A living room panel with four scenes, a light slider, a blind and the TV"><br>**[Panels](https://www.bruhautomation.com/igor/panels/)** you arrange yourself |
| <img src="docs/pictures/screen-lights.webp" width="420" alt="A kitchen's lights as five sliders, each with a line for every 10%"><br>**[Sliders](https://www.bruhautomation.com/igor/settings/#sliders)** in big steps, and in exact ones with your finger to the side | <img src="docs/pictures/screen-day.webp" width="420" alt="The coming days from a calendar beside the weather for six days"><br>**Weather and [calendars](https://www.bruhautomation.com/igor/settings/#calendars)** from Home Assistant |
| <img src="docs/pictures/screen-voice.webp" width="420" alt="A spoken question about the weather and its answer, inside a glowing green edge"><br>**[Voice](https://www.bruhautomation.com/igor/voice/)**, also with a wake word of your own | <img src="docs/pictures/screen-intercom.webp" width="420" alt="A list of rooms to talk to, and one button for everyone"><br>**[Intercom](https://www.bruhautomation.com/igor/voice/#call-another-room)** to one room or all of them |
| <img src="docs/pictures/screen-stars.webp" width="420" alt="A night sky with the time and the weather in a corner"><br>**[Screensavers](https://www.bruhautomation.com/igor/settings/#screensavers)**, from your photos to a night sky | <img src="docs/pictures/screen-calendar-month.webp" width="420" alt="A month with colored events, and today's and tomorrow's beside it"><br>**The month**, the week, or what is coming up |

Igor drew these screens itself, with a made-up home.

### Make it yours

Igor's home screen, screensaver, colors and sounds can be your own. Tell your AI agent what you would like:

```text
Clone https://github.com/bruhautomation/igor.
Make me an Igor home screen with a large clock and our calendar, and put it on my Echo Show.
```

| | |
|:---:|:---:|
| [<img src="gallery/faces/poster/screenshot.png" width="420" alt="The time in large display type on warm paper, with an orange sun">](gallery/faces/poster/)<br>**[Poster](gallery/faces/poster/)** | [<img src="gallery/faces/rings/screenshot.png" width="420" alt="Seconds, minutes and hours as three rings, beside the weather and the next event">](gallery/faces/rings/)<br>**[Rings](gallery/faces/rings/)** |

**[See all faces, themes, sounds and panels →](gallery/README.md)** You can share yours there, with a screenshot.

### One page in Home Assistant

Choose one device, several or all of them, change what you like, see it in the preview, and select **Apply**.
[Changing settings →](https://www.bruhautomation.com/igor/settings/)

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/pictures/settings-dark.webp"><img src="docs/pictures/settings-light.webp" alt="The Igor page in Home Assistant: a list of devices with three chosen, a preview of their light ring in violet, and one change ready to apply" width="100%"></picture>

Panels are made there too. [Making a panel →](https://www.bruhautomation.com/igor/panels/)

<picture><source media="(prefers-color-scheme: dark)" srcset="docs/pictures/editor-dark.webp"><img src="docs/pictures/editor-light.webp" alt="The panel editor: a kitchen panel with the Cooking button selected, and its action, name, icon and color beside it" width="100%"></picture>

## Status

Each device's page says what was tested on it and what was not. Not there yet:

- Bluetooth on the Echo Show 8
- Installers for the Vizio, the Lenovo and the Echo Dot of the 3rd generation
- Igor for iPad and iPhone in the App Store. [You sign it yourself](https://www.bruhautomation.com/igor/tablet-apps/#install-on-an-ipad-or-iphone) for now

Something does not work? See [Troubleshooting](https://www.bruhautomation.com/igor/reference/#troubleshooting), or [open an issue](https://github.com/bruhautomation/igor/issues).

## How it compares

- **Your voice agent can change it.** "Make the clock bigger." "Add the porch light to this panel." "Undo that." With brAIn answering on Igor, it changes every setting, panel,
  face, theme and sound while the screen is on, and asks first when a change could cut a device off.
- **One manager for all your devices.** Choose several or all of them in Home Assistant, change what you like, and select **Apply** once. See which ones differ.
- **No keys, tokens or sign-ins.** Choose a room and select **Add**. Home Assistant gives the device its own encryption key.

<table>
<tr>
<th width="200" rowspan="2"></th>
<th align="center" width="84"><picture><img src="docs/logo/icon.svg" alt="" width="48"></picture></th>
<th align="center" width="84"><a href="https://github.com/HuskerMinion/techo5"><img src="docs/pictures/compare/techo5.png" alt="" width="56"></a></th>
<th align="center" width="84"><a href="https://github.com/ygelfand/echolocal"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/pictures/compare/echolocal-dark.png"><img src="docs/pictures/compare/echolocal-light.png" alt="" width="58"></picture></a></th>
<th align="center" width="84"><a href="https://github.com/wilbowes/EchoMuse"><img src="docs/pictures/compare/echomuse.svg" alt="" width="48"></a></th>
<th align="center" width="84"><a href="https://github.com/jxlarrea/kiosk-satellite"><img src="docs/pictures/compare/kiosk-satellite.png" alt="" width="48"></a></th>
<th align="center" width="84"><a href="https://github.com/aslater3/LibreEcho"><img src="docs/pictures/compare/libreecho.png" alt="" width="48"></a></th>
<th align="center" width="84"><a href="https://github.com/dinki/View-Assist"><picture><source media="(prefers-color-scheme: dark)" srcset="docs/pictures/compare/view-assist-dark.svg"><img src="docs/pictures/compare/view-assist-light.svg" alt="" width="58"></picture></a></th>
<th align="center" width="84" rowspan="2"><a href="https://github.com/Gamer92000/echo-dot-assist"><sub>echo-dot-assist</sub></a></th>
</tr>
<tr>
<td align="center" valign="top"><sub><b>Igor</b></sub></td>
<td align="center" valign="top"><a href="https://github.com/HuskerMinion/techo5"><sub><b>TECHO5</b></sub></a></td>
<td align="center" valign="top"><a href="https://github.com/ygelfand/echolocal"><sub><b>EchoLocal</b></sub></a></td>
<td align="center" valign="top"><a href="https://github.com/wilbowes/EchoMuse"><sub><b>EchoMuse</b></sub></a></td>
<td align="center" valign="top"><a href="https://github.com/jxlarrea/kiosk-satellite"><sub><b>Kiosk Satellite</b></sub></a></td>
<td align="center" valign="top"><a href="https://github.com/aslater3/LibreEcho"><sub><b>LibreEcho</b></sub></a></td>
<td align="center" valign="top"><a href="https://github.com/dinki/View-Assist"><sub><b>View Assist</b></sub></a></td>
</tr>
<tr><td colspan="9"><b>Igor's strengths</b></td></tr>
<tr><td>Your voice agent changes it</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Any AI agent restyles it</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Any AI agent installs it</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>One manager for many devices</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td></tr>
<tr><td>Photos and calendars with no sign-in</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Visual editor for its pages</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Train your own wake word</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td colspan="9"><b>Voice and screen</b></td></tr>
<tr><td>Two wake words, two assistants</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td></tr>
<tr><td>Call another room</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td></tr>
<tr><td>Live camera video</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Photos</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Calendars</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Its camera in Home Assistant</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td colspan="9"><b>System</b></td></tr>
<tr><td>Replaces Amazon's whole system</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Undoes a failed update itself</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td></tr>
<tr><td>No usage data sent by default</td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td></tr>
<tr><td colspan="9"><b>Not in Igor yet, or only partly</b></td></tr>
<tr><td>Bluetooth music from a phone</td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td></tr>
<tr><td>Bluetooth for Home Assistant</td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td></tr>
<tr><td>Home Assistant dashboards</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td></tr>
<tr><td>Wake-up alarms</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>AirPlay</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>YouTube and other video</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Video calls between rooms</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
<tr><td>Phone calls</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td></tr>
<tr><td>Add-ons</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td></tr>
<tr><td>Voice without Home Assistant</td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/partly.svg" alt="partly" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/yes.svg" alt="yes" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td><td align="center"><picture><img src="docs/pictures/compare/no.svg" alt="no" width="20"></picture></td></tr>
</table>

<picture><img src="docs/pictures/compare/yes.svg" alt="" width="16"></picture> yes &nbsp; <picture><img src="docs/pictures/compare/partly.svg" alt="" width="16"></picture> partly &nbsp; <picture><img src="docs/pictures/compare/no.svg" alt="" width="16"></picture> no, or not in its documentation

Checked January 1, 2027, in each project's code and documentation. The logos belong to their projects. [The full comparison](https://www.bruhautomation.com/igor/compare/) has the details.

## Build it

Igor is written in Go. Each device is a folder with what is special about it, and the program is the same everywhere.

| Folder | What is in it |
|---|---|
| `cmd/igord` | The program. One file on the device |
| `internal/hw` | The list of things a device can offer, and the standard drivers for them |
| `internal/ui`, `surface`, `paint` | The screens |
| `internal/voice`, `audio` | Listening and sound |
| `internal/ha`, `cast`, `web`, `kin` | Home Assistant, getting the panels, the web page, the other devices |
| `cmd/igorpanel`, `internal/panel`, `pages`, `homeassistant` | Igor Hub, with the panels and their editor |
| `internal/update`, `cmd/igorpack` | New versions over the network |
| `android` | Igor for Android: Android does the hardware |
| `ios` | Igor for iPad and iPhone: the program is a library in it |
| `devices`, `chips` | What is known of each device and chip, and what they need to start |
| `base` | The small system around the program: it starts the device, updates it, and goes back. `base/esp` is Igor as firmware, for devices that are no computers |
| `install.py`, `tools` | The installer, and what builds the images |
| `skills` | What an AI coding agent follows to install Igor and to add a device |

```
go test ./...                                   # on Linux, or in WSL
go run ./cmd/igorcheck devices/*
go run ./cmd/igord -sim 1280x720 -state /tmp/igor -models base/models -web :8099   # Igor in a browser window
tools/build amazon-biscuit out                  # an image for one kind of device
```

The documents: [DESIGN.md](docs/DESIGN.md), [DEVICE-FORMAT.md](docs/DEVICE-FORMAT.md), [MICROPHONES.md](docs/MICROPHONES.md),
[PORTING-SKILL.md](docs/PORTING-SKILL.md).

## License

MIT for our code, see [LICENSE](LICENSE). What others made keeps its own license, see [NOTICE](NOTICE). The *Hey
Igor* wake word model is for personal, non-commercial use only.
