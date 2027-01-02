# Vizio XR6M10 tablet remote

The 6-inch Android tablet that came with Vizio's SmartCast televisions. Igor replaces its Android entirely.

**Check the model.** It says XR6M10 on the back. The XR6P10 looks the same and is not.

| Part | Works | Notes |
|---|---|---|
| Screen, touch, dimming | Yes | All four directions, turns with the tablet |
| Speakers, microphone | Yes | Hears the wake word over its own music |
| Power and volume buttons | Yes | Each can be given other jobs |
| Vibration, motion, light sensor | Yes | |
| Wi-Fi | Yes | 2.4 GHz is steadier than 5 GHz |
| Battery and charging | Yes | Held at about 80% while plugged in, and charged at 10 to 45 °C only. Switching off when empty is not tested |
| Updates over Wi-Fi | Yes | A version that does not start goes back to the one before |
| Live cameras | Up to 1920x1080 | A 4K camera shows single pictures |
| Bluetooth | Yes | Hears sensors for Home Assistant and connects to them. A phone can play music here: not tested with a real one yet. It needs the whole system from 0.7.0 on, not the program alone |
| Camera | | It has none |

## What to know before starting

- **Everything on the tablet is erased.**
- There is a way back by writing Vizio's own software in the chip's emergency mode. Nobody has tried it.
- No soldering, no opening.
- Vizio's own fastboot is a dead end: it takes no commands, and only 15 seconds on the power button lead out.
- Save the tablet's own Wi-Fi calibration first. Nothing else can replace it.

## Installing

There are no ready files to download yet. Somebody comfortable with a terminal can do it with an AI coding agent and
[the skill](../../skills/add-a-device/SKILL.md). In short:

1. Save the partitions in the chip's emergency mode, the calibration above all.
2. Write lk2nd to `boot`. From then on the tablet starts in lk2nd's fastboot.
3. Make the parts, in `~/igor-parts/vizio-xr6m10`:
   - `Image.gz`, `xr6m10.dtb` and the drivers: `kernel/build <work folder> <parts folder>`.
   - `root/`: Alpine's small root for aarch64 with wpa_supplicant, iw and alsa-utils, the drivers from above, and
     the radio's firmware (`wcnss*` from the tablet's own `modem` partition, the calibration from `persist`).
   - `ffmpeg`, optional: a static one for arm64, for live cameras.
4. `tools/build vizio-xr6m10 out`, then write `system.img` to `system` and `cache.img` to `cache`.
   Always write both: they belong together.
5. Restart. The clock appears after about 25 seconds.

After that, updates come over Wi-Fi: Igor from Igor Hub, and Igor OS as the `.igor` file
that `tools/build` makes, signed with your own key (`IGOR_SIGN`), whose public half goes in `base/update.pub`.
Over USB it is one step as well, and settings are kept: `python devices/vizio-xr6m10/flash.py <serial> out`.

lk2nd is built with [kernel/lk2nd.dts](kernel/lk2nd.dts) as one of its devices
(`LK2ND_ADTBS=apq8016-vizio-xr6m10.dtb`, the same for `LK2ND_QCDTBS`).
