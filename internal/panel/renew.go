package panel

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bruhautomation/igor/internal/update"
	"github.com/bruhautomation/igor/internal/web"
)

// On a device are two things with a number each: Igor, and Igor OS under it. What it needs to get to the newest ones is
// the panel's business: usually Igor alone, and now and then Igor OS as well, which comes first and brings an Igor of its
// own. Where the app has no newer Igor OS to bring, it says that there is one.

// The parts of the changelog that are about what runs on a device.
const (
	igorPart = "### Igor"
	osPart   = "### Igor OS" // and its number, from Igor OS 1 on
)

// leg is one parcel on the way to the newest version.
type leg struct {
	Kind    string `json:"kind"`
	Version string `json:"version"`
	at      string
}

// wish is somebody having pressed Install in Home Assistant. The device forgets it when it starts again, and
// there may be another one to go.
type wish struct {
	since time.Time
	sent  int
}

const (
	settles = 5 * time.Minute // no device takes longer to make up its mind about a new system
	most    = 3               // parcels for one wish: one that does not run is not sent for ever
)

// changed is the newest version that has something new for Igor on the devices. One that is about the app alone is not
// offered to them.
func changed(news string) string {
	b, _ := os.ReadFile(news)
	v := ""
	for l := range strings.Lines(string(b)) {
		l = strings.TrimRight(l, "\r\n")
		if n, ok := strings.CutPrefix(l, "## "); ok {
			v = n
		} else if l == igorPart && v != "" {
			return v
		}
	}
	return ""
}

// newestOS is the newest Igor OS in the changelog. Before Igor OS 1 it had the number of the version it came with.
func newestOS(news string) string {
	b, _ := os.ReadFile(news)
	v := ""
	for l := range strings.Lines(string(b)) {
		l = strings.TrimRight(l, "\r\n")
		if n, ok := strings.CutPrefix(l, "## "); ok {
			v = n
		} else if n, ok := strings.CutPrefix(l, osPart+" "); ok {
			return n
		} else if l == osPart {
			return v
		}
	}
	return ""
}

// told is what the newest version for the devices brings them, in as many words as Home Assistant shows beside an update.
func told(news string) string {
	b, _ := os.ReadFile(news)
	const most = 250 // it takes 255 characters
	var out string
	in := false
	for l := range strings.Lines(string(b)) {
		l = strings.TrimRight(l, "\r\n")
		switch {
		case strings.HasPrefix(l, "#"):
			if in {
				return out
			}
			in = l == igorPart
		case in && strings.HasPrefix(l, "- **"):
			head, _, ok := strings.Cut(l[len("- **"):], "**")
			if head = strings.TrimRight(strings.TrimSpace(head), ".:") + "."; !ok {
				continue
			}
			if len([]rune(out))+len([]rune(head)) >= most {
				return out
			}
			out = strings.TrimSpace(out + " " + head)
		}
	}
	return out
}

// parcel is one that came with this app.
func (p *Panel) parcel(kind, of string) string {
	if p.Programs == "" || of == "" || strings.ContainsAny(of, `/\.`) {
		return ""
	}
	at := filepath.Join(p.Programs, kind+"-"+of+".igor")
	if _, err := os.Stat(at); err != nil {
		return ""
	}
	return at
}

// next is what to send a device now, and whether there is anything.
func (p *Panel) next(s *web.State) (leg, bool) {
	if s == nil || !s.Update.Can {
		return leg{}, false
	}
	if at := p.parcel(update.System, s.Update.Device); at != "" {
		if f, err := os.Open(at); err == nil {
			m, err := update.Look(f)
			f.Close()
			if err == nil && m.Kind == update.System && m.Device == s.Update.Device && update.Newer(m.Version, s.Update.System) {
				return leg{update.System, m.Version, at}, true
			}
		}
	}
	return p.program(s)
}

// program is the newer Igor for a device.
func (p *Panel) program(s *web.State) (leg, bool) {
	at := p.parcel(update.Program, s.Update.Arch)
	if at == "" || !update.Newer(p.Version, s.Version) || p.changed != "" && !update.Newer(p.changed, s.Version) {
		return leg{}, false
	}
	return leg{update.Program, p.Version, at}, true
}

// newerOS is the newest Igor OS there is for a device that has an older one, and whether this app can bring it one.
func (p *Panel) newerOS(s *web.State) (v string, brings bool) {
	if s == nil || !s.Update.Can || s.Update.App || s.Update.System == "" {
		return "", false
	}
	if n, ok := p.next(s); ok && n.Kind == update.System {
		return update.OSName(n.Version), true
	}
	if update.Newer(p.newOS, s.Update.System) {
		return p.newOS, false
	}
	return "", false
}

// bring sends a device the next parcel.
func (p *Panel) bring(ctx context.Context, f Found, n leg) error {
	b, err := os.Open(n.at)
	if err != nil {
		return errors.New("this app has no update for it")
	}
	defer b.Close()
	h := sha256.New()
	size, err := io.Copy(h, b)
	if err == nil {
		_, err = b.Seek(0, io.SeekStart)
	}
	if err != nil {
		return err
	}
	if err = p.send(ctx, f, io.NopCloser(b), size, hex.EncodeToString(h.Sum(nil))); err == nil && n.Kind == update.System {
		p.mu.Lock()
		p.based[f.ID] = time.Now()
		p.mu.Unlock()
	}
	return err
}

// settling is whether a device is still busy with what it was sent last.
func (p *Panel) settling(id string, u web.Update) bool {
	for _, w := range []string{"taking", "starting", "restarting"} {
		if strings.HasPrefix(u.Said, w) {
			return true
		}
	}
	if u.Said != "" {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	t, ok := p.based[id]
	return ok && time.Since(t) < settles
}

// wished is whether a device gets its next parcel without anybody at the page.
func (p *Panel) wished(id string, u web.Update, more bool) bool {
	busy := p.settling(id, u)
	p.mu.Lock()
	defer p.mu.Unlock()
	w, ok := p.wishes[id]
	if !ok && !u.Wants {
		return false
	}
	if !ok {
		w = &wish{since: time.Now()}
		p.wishes[id] = w
	}
	if !u.Wants && (!more && !busy || time.Since(w.since) > 4*settles) {
		delete(p.wishes, id)
		return false
	}
	if !more || busy || w.sent >= most {
		return false
	}
	w.sent++
	return true
}

// renew sends the next parcel, and says which one it was. The page asks again while there is more to come.
func (p *Panel) renew(w http.ResponseWriter, r *http.Request) {
	f, s, ok := p.reach(w, r)
	if !ok {
		return
	}
	n, ok := p.next(s)
	if !ok {
		http.Error(w, "There is nothing newer for it.", http.StatusConflict)
		return
	}
	if err := p.bring(context.WithoutCancel(r.Context()), f, n); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	slog.Info("An update was sent", "to", f.Name, "kind", n.Kind, "version", n.Version)
	answer(w, n)
}
