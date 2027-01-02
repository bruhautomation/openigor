package ui

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/bruhautomation/igor/internal/setup"
)

// The Wi-Fi page shows the network, and leads to another one and back.
func TestWifi(t *testing.T) {
	for _, size := range [][2]int{{1280, 800}, {800, 1280}, {1024, 600}, {480, 480}} {
		b := newBench(t, size[0], size[1])
		var did []string
		var got setup.Choice
		is := setup.Wifi{Link: setup.Link{Name: "Home", Signal: -48, MHz: 2462, Address: "192.0.2.40"}}
		b.Do.Net = func(what string, c setup.Choice) {
			if what != "" {
				did, got = append(did, what), c
				return
			}
			w := is
			b.Wifi = &w
		}
		b.run(6 * time.Second)
		b.open("wifi")
		b.run(2 * time.Second)
		b.shoot("wifi")
		has := func(id string) bool {
			for _, p := range b.sets.parts {
				if p.id == id {
					return true
				}
			}
			return false
		}
		if b.group != "wifi" || !has("networks") || !has("rejoin") || has("near0") {
			t.Fatalf("%v: the page is not as it should be", size)
		}
		b.setTap("networks")
		if fmt.Sprint(did) != "[look]" {
			t.Fatalf("%v: it did %v", size, did)
		}
		is.Near = []setup.Network{{Name: "Home", Signal: -48, Lock: true}, {Name: "Café guests", Signal: -60}, {Name: "Upstairs", Signal: -70, Lock: true}}
		b.run(3 * time.Second)
		b.shoot("wifi-networks")
		b.setTap("near2")
		if b.typing == nil || b.typing.net.name != "Upstairs" {
			t.Fatalf("%v: no password is asked for", size)
		}
		b.Setting(setup.State{Power: true, Wifi: true}) // what root says meanwhile does not put the keyboard away
		if b.typing == nil {
			t.Fatalf("%v: the keyboard is gone", size)
		}
		b.unwrite()
		b.run(time.Second)
		if b.setting.to != 1 || b.group != "wifi" {
			t.Errorf("%v: closing the keyboard left the settings", size)
		}
		b.setTap("near2")
		b.typing.text = []rune("long enough")
		b.answered()
		if fmt.Sprint(did) != "[look join]" || got.Name != "Upstairs" || got.Password != "long enough" || b.typing != nil {
			t.Errorf("%v: it did %v with %v", size, did, got.Name)
		}
		is = setup.Wifi{Link: is.Link, Near: is.Near, Trouble: "The password for “Upstairs” was not right."}
		b.run(3 * time.Second)
		b.shoot("wifi-trouble")
		if !has("trouble") {
			t.Errorf("%v: nobody is told what went wrong", size)
		}
		b.setTap("rejoin")
		if len(did) != 2 {
			t.Errorf("%v: one touch was enough", size)
		}
		b.setTap("rejoin")
		if fmt.Sprint(did) != "[look join again]" {
			t.Errorf("%v: it did %v", size, did)
		}
		// Who comes for a part of a page finds that part.
		b.open("bluetooth")
		b.run(time.Second)
		if b.group != "wifi" {
			t.Errorf("%v: Bluetooth led to %s", size, b.group)
		}
	}
}

// A system that cannot change the network says so, and does not leave the page out.
func TestWifiBehind(t *testing.T) {
	for _, size := range [][2]int{{1280, 800}, {800, 1280}, {480, 480}} {
		b := newBench(t, size[0], size[1])
		b.Behind = true
		b.run(6 * time.Second)
		b.open("wifi")
		b.run(2 * time.Second)
		b.shoot("wifi-behind")
		if !b.hasPart("wifi") || !slices.ContainsFunc(b.sets.parts, func(p part) bool { return p.id == "behind" }) {
			t.Errorf("%v: nobody is told why", size)
		}
		if slices.ContainsFunc(b.sets.parts, func(p part) bool { return p.id == "rejoin" || p.id == "networks" }) {
			t.Errorf("%v: it offers what it cannot do", size)
		}
	}
}

// About tells Igor from the system under it, and only where there are two.
func TestTwoVersions(t *testing.T) {
	for _, size := range [][2]int{{1280, 800}, {800, 1280}, {480, 480}} {
		for _, system := range []string{"", "1"} {
			b, seen := newBench(t, size[0], size[1]), map[string]bool{}
			b.System, b.IgorIs, b.SystemIs = system, "Up to date", "Update needed"
			b.run(6 * time.Second)
			b.open("about")
			for at := 0; at < 1600; at += 100 { // down the page, as far as it goes
				b.roll = float64(at)
				b.run(time.Second)
				for _, p := range b.sets.parts {
					if p.id == "two" && !seen["two"] {
						b.run(time.Second)
						b.shoot("two-versions")
					}
					seen[p.id] = true
				}
			}
			two := system != ""
			if !seen["aboutIgor"] || seen["aboutIgor OS"] != two || seen["two"] != two {
				t.Errorf("%v: with system %q it shows %v", size, system, seen)
			}
		}
	}
}
