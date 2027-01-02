package ui

import (
	"strings"
	"testing"
	"time"
)

// The name and the room can be written on the screen, on any shape of it.
func TestWrites(t *testing.T) {
	for _, size := range [][2]int{{1280, 800}, {800, 1280}, {1024, 600}, {480, 480}} {
		b := newBench(t, size[0], size[1])
		told, asked := 0, 0
		b.Do.Named, b.Do.Rooms = func() { told++ }, func() { asked++; b.Rooms = []string{"Den", "Kitchen", "Lab", "Living room", "Play room"} }
		b.run(6 * time.Second)
		press := func(id string) {
			t.Helper()
			for _, p := range b.sets.parts {
				if p.id == id {
					b.tap((p.r.Min.X+p.r.Max.X)/2, (p.r.Min.Y+p.r.Max.Y)/2)
					b.run(100 * time.Millisecond)
					return
				}
			}
			t.Fatalf("%v: there is no %s", size, id)
		}
		write := func(text string) {
			t.Helper()
			for _, l := range text {
				id := map[rune]string{' ': "kspace", '<': "kback"}[l]
				for i, r := range letterKeys {
					if j := strings.IndexRune(r, l); j >= 0 {
						id = "k" + string(rune('0'+i)) + " " + string(rune('0'+j))
					}
				}
				press(id)
			}
		}
		open := func(key string) {
			b.OpenSettings("about")
			b.run(700 * time.Millisecond)
			p := b.part(key)
			if p == nil {
				t.Fatalf("%v: there is no %s", size, key)
			}
			b.tap(p.r.Max.X-p.r.Dx()/8, (p.r.Min.Y+p.r.Max.Y)/2) // on what it says: an i may be in the middle
			b.run(100 * time.Millisecond)
		}
		open("device.name")
		press("kback")
		press("ksave") // an empty name is none
		if b.typing == nil || b.Set.Str("device.name") != "Workshop" {
			t.Errorf("%v: an empty name was taken", size)
		}
		write("lab  panelx<")
		b.shoot("write-name")
		press("ksave")
		if is := b.Set.Str("device.name"); is != "Lab Panel" || b.typing != nil || told != 1 {
			t.Errorf("%v: the name is %q, told %d times", size, is, told)
		}
		open("device.home")
		if b.typing == nil || !b.typing.signs {
			t.Fatalf("%v: an address does not begin with digits", size)
		}
		for _, l := range "192.0.2.5" {
			for i, r := range signKeys {
				if j := strings.IndexRune(r, l); j >= 0 {
					press("k" + string(rune('0'+i)) + " " + string(rune('0'+j)))
				}
			}
		}
		b.shoot("write-home")
		press("ksave")
		if is := b.Set.Str("device.home"); is != "192.0.2.5" || told != 1 {
			t.Errorf("%v: the address is %q, told %d times", size, is, told)
		}
		open("device.room")
		b.shoot("write-room")
		press("roomLab")
		if b.Set.Str("device.room") != "Lab" || told != 2 || asked != 1 {
			t.Errorf("%v: the room is %q, told %d times", size, b.Set.Str("device.room"), told)
		}
		b.Signed = false
		open("device.room")
		write("attic")
		press("ksigns")
		b.shoot("write-signs")
		press("close")
		if b.Set.Str("device.room") != "Lab" || b.typing != nil {
			t.Errorf("%v: closing kept what was written", size)
		}
		open("device.room")
		write("attic")
		press("ksave")
		if b.Set.Str("device.room") != "Attic" || told != 2 {
			t.Errorf("%v: the room is %q, told %d times", size, b.Set.Str("device.room"), told)
		}
	}
}
