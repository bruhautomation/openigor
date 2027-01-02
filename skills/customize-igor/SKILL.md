---
name: customize-igor
description: Make, preview, install, change and share faces (home screens and screensavers), color themes, sounds and wall panels for an Igor device such as an Echo Show, Echo Dot or tablet. Use this whenever somebody wants their Igor to look or sound different, asks for a clock face, home screen, screensaver, theme, chime or panel, wants something from the gallery on their device, or wants to share what they made.
---

# Make Igor yours

You make what the person describes, look at it, put it on their device, and share it if they like. Any agent that can run commands does this. It needs
this repository, Python 3.9 or newer, and the device in the same network. No cable, no unlocking, and nothing is erased.

| They want | It is | Read |
|---|---|---|
| another clock, home screen or screensaver | a **face** | [faces.md](references/faces.md) |
| other colors everywhere | a **theme** | [themes.md](references/themes.md) |
| other chimes, timers, alerts | a **sound set** | [sounds.md](references/sounds.md) |
| buttons, sliders, cameras of a room | a **panel** | [panels.md](references/panels.md) |
| something that is made already | the [gallery](../../gallery/README.md) | below |

A device without a screen has sounds, and the colors of its lights. All of it is data: a face cannot run a program, reach the network or press a
switch. What you want and the format does not have is a change to Igor itself: say so, and do not try to smuggle it in.

`igor.py` below is `python skills/customize-igor/scripts/igor.py` (`python3` on a Mac or Linux). `igor.py --help` lists everything it does.

## 1. Reach the device

Ask for its address and its code, both at once. The address is in Home Assistant under **Settings › Devices & services › ESPHome**, on the device's
page, as **Visit**. The code is there too, as **Settings code**, and on the device's screen under **Settings › About**.

```
igor.py login <address> --code <code>
igor.py list
```

The sign-in is kept in the person's own folder, not in the repository. A device that says it is too old for this is updated in Igor Hub first:
it needs 0.9.16. To only make something, no device is needed: with Go installed, `igor.py picture` draws on this computer.

## 2. From the gallery

```
igor.py use rings            # the folder gallery/faces/rings
igor.py undo                 # what was there before
```

Show the picture first (`gallery/<kind>/<id>/screenshot.png`). `--home` or `--saver` uses a face for only one of the two. Done: go to step 5.

## 3. Make one

1. Look at the [gallery](../../gallery/README.md) and begin with the closest one. `igor.py new face sunday-clock --from poster` copies it
   to `gallery/faces/sunday-clock`. Any other folder does as well: every command takes an id of the gallery or a path. `about.json` in it is only for sharing.
2. Write what the person described. Big things first: what has to be read from across the room, and then one or two smaller things. A face with five
   things on it is better than one with fifteen.
3. Look at it. Every time, with your own eyes: open the file it writes.

   ```
   igor.py picture sunday-clock
   ```

   It writes `screenshot.png` into the folder, or what `-o` says, and changes nothing on the device. The picture has a made-up home with a 12-hour clock. An error says which part is wrong and what would be right.
4. Is a text cut, too small, too close to another? Is the battery's corner free? Change it and look again. Then look at the rest:

   ```
   igor.py picture sunday-clock --at 12:58 -o /tmp/wide.png           # one of the widest times
   igor.py picture sunday-clock --size 800x1280 -o /tmp/tall.png      # upright
   igor.py picture sunday-clock --size 1280x480 -o /tmp/low.png       # a low, wide screen
   igor.py picture sunday-clock --show night -o /tmp/night.png        # at night, in warm colors
   ```
5. Show the person the picture, and ask what they would change. Repeat until they like it.

If you cannot open pictures, say so, and have the person look and tell you.

## 4. Put it on the device

```
igor.py use sunday-clock
```

Say what changed, and that `igor.py undo` brings back what was there. Several devices? Once for each, with `--device <address>`. It is also in the
device's settings now, under **Home screen › Style**, **Screensaver › Show** or **Display › Theme**. Home Assistant's own list of choices learns of
it when the device starts the next time.

Ask whether it looks right on the real screen: it is read from further away than a picture, and in another light.

## 5. Share it

Offer it once: "Others would like this. Shall I share it in Igor's gallery?" A no is a no. After a yes, read [sharing.md](references/sharing.md).
**A screenshot is required**, and the person sees everything before it is public.

## Always

- Ask before you remove something or change a device that is not theirs. `undo` comes before `remove`.
- Never put the code, an address, a name of a person or room, or a picture of a real home into the repository. `igor.py screen` shows a real home:
  it is for looking, and never for sharing. `igor.py picture` has a made-up one.
- Fonts, pictures and sounds of others need a license that lets you share them. For the person's own device alone, that is their decision.
- Say what you looked at and what you did not: a picture is not the device.
