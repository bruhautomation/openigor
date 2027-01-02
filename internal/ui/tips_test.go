package ui

import (
	"image"
	"strings"
	"testing"
	"time"

	"github.com/bruhautomation/igor/internal/hw"
	"github.com/bruhautomation/igor/internal/settings"
)

func (b *bench) part(id string) *part {
	for i := range b.sets.parts {
		if b.sets.parts[i].id == id {
			return &b.sets.parts[i]
		}
	}
	return nil
}

// Every setting that has a row has its explanation behind an i, all of it on the glass, and a touch puts it away.
func TestSettingTips(t *testing.T) {
	for _, size := range [][2]int{{1280, 800}, {800, 1280}, {960, 480}, {480, 480}} {
		b := newBench(t, size[0], size[1])
		b.run(6 * time.Second)
		seen := map[string]bool{}
		for _, g := range settings.Pages {
			b.open(g.ID)
			b.run(700 * time.Millisecond)
			for at := 0.; ; at += float64(b.h) / 3 {
				b.roll = min(at, b.rollMost)
				b.run(100 * time.Millisecond)
				for _, d := range b.Set.Defs() {
					p := b.part("i:" + d.Key)
					if p == nil || seen[d.Key] || p.r.Dy() < int(70*b.u) || p.r.Min.Y < int(27*b.u) || p.r.Max.Y > b.h-int(27*b.u) {
						continue
					}
					seen[d.Key] = true
					was, x, y := b.Set.Get(d.Key), (p.r.Min.X+p.r.Max.X)/2, (p.r.Min.Y+p.r.Max.Y)/2
					b.tap(x, y)
					b.run(100 * time.Millisecond)
					tip := b.part("tip")
					if tip == nil || !strings.HasPrefix(tip.key, d.Tip()) {
						t.Fatalf("%v: %s does not show its explanation", size, d.Key)
					}
					if glass := image.Rect(0, 0, b.w, b.h); !tip.r.In(glass) || tip.r.Overlaps(p.r.Inset(int(8*b.u))) {
						t.Errorf("%v: %s is explained at %v, its i is at %v", size, d.Key, tip.r, p.r)
					}
					if d.Key == "saver.kind" || d.Key == "sound.level" || d.Key == "gesture.top" {
						b.shoot("tip-" + d.Key)
					}
					b.tap(x, y)
					b.run(100 * time.Millisecond)
					if b.part("tip") != nil || b.typing != nil || b.unfold != "" || b.Set.Get(d.Key) != was {
						t.Fatalf("%v: %s: a second touch does more, or less, than put it away", size, d.Key)
					}
				}
				if at >= b.rollMost {
					break
				}
			}
			for _, sec := range g.Parts {
				for _, d := range b.Set.Defs() {
					if d.Section() == sec.ID && b.offers(d) && !seen[d.Key] {
						t.Errorf("%v: %s has no i", size, d.Key)
					}
				}
			}
		}
	}
}

// What is under an explanation is not pressed through it, and it goes when the page is moved or left.
func TestTipCovers(t *testing.T) {
	b := newBench(t, 1280, 800)
	b.run(6 * time.Second)
	show := func() *part {
		b.open("sound")
		b.run(700 * time.Millisecond)
		p := b.part("i:sound.level")
		b.tap((p.r.Min.X+p.r.Max.X)/2, (p.r.Min.Y+p.r.Max.Y)/2)
		b.run(100 * time.Millisecond)
		if p = b.part("tip"); p == nil {
			t.Fatal("no explanation")
		}
		return p
	}
	all := func() (out []any) {
		for _, d := range b.Set.Defs() {
			out = append(out, b.Set.Get(d.Key))
		}
		return
	}
	p, was := show(), all()
	b.tap(p.r.Min.X+p.r.Dx()/2, p.r.Max.Y-4)
	b.run(100 * time.Millisecond)
	for i, v := range all() {
		if v != was[i] {
			t.Errorf("%s was set through the explanation", b.Set.Defs()[i].Key)
		}
	}
	if b.part("tip") != nil {
		t.Error("a touch on it leaves it there")
	}
	show()
	b.drag(900, 700, 900, 400, 8, true)
	b.run(100 * time.Millisecond)
	if b.part("tip") != nil {
		t.Error("it stays while the page is moved")
	}
	show()
	b.open("night")
	b.run(100 * time.Millisecond)
	if b.part("tip") != nil {
		t.Error("it stays on another page")
	}
	// A slider can still be taken where its i is.
	b.open("sound")
	b.run(700 * time.Millisecond)
	i, v := b.part("i:sound.level").r, b.Set.Num("sound.level")
	b.finger(hw.Down, i.Min.X+20, i.Min.Y+20)
	b.finger(hw.Move, i.Min.X+300, i.Min.Y+20)
	b.finger(hw.Up, i.Min.X+300, i.Min.Y+20)
	b.run(100 * time.Millisecond)
	if b.Set.Num("sound.level") == v || b.part("tip") != nil {
		t.Error("the slider does not follow a finger that began on the i")
	}
}
