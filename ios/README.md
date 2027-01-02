# The app for iPad and iPhone

One app for both. It makes the device an Igor device for as long as the app is in front, and leaves the device
as it is. The program is the same as everywhere else, and Apple's system does the hardware for it.

It runs on a real iPad. Not everything has been tried there: [what was tested](#what-was-tested) says what.

## What it is made of

| Folder | What is in it |
|---|---|
| `Core` | The lines to the program, the picture's memory, and the buffers of the sound. Needs nothing of Apple's |
| `App` | The screen, fingers, sound, sensors, cameras, live video, Bonjour, and the first page. Needs Apple's |
| `test` | A pretend iPad, to try `Core` with the real program on Linux |

An app may not start other programs on Apple's systems. So the program is built as a library
(`cmd/igord/library.go`) and runs inside the app. The two talk in the same way as on Android, which is described
in `internal/hw/helper/helper.go`.

## Put it on a device

Two ways.

**From Apple's store** (once it is there): open the App Store on the iPad or iPhone and search for Igor.

**From the release, signed with your own Apple account:**

1. Download the file that ends in `.ipa` from the newest [release](https://github.com/bruhautomation/igor/releases) that has one.
2. Connect the iPad or iPhone, unlock it, and choose **Trust**.
3. Open the file in a sideloading program, such as [Sideloadly](https://sideloadly.io), and sign in there with your Apple account.
4. On the device, allow your account under Settings, General, **VPN & Device Management**. From version 16 on, also turn on
   **Developer Mode** under Settings, Privacy & Security.

With a free account, the app stops after seven days and is put on again the same way. Its settings stay.

## Send a new build to the App Store

[APPSTORE.md](APPSTORE.md) is the path, top to bottom, from an approved Apple account to a build Apple can review.
The `ios-appstore` workflow builds a signed .ipa and uploads it.

## Build it

On a Mac with Xcode 16 or later (Xcode 27 for the store, from April 2027 on) and [Go](https://go.dev/dl): open `Igor.xcodeproj`, choose your team under
Signing & Capabilities, give the app an identifier of your own, and press Run. Xcode builds the program too.
The oldest system it is for is iPadOS and iOS 15.

For the simulator, without signing:

```
xcodebuild -project ios/Igor.xcodeproj -target Igor -configuration Debug -sdk iphonesimulator ARCHS=$(uname -m) SYMROOT=$PWD/out/ios build
```

`.github/workflows/ios.yml` builds the app for a device on GitHub's Macs. To see it in the simulators too, start that
workflow by hand with **simulator** on: it opens the panel on an iPad and an iPhone and keeps pictures of it. Do that
before a build goes to the store, because no push does it.

On Linux, or in WSL, with Go, a C compiler and [Swift](https://www.swift.org/install), this tries what can be tried there:

```
tools/ios-test
```

## Using it

1. Open the app. Its first page asks for the microphone and says how to keep the app in front.
2. Press **Open the panel**, and let the app find devices on the local network.
3. Add the device in Home Assistant, as any other.

To come back to the first page, hold the app's icon and choose *Permissions*.

Everything on it is too big or too small? **Settings, Display, Display size** goes from 70% to 110%. A large iPad begins smaller.

## On a wall

The app keeps the screen on for as long as it is in front. What keeps it in front is Apple's:

| | What you get | How |
|---|---|---|
| **Guided Access** | Nobody leaves the app, and the Home gesture does nothing | Settings, Accessibility, **Guided Access**: turn it on, set a passcode, and set **Display Auto-Lock** there to **Never**. Open the panel and press the top button three times, or the Home button where there is one. The same ends it |
| **Single App Mode** | The same, and the app comes back by itself after a restart | For an iPad that is supervised: connect it to a Mac with Apple Configurator, which erases it once |

After a restart, Guided Access has to be begun again by hand.

## What Apple does not allow

- **Working in the background.** The app listens, plays and answers only in front. When it is left, it ends in good order.
- **Hiding the orange dot.** The system shows it while an app listens.
- **Starting after a restart,** except in Single App Mode, which needs a supervised device.
- **Stopping the charging.** Some iPads have a limit of 80% in their own settings. For others, the smart plug that the
  Igor Hub can set up works as on Android.
- **The light sensor, the battery's voltage and temperature, the Wi-Fi's strength.** An app is not told.
- **The device's volume, and its buttons.** Igor's volume is a share of the device's own.
- **Turning the screen off.** It becomes black and as dark as it can be, and a touch wakes it.

## What was tested

| | |
|---|---|
| The program as a library: starts, begins anew after the line is lost, stops, starts again, and leaves nothing open | Tested on Linux |
| `Core` with the program: the picture, a swipe, sound with its times, the pace of the microphone, its names on the network | Tested on Linux |
| The app for a device and for the simulator, with Xcode 26.6 | Builds, unsigned for a device |
| The first page and the clock, in the simulators of an iPad Pro 13" and an iPhone | Opens, looks right, and its web page answers |
| A real iPad | It opens and runs |
| `Core` with a pretend camera and pretend video | Tested on Linux |
| Live video, in the simulator of an iPad, with a stream in Home Assistant's format | Plays |
| The device's own camera in `App` | **Compiled, not tested**: a simulator has none |
| Echo, how well it hears, memory and battery over days | Not tested |
