# What each test proves

`scripts/selftest.py` asks the running device over the network. It needs the device's address and its key, a
file called `web-key` in the state folder. Give the key as a file, never on the command line or in the log.

```
python skills/add-a-device/scripts/selftest.py --at 192.0.2.7 --key <file> --device devices/<id>
```

It measures what can be measured, asks the person about the rest, and writes `devices/<id>/tests/<date>.md`.
**A failed test stays on record.**

| Badge | Needs |
|---|---|
| screen | Right colors and way up, no tearing, dims and goes dark, frames under 17 ms |
| touch | Taps land within a few millimeters in all four corners |
| speaker | Clear when quiet and when loud, no gaps in 10 minutes |
| voice | The wake word and an answer from 3 meters, in quiet and over its own music |
| sensors | Each listed one follows the real thing |
| lights | The first light is where the front is, colors are right, listening and thinking look different |
| buttons | Each press, double press and hold does its job, by a real finger |
| battery-safe | Charges after a normal start, and stops when too warm, too cold or full |
| starts-alone | Three cold starts with nobody's help |

**Nobody is awake, or it is a home in use?** Leave out what makes a sound, and say so in the record. Never touch what works something real
in the house, such as an alarm, a lock or a heater.

Also worth an hour:

- **Add it again.** Remove it from Home Assistant, then add it in Igor Hub: by the code on its screen, or a held button. Its settings
  stay.
- **Move real amounts of data, both ways.** 700 KB or more, several times, compared by its sum. Pings pass on a
  radio that loses every long packet.
- Pull the network for a minute. It must come back by itself, and so must Home Assistant.
- Leave it alone overnight, then look at memory and at how often the program restarted.
