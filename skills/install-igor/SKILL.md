---
name: install-igor
description: Install Igor on an Echo, Echo Show, tablet or other supported device that is plugged into this computer, from identifying it to seeing it in Home Assistant. Use this whenever somebody asks to install, flash, set up or put Igor on a device, says they plugged one in, or an installation stopped half way.
---

# Install Igor

Take somebody from "I plugged it in" to a device that answers in Home Assistant. `install.py` does the work. You run it,
read what it says, and help with the one part a program cannot do: taking off the maker's lock, once.

Do everything yourself that you can. Ask for one thing at a time, in plain words. They may never have opened a terminal.

## 1. What is plugged in

```
python install.py --check
```

(`python3` on Mac and Linux. If Python is missing, offer to install it.) It changes nothing. It answers with one of these:

| It says | Go to |
|---|---|
| A device's name and "It is ready" | step 3 |
| A device's name and that it has to be unlocked | step 2 |
| That a device on a port does not say what it is, and `--as` | Compare its picture and label with that device's page. When it is the one, add `--as <id>` |
| That it runs Igor already | Nothing to install: updates come over Wi-Fi, from Igor Hub |
| That there is no installer for it yet, or that it does not know the device | [add-a-device](../add-a-device/SKILL.md). Say plainly that nobody has run Igor on this one yet, and what that means for them |
| That nothing is plugged in | Another cable first: many only charge. Then another port, without a hub |

`python install.py --devices` lists what it can install on. Ask for the model number on the bottom when in doubt. Two
devices that look alike can differ inside.

## 2. Taking the maker's lock off, once

Read `devices/<id>/install.md` to the end before you begin. Tell the person, in a few lines: what it erases, how long it
takes, whether the device has to be opened, and what can go wrong. **Go on only when they say yes.**

Then do it with them, one step at a time. You run the commands; they press the buttons and tell you what the lights do.
Files that need an account they download themselves. Look at each result before the next step. Do not improvise: when
something differs from the page, stop, read the page's table of odd things, and say what you see.

## 3. Installing

Tell them once: everything on the device is erased, and an Echo no longer works with Alexa. A voice device that Home Assistant knows
already is removed there first; note the automations that name it. Ask for the name of their Wi-Fi if the
device does not know one. **Never ask for the password in the chat**: `install.py` asks for it in the terminal, so let them
run this one themselves:

```
python install.py --wifi "<name>"
```

When the device knows its Wi-Fi already, or runs Igor, run it yourself, after their yes:

```
python install.py --yes
```

They can also leave the network empty. Then a touch screen lists the networks after the start. Every device also opens one of its own, named
after itself, and a phone that joins it gets a page that asks for the Wi-Fi. That is the way for a device that will live in another house.

A voice device with a microcontroller always needs its Wi-Fi told again, and only joins 2.4 GHz.

It saves what only this device has to `backups/`, sends Igor, and watches it start. That takes three to five minutes. The
device stays plugged in.

### Over the network, from another Linux

For a device that runs another Linux already and lets them in as root over SSH. It stays where it stands. Its lock is off, so step 2 falls away.

1. Look first, changing nothing: `ssh root@<address> 'cat /proc/device-tree/model /proc/idme/device_type_id 2>/dev/null; df -k /data; ls /data'`. The type
   has to be the one under `known_as` in the `device.yaml` of its folder in `devices/`, and `/data` needs 500 MB free or so.
2. Save what only this device has, as `save` in `install.py` does: copy the partitions named in its list `SAVE` to `backups/`, and compare a checksum of each.
   For an Echo also `idme`. If one cannot be read, say so before going on.
3. Get `igor-<id>.tar.gz` and `SHA256SUMS` from the newest release, and compare. Ask before the next step, with the device's name: it is erased once Igor runs.
4. ```
   ssh root@<address> 'mkdir -p /data/igor-new && cat > /data/igor-new/all.tar.gz' < igor-<id>.tar.gz
   ssh root@<address> 'cd /data/igor-new && gunzip -c all.tar.gz | tar xf - && rm all.tar.gz && sh ./takeover'
   ```
   (PowerShell has no `<` for files: use Git Bash.) It takes the Wi-Fi over from the other system and says `DONE`, or `FAILED` and why; then nothing has changed.
5. Wait up to ten minutes for it on port 6053. After that SSH is gone: Igor has none.

## 4. Home Assistant

Igor Hub comes first, once for the whole house: add this repository to Home Assistant's app store, install **Igor Hub**, open it in the
side bar. The device is under **New on your network**: choose its room, press **Add**. There is no key to type. If the device was in Home
Assistant before, the app asks for the code on its screen, or for a button held for five seconds. Photos, calendars and the weather
come through the app too.

Without the app it is under **Settings → Devices & services → Discovered**.

If it is in neither place after two minutes, the network does not pass its name on. Have them type Home Assistant's address on the device,
under **About**, **Home Assistant's address**. That needs Igor Hub.

Ask them to say the wake word. Done is when it has answered.

## 5. Offer to share it

Once, at the end, also when it did not work out: *"Shall I write down how it went, for the next person with this device? You see the
text first, and nothing private is in it."* On a yes, follow [sharing.md](../add-a-device/references/sharing.md). On a no, leave it.

## When it stops

- **It says it went back.** Nothing is broken: the device has what it had before. Its record is on it, in
  `/data/igor-os/trial.log`. Read that before you try again.
- **It is not on the network, but on USB.** `tools/usbconsole.py` gives you a console on the device. Look at
  `/run/wpa.log`, `/run/dhcp.log` and `dmesg | grep igor`. A wrong password and a WPA3-only network are the usual reasons.
- **Neither.** Wait ten minutes: a start that does not work out ends by itself and the device goes back. Then unplug it and plug it
  in again.
- **The same failure twice:** stop, and look for the reason. Not a third try.
- Something wrong with Igor itself: offer to write an issue, the same way as in step 5. Leave out names, addresses, serial numbers and passwords.
