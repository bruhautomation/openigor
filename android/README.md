# The Android app

Makes a tablet or phone an Igor device and leaves its Android as it is: nothing is unlocked and nothing is
erased. It runs the same program as every other device, and Android does the hardware for it. To Home Assistant
it is a device like any other: settings, panels, intercom, wake words, Music Assistant, screensavers and night.

It is for Android 7 and later. It has run in emulators with Android 7 and Android 16, and **not on a real tablet or
phone yet**. What was tested, and what was not, is in the table below.

## Put it on a device

1. On the device, download the file that ends in `.apk` from the newest [release](https://github.com/bruhautomation/igor/releases) that has one, and open it. Android asks
   whether the browser may install apps. From a computer, `adb install <that file>` does the same.
2. Open the app. Its first page asks for what Android wants to be asked for: the microphone, a notification, to
   run without a break, and to start after a restart. Each one can be left out.
3. Press **Open the panel**.
4. Add the device in Home Assistant, on Igor's own page or under Settings, Devices & services.

Everything else is in the panel's settings, as on other devices. The page **This app** is there only where
Igor is an app.

## On a wall

| | What you get | How |
|---|---|---|
| **Screen on** | It stays on while the panel is in front | By itself |
| **After a restart** | The panel opens by itself | Allow *Start after a restart* on the app's first page. Without that, a notification asks for a tap |
| **Home screen** | The Home button opens the panel, and so does a restart | *Be the home screen* on the first page |
| **Stay in front** | The other apps are out of reach | Settings, This app. Android pins the panel and asks first; somebody who knows how can still leave it |
| **Stay in front, really** | Nobody leaves it, and there is no lock screen | Make the app the owner of the device, see below |

Android lets a computer make an app the device's owner only on a device without accounts, as after a factory reset:

```
adb shell dpm set-device-owner io.github.bruhautomation.igor/.Owner
```

To undo that, reset the device. Think before you do it on a device that you use for anything else.

A device with a PIN still asks for it after a restart, before any app may start. For a wall, choose no screen lock.

## The battery

**Android lets no app stop or limit charging.** Only Android itself or the maker can: look in Android's battery
settings for a charge limit, and use that if there is one.

For a device that is always plugged in and has none, use a smart plug. Igor Hub makes
the automation: choose the device, open **Battery**, and choose the plug its charger is in. It turns the plug on
below 40% and off above 80%, or at levels you choose. When the device says nothing for ten minutes, the plug is
turned on, so that it does not run empty.

A battery that has swollen, or gets hot, does not belong on a wall. No setting helps there.

## What Android does not allow

- **Port 80.** The device's web page is at port 8080.
- **Its power button.** Android keeps it. It turns the screen off, and the panel is not told.
- **To install a new version by itself.** Install the new file over the old one; the settings stay. It must be
  signed with the same key.
- **The microphone after a restart** until the panel has been in front once. That is why the panel opens and not
  only the part that listens.
- **To know another app has the microphone.** It hears nothing until that app gives it back. When nothing at all
  comes in for 20 seconds, the app opens the microphone anew, in case it is only stuck.

## What was tested

| | |
|---|---|
| The program against a pretend app, on Linux: picture, touch, buttons, sound, microphone, sensors, mute, network, and that it ends with the app | Tested |
| The settings pages and the smart plug page, against a pretend Home Assistant | Tested |
| In emulators, a tablet with Android 16 and one with Android 7: the first page, picture, touch, turning, volume, light and battery sensors, sound, mute, the two ways of turning the screen off, the notification, a new version over an old one | Tested |
| There too: after a restart, with *Start after a restart* allowed and not; staying in front, pinned and as the device's owner; the program started again after it was ended by force | Tested |
| There too: being the home screen | Tested with Android 16. With Android 7 only that the right page of Android's settings opens |
| There too: an answer to the question Home Assistant and Music Assistant ask on the network to find devices | Tested |
| There too: both cameras of the emulator, which go off when nobody looks, and live video in Home Assistant's format | Tested |
| The two versions for ARM, which nearly every tablet and phone needs: the programs out of the finished app, on an emulated processor on Linux with a pretend app, start, draw the same picture to the last pixel, play and listen | Tested with 0.9.8, without live video. Inside Android itself only the version for Intel has run |
| A real tablet or phone: its microphone and speaker, echo, wake words, a battery over weeks, makers that stop apps in the background | **Not yet** |
| Adding it to a real Home Assistant, voice, intercom, Music Assistant, and the automation for the plug | **Not yet** |

## Build it

On Linux, or in WSL:

- Go, as for everything here.
- A JDK, 17 or newer.
- From the [Android SDK](https://developer.android.com/studio#command-line-tools-only), a platform and the
  build-tools: `sdkmanager "platforms;android-36" "build-tools;36.0.0"`. Google asks you to accept its terms.

```
export ANDROID_HOME=~/android-sdk JAVA_HOME=~/jdk
tools/apk out
```

For live camera video, build its decoder first, with Google's NDK. Without it the app builds too, and cameras show still pictures.

```
for a in arm64 arm amd64; do ANDROID_NDK=~/android-ndk-r27d tools/ffmpeg $a ~/ffmpeg-work/$a ~/igor-apk-parts/$a; done
```

There is no Gradle. The file is signed with a key for testing, made on your computer the first time. Keep
that key, `~/.android/debug.keystore`: a device takes a new version only when the key is the same, so an app you built
does not install over the one from the release. For your own key, set `IGOR_APK_KEY` and `IGOR_APK_PASS`.

## How it works

`java/` holds the app, which is small and uses nothing but Android itself. It starts the program, which lies in the app as
`libigord.so` because Android starts nothing else, and listens for it on a local connection that only the app itself
can use. What the two say to each other is described at the top of
[helper.go](../internal/hw/helper/helper.go).

| | |
|---|---|
| `Core` | Starts the program, and answers its connections |
| `Picture`, `Glass` | The picture, in memory that both see, and the graphics chip that shows it |
| `Sound` | Speaker and microphone, with the time each sound is in the air: echo and several speakers in step depend on it |
| `Eye` | The device's own cameras |
| `Senses` | Light, position, battery, Wi-Fi, and the network, which Android hides from the program |
| `PanelActivity`, `SetupActivity` | The panel, and the first page |
| `IgorService`, `StartReceiver`, `Owner` | Keeps running, starts after a restart, stays in front |

To see what the program says: `adb logcat -s igord igor`.
