# A device without Linux

Some voice devices are no computers: an ESP32-S3 with a few megabytes of memory runs one program and nothing else.
`scripts/survey.sh` has nothing to log in to, and the memory rule for the other routes does not hold here. Igor comes
to such a device as firmware: route `esphome`, the component `base/esp/components/igor`, and one file that says how the
parts are wired.

**Is it a device that is here already?** `python install.py --check` says so, and `python install.py` does all of what
follows by itself. This page is for a new one.

## Is it one, and will it do

A plug that appears only as a serial port is the hint. `303a:` is Espressif itself; `10c4:`, `1a86:` and
`0403:` are adapters that many other things use too. These read and change nothing:

```
python tools/install-esp.py ports
python -m esptool --port <port> chip-id
python -m esptool --port <port> flash-id
python -m esptool --port <port> get-security-info
```

Asking restarts the device once. That is normal, and it goes back to its own firmware.

| Needed | Why |
|---|---|
| ESP32-S3 | The older ESP32 and the small ones cannot hear wake words and play music at once |
| 8 MB of PSRAM | Wake words, sound and the page live there. With 2 MB or none: no |
| 16 MB of flash | Two versions side by side, so a bad one goes back by itself |
| Secure boot and flash encryption off | When a maker burnt them in, no other firmware ever starts: stop |

## Find the wiring, do not guess it

Look for the maker's own ESPHome file, or for that of somebody with the same board: pins, clocks, the sound
chips and their order at the start. Check its license and name it in the file and in `NOTICE`. Take the wiring only,
and leave the maker's logic: what the device does is Igor's, the same as everywhere. Leave the firmware of
a sound processor beside the chip alone; it has a license and a way to fail of its own.

## The folder

- `device.yaml`: route `esphome`, driver `firmware` for the speaker, microphone, lights and mute it has.
- `firmware.yaml`: the parts as ESPHome names them, and the block `igor:` that hands them over. Start from
  `devices/nabucasa-voice-pe/firmware.yaml`. Every setting, wake word and Home Assistant entity comes from `gen/`,
  which the build makes from the lists all devices share: write none of them by hand.
- No `setup`, `build`, `device.env` or `hooks`.

If a part needs something the component cannot do yet, that is a change to shared code, for every such device.

## Build, save, write

The build needs Go and `pip install esphome`. The first one fetches a compiler and takes long; run it in
the background. Later ones take a minute or two.

```
python tools/install-esp.py backup --port <port> --out <folder outside the repository>
tools/build-esp devices/<id> out
python tools/install-esp.py write --port <port> --backup <that folder> out/igor-<id>.bin
python tools/install-esp.py wifi --port <port> --name "<network>"
```

- **The backup holds the owner's Wi-Fi password** if the device was set up. It never goes into the
  repository or to anybody else.
- `write` erases everything first and refuses without a good backup. The owner said yes to that before.
- Let the owner type the password, or name a file that holds it. Never print it, and never pass it as an argument.
- Only 2.4 GHz networks work.

Then Igor Hub shows it under **New on your network**. Later versions come over Wi-Fi.

In `device.yaml`, `known_as: { usb: "303a:1001", chip: ESP32-S3, firmware: <how the name in its firmware begins> }` lets
`install.py` recognize it: `python tools/install-esp.py which --port <port>` shows the names. An `install.md` makes the installer offer it, and
`.github/workflows/release.yml` builds its file for each release by itself.

**When Home Assistant knew it before**, look at that before you write anything: such a device is usually in daily use,
under a name of its own. esptool shows the chip's own address, and Home Assistant may list another that the maker
gave it (`espefuse summary`, `CUSTOM_MAC`), so compare both. Save the automations that name it, and tell the owner.
Afterwards Home Assistant shows **Reconfigure**, because the old encryption key is gone: confirm it, and it sets a
new one. Nobody has to type or look for a key. If it asks for one all the same, delete the entry and add the device in Igor Hub,
which asks for a held button instead. If the entities of Igor do not appear after that and ESPHome Builder still lists the old name, restart
the device once. Do not reload the entry, which brings the fault back. The old configuration in ESPHome Builder
would write the old firmware again, so the owner should not install it.

## Test it like the others

`scripts/selftest.py` needs a key file that such a device does not have. Use its page instead, with the code that Home
Assistant shows as **Settings code**, and go through [testing.md](testing.md) by hand, the table for devices without a screen too. Watch the serial port
while you do: a device that restarts by itself says why there. That record stays until the power is cut, so compare its address
and its build before you take an old one for a new one. Look at the lights first: they have to be dark while nothing
happens and red while the microphones are off. A ring that shows one plain color all the time is not drawn on (`strip` in the block `igor:`), and
hides that the mute slide is on. Compare what Home Assistant shows for each
setting with the device's page too: they come by different ways.

- **Test the wake word and the button apart.** They begin the same request on different ways, and one can work while the other
  does not. Feed a recording of the wake word into the listener inside the firmware, for a test build only: that needs nobody to speak,
  no other device hears it, and the log says how sure it was, who answered, and what ended the request.
- **Compare times with `passed()`.** The loop looks at the clock once. What begins after that look is a moment ahead of it, and an
  unsigned difference makes 49 days of that.
