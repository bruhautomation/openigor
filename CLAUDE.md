# Igor

A voice assistant and wall panel system for Home Assistant, for hardware people already own. It is a whole system of
its own: it starts the device, joins the Wi-Fi, updates itself and goes back when an update does not work.

## Which way to go

- **Somebody wants Igor on a device** ("install Igor on the device I plugged in"): follow
  [skills/install-igor/SKILL.md](skills/install-igor/SKILL.md).
- **Their device is not in `devices/`, or has no `install.md`** ("can my old tablet run this?"): follow
  [skills/add-a-device/SKILL.md](skills/add-a-device/SKILL.md).
- **Which device is it, and what is known about it?** `python skills/add-a-device/scripts/whatis.py` asks what is plugged in, or
  `whatis.py <model number>` without it. It only reads. [docs/DEVICES.md](docs/DEVICES.md) lists the devices that are prepared, and
  those that cannot be done now.
- **Somebody wants it to look or sound different** ("make me a clock face", "put that theme from the gallery on my Echo", "share my
  face"): follow [skills/customize-igor/SKILL.md](skills/customize-igor/SKILL.md). Everything there is to choose from is in [gallery/](gallery/README.md).
- **"Share how it went with my device"**, or somebody stops, with or without success: follow
  [sharing.md](skills/add-a-device/references/sharing.md).
- **Bringing a report from an issue into the notes:** the last part of the same page.
- **What the pieces are called, and their numbers:** [docs/WHATS-WHAT.md](docs/WHATS-WHAT.md). Use these names in everything people read.
- **Changing the code:** read [docs/DESIGN.md](docs/DESIGN.md) first.
- **Releasing a version:** follow [docs/RELEASING.md](docs/RELEASING.md).

## Always

- The person may have no technical background. Do the work yourself, say what happens in plain words, ask for one thing at
  a time.
- Ask before a device is erased, with its name. Never write a preloader, `tee1`, `lk` or anything else a device cannot
  start without.
- Never put a password, a network's name, a serial number or a maker's software into the repository, an issue or a pull
  request. `backups/` is ignored by git: leave it that way.
- Shared code never learns a device's name. What is special about a device is in `devices/<id>/`, about its chip in
  `chips/<id>/`.
- Say what was tested and what was not.

## Building and testing

On Linux, or in WSL on Windows, with Go of the version in `go.mod`:

```
go test ./...
go run ./cmd/igorcheck devices/*
go run ./cmd/igord -sim 1280x720 -state /tmp/igor -models base/models -web :8099   # Igor in a window of the browser
tools/build amazon-biscuit out                                                     # an image for one kind of device
python3 tools/virtual.py --help                                                    # installs it on a device that is not there
```
