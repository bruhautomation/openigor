# Managing Igor from another app

Igor Hub answers other apps on Home Assistant's own app network, at port 8097. Every request carries
`Authorization: Bearer <key>`; the key is its option `brain_key`, which the Supervisor shows to apps
that may manage others. Bodies and answers are JSON. A refusal is `{"error": "a sentence"}`.

## Devices

- `GET /api/devices`: every device with `id`, `name`, `room`, `is` (its version, its settings `all` with their values and choices, `node`) and `why` when it cannot be reached.
- `GET /api/device/{id}`: one of them, asked now.
- `POST /api/apply` `{"devices": {"<id>": {"<setting>": value}}}`: changes settings, of many at once.
- `GET /api/house`, `POST /api/house` `{"set": {"<setting>": value}}`: the house settings, how the owner wants every device to be; `null` lets one go. They change no device by themselves: the page marks those that differ. Use `apply` to bring one back.
- `POST /api/name/{id}` `{"name": "Kitchen", "room": "<area id>"}`: its name and room.
- `POST /api/find/{id}`: it chimes or lights up, to tell which one it is.
- `POST /api/update/{id}`: brings it the newest Igor, and Igor OS where there is one to bring. It goes on when you stop waiting.
- `GET /api/screen/{id}`: a PNG of what its screen shows.
- `GET /api/new`, `POST /api/add` `{"id": "…", "room": "<area id>"}`: devices waiting to be added. 423 with `{"needs": "code"}` means that it belonged to a Home Assistant before: send the access code on its screen as `code` too. With `{"needs": "button"}` somebody holds a button on it for 5 seconds; follow `GET /api/mine/<id>` until `state` is `done`, then send `"held": true`.

## Panels

A panel is the pages a screen shows for a room. Several screens can share one.

- `GET /api/panels?things=0`: all panels: `id`, `name`, `theme`, `doc`, and `used`, the `node`s that show it.
- `POST /api/panels/text` `{"id": "…"}`: its layout as text (YAML).
- `POST /api/panels/save` `{"id": "…", "name": "…", "theme": "", "text": "<YAML>"}`: checks and keeps it; without `id` it is a new one. The screens change within seconds. A refusal names `page` and `part`.
- `POST /api/panels/picture` `{"id": "…", "page": 1, "w": 1280, "h": 800}`: a PNG; with `text` instead of `id`, of a layout that is not kept yet. Look at it before you save.
- `POST /api/panels/read` `{"text": "<YAML>"}`: the same layout as JSON, without keeping it.
- `POST /api/panels/uses` `{"id": "…"}`, or with `text`: every entity a layout shows or works, at any time of day.
- `POST /api/panels/before` `{"id": "…"}`: the layout that undo would bring back.
- `POST /api/panels/undo` `{"id": "…"}`: back to what was kept before. Twenty are kept.
- `POST /api/panels/give` `{"node": "…", "id": "…"}`: which panel a screen shows; an empty `id` for none.
- `POST /api/panels/starter` `{"room": "Kitchen"}`: a first layout made of what is in a room; it is not kept.
- `POST /api/panels/remove` `{"id": "…"}`: takes it away. Ask first.

Read a panel's text before you change it, change only what was asked, and keep the rest.

## Faces, themes and sounds

A face is a home screen or a screensaver, a theme the colors of everything. Each device keeps its own, and its settings choose
one: `home.style`, `saver.kind` and `night.saver` a face, `look.theme` a theme. Their ids begin with `own-`.

- `GET /api/guide/faces`, `/themes`, `/sounds`: how one is written. Read it before you write one.
- `GET /api/gallery`: what is there to choose from: `kind` (face, theme, sounds, panel), `id`, `name`, `about`. `GET /api/gallery/<kind>/<id>` is its `doc`, or the `text` of a panel.
- `GET /api/looks/<device>`: the faces and themes on a device. `GET /api/looks/<device>/<id>` is the `doc` of one and the names of its `files`.
- `POST /api/looks/<device>` `{"kind": "face", "id": "own-rings", "like": "rings"}`: brings it there, and does not choose it yet. `like` is one of the gallery, or one on the device: it has its files, such as fonts, and with a `doc` only these. The answer has what a theme wants set as `settings`. `{"id": "own-rings", "gone": true}` takes it away: ask first.
- `POST /api/looks/<device>/picture`, with the same and `show` (home, saver, night, weather, calendar), `at`, `w` and `h`: a PNG of how it would look there. Nothing changes.
- `POST /api/gallery/sounds/<id>` `{}`: brings a set of sounds to every device, and answers in `set` which setting is for which.
- `GET /api/sounds`, `POST /api/sounds` `{"name": "Ding", "wav": "<base64>"}`: sounds of the owner's own, for every device. The `id` is a choice for every setting of a sound.

## Wake words

`GET /api/words` lists the owner's own wake words: `takes` (recordings), `model` (there is one), `score` (how many of the
recordings it hears) and `job` (a training). `POST /api/words {"phrase": "Hey house"}` adds one and answers its `id`.
`POST /api/words/<id>/record {"device": "<id>"}` has a device chime, show the phrase and record three seconds: only do so while
somebody stands there and knows. `POST /api/words/<id>/train {}` asks the training computer (`trainer` is its name, or empty
when none is connected); `{"stop": true}` ends it. `POST /api/words/<id>/delete {}` deletes the recordings too: ask first. A finished
model is on every device by itself; the settings `voice.word` and `voice.word2` choose it.

## The layout

```yaml
room: Kitchen            # its name or area id
look: auto               # auto, gray, day, evening, night, medium or dark
bar:                     # tabs at the bottom of every page, 2 to 8
  - { name: Home, icon: mdi:home }
  - { name: Lights, page: Lights, icon: mdi:lightbulb }
pages:                   # up to 16, with up to 80 parts each
  - name: Home
    parts:
      - { kind: header, at: [58, 14, 1164, 76], name: Kitchen, date: true }
      - { kind: key, at: [58, 98, 260, 130], name: Dinner, run: scene.kitchen_dinner }
      - { kind: fader, at: [560, 98, 165, 446], of: light.kitchen_table, name: Table }
```

`at` is left, top, width and height on a page of 1280 by 800, whatever the screen. Leave 58 at the sides;
with tabs, parts end at 632. A page named like another with ` tall` after it is that page on a screen that
stands upright, in the same units. Parts drawn later are on top.

| kind | what it takes |
|---|---|
| `header` | `name`, `date: true`: the title, the date and the clock |
| `key` | `name`, `sub`, `icon`, `main: true`, `color`, `size`, `lamp`, and one of: `run: scene.x` or `script.x`; `page: Name`; `do: verb` with `of:` (and `with:`); `set: {light.x: 40}`; `match: [lights]`. `wait: 10` counts down first |
| `fader` | `of`: 1 to 12 of light, fan, media_player, cover, climate; `name`; `page` a tap on the name opens; `step` |
| `dial` | `of`: one of the same; `name`; `step` |
| `switches` | `of`: 1 to 6 of switch, input_boolean, light, fan; `names` |
| `blind` | `of`: a cover; `step` |
| `slide` | `of`: a lock or an alarm: slid, so that it is not done by accident |
| `thermostats` | `of`: 1 to 3 climates; `names`. At least 340 by 480 |
| `media` | `of`: one media_player; `name`; `step`. At least 340 by 170 |
| `weather` | `of`: a weather; `days`: 0 to 7. At least 260 by 170 |
| `calendar` | `of`: 1 to 8 calendars; `names`; `days`: 1 to 31. At least 260 by 170 |
| `cameras` | `of`: 1 to 8 cameras; `names` |
| `whites` | `of`: lights; buttons for tones of white |
| `chart` | `rooms`, `heating`, `weather`: temperatures over the day |
| `text` | `text`, `size`, `bold`, `align: middle` or `end`, `lines`, `color`. `{sensor.x}` in it shows a value; also `{room}`, `{clock}`, `{date}` |
| `icon` | `icon: mdi:sofa`, `color` |
| `box`, `circle`, `arc`, `line` | shapes: `round`, `look: raised` or `sunk`, `wide`, `color` |

`do` is one of toggle, on, off, play_pause, next, previous, stop, volume_up, volume_down, source, open, close,
press, lock, arm, send. `step` is 1, 5, 10, 20, 25 or 50: the percent a control goes in, also for a key with `do: volume_up` or
`volume_down`. Without it, the screen's own setting `touch.step` holds. Any part can have `when: {any: [entities]}` or `when: {none: [entities]}`: it shows
while one of them is on, or while none is. Colors are names (text, quiet, accent, main, key, plate, hole,
good, bad, heat, cool) or `"#rrggbb"`.

`controls:` beside `pages:` makes kinds of your own: `name: {box: [w, h], by: up, parts: [...]}`. `by` is up, down, left,
right, turn, tap or none. The parts are shapes and texts placed in the box; two values, like `[0, 120]`, are at 0 and at 100
percent, and `show` is on, off, held or gone. A part of that kind takes `at`, `name` and `of`; with `by: tap` also `run`,
`page`, `do` or `set`, and without `of` it is on while that is so. It keeps its shape. The gallery's panel `calm` is made that way.
