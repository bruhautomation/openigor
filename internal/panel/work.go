package panel

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/bruhautomation/igor/internal/kin"
	"github.com/bruhautomation/igor/internal/update"
	"github.com/bruhautomation/igor/internal/web"
)

// What the panel does by itself: it tells the devices about each other, and brings them new versions.

// house is what a device is told.
type house struct {
	kin.House
	Latest string    `json:"latest,omitempty"`
	News   string    `json:"news,omitempty"`   // what that brings
	OS     string    `json:"os,omitempty"`     // the newest Igor OS there is
	Brings bool      `json:"brings,omitempty"` // and whether this app has it for the device
	Rise   time.Time `json:"rise,omitzero"`
	Set    time.Time `json:"set,omitzero"`
	Zone   string    `json:"zone,omitempty"`
	Pages  struct {
		Port int    `json:"port,omitempty"`
		Key  string `json:"key,omitempty"`
	} `json:"pages"`
	Line struct {
		Port int    `json:"port"`
		Key  string `json:"key"`
	} `json:"line,omitzero"`
}

// Run looks after the devices until ctx is done.
func (p *Panel) Run(ctx context.Context) {
	for {
		p.round(ctx)
		select {
		case <-ctx.Done():
			return
		case <-p.kick:
			time.Sleep(300 * time.Millisecond) // there may be more to come
		case <-time.After(30 * time.Second):
		}
	}
}

func (p *Panel) state(ctx context.Context, f Found) (*web.State, error) {
	b, err := p.ask(ctx, f, http.MethodGet, "/api/state", nil)
	if err != nil {
		return nil, err
	}
	is := &web.State{}
	return is, json.Unmarshal(b, is)
}

func (p *Panel) round(ctx context.Context) {
	all, err := p.Find(ctx)
	if err != nil {
		return
	}
	known, is := map[string]Found{}, make([]*web.State, len(all))
	var wg sync.WaitGroup
	for i, f := range all {
		known[f.ID] = f
		wg.Go(func() { is[i], _ = p.state(ctx, f) })
	}
	wg.Wait()
	p.mu.Lock()
	if p.nodes == nil {
		p.nodes = map[string]string{}
	}
	for i, f := range all {
		if s := is[i]; s != nil && s.Node != "" {
			p.nodes[s.Node] = f.ID
		}
	}
	p.known = known
	p.own(all)
	key := p.kept.Kin
	p.mu.Unlock()
	h := house{}
	h.Key = key
	if p.Sun != nil {
		h.Rise, h.Set, h.Zone, _ = p.Sun(ctx)
	}
	var peers []kin.Peer
	for i, f := range all {
		if s := is[i]; s != nil && s.Kin > 0 && s.Node != "" {
			host := f.Address
			if a, _, err := net.SplitHostPort(host); err == nil {
				host = a
			}
			peers = append(peers, kin.Peer{ID: s.Node, Name: f.Name, Room: f.Room, Address: net.JoinHostPort(host, strconv.Itoa(s.Kin)), Mic: s.Mic, Speaker: s.Speaker})
		}
	}
	for i, f := range all {
		s := is[i]
		if s == nil || s.Kin == 0 { // it is away, or from before there was anything to tell
			continue
		}
		to := h
		n, more := p.next(s)
		to.Latest = s.Version // Home Assistant is told of an update only when this device gets something from it
		if more {
			to.Latest, to.News = p.Version, p.brings
		}
		if v, brings := p.newerOS(s); v != "" {
			to.OS, to.Brings = v, brings
		} else if s.Update.System != "" {
			to.OS = update.OSName(s.Update.System)
		}
		to.Peers = []kin.Peer{}
		for _, q := range peers {
			if q.ID != s.Node {
				to.Peers = append(to.Peers, q)
			}
		}
		to.Pages.Port, to.Pages.Key = p.paged(s.Node)
		if p.Pages != nil && !s.Alone {
			to.Line.Port, to.Line.Key = PagesPort, p.Pages.Key(s.Node)
		}
		wg.Go(func() { p.tell(ctx, f, to, s.Since) })
		wg.Go(func() { p.agree(ctx, f, s) })
		wg.Go(func() { p.share(ctx, f, s) })
		wg.Go(func() { p.tune(ctx, f, s.Sounds) })
		if p.wished(f.ID, s.Update, more) {
			wg.Go(func() {
				if err := p.bring(ctx, f, n); err != nil {
					slog.Warn("A new version could not be brought", "to", f.Name, "err", err)
				}
			})
		}
	}
	wg.Wait()
}

// tell sends it when something changed, and once in a while anyway.
// tell says it once, and again to a device that has started anew since.
func (p *Panel) tell(ctx context.Context, f Found, h house, since int64) {
	b, _ := json.Marshal(h)
	b = strconv.AppendInt(b, since, 10)
	p.mu.Lock()
	same := p.told[f.ID] == string(b) && time.Since(p.when[f.ID]) < 10*time.Minute
	p.mu.Unlock()
	if same {
		return
	}
	if _, err := p.ask(ctx, f, http.MethodPost, "/api/house", h); err != nil {
		slog.Warn("A device did not hear about the house", "device", f.Name, "err", err)
		return
	}
	p.mu.Lock()
	p.told[f.ID], p.when[f.ID] = string(b), time.Now()
	p.mu.Unlock()
}

// fresh says what there is to say about its version.
func (p *Panel) fresh(o *one) {
	if n, ok := p.next(o.Is); ok {
		o.Newer = n.Version
	}
	if o.Is != nil && o.Is.Update.Can {
		n, _ := p.program(o.Is)
		o.Igor = n.Version
	}
	v, brings := p.newerOS(o.Is)
	o.OS, o.Behind = v, v != "" && !brings
	p.mu.Lock()
	o.Going = p.going[o.ID]
	p.mu.Unlock()
}

// send passes a new version on as it comes. What it is, the device finds out and checks.
func (p *Panel) send(ctx context.Context, f Found, body io.Reader, size int64, sum string) error {
	p.mu.Lock()
	if p.going[f.ID] != "" {
		p.mu.Unlock()
		return errors.New("one is on its way already")
	}
	p.going[f.ID] = "sending"
	key := p.kept.Keys[f.ID]
	p.mu.Unlock()
	defer func() { p.mu.Lock(); delete(p.going, f.ID); p.mu.Unlock() }()
	q, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+f.Address+"/api/update", body)
	if err != nil {
		return err
	}
	q.ContentLength = size
	q.Header.Set("X-Igor", "1")
	q.Header.Set("Content-Type", "application/octet-stream")
	if sum != "" {
		q.Header.Set("X-Igor-Sum", sum)
	}
	q.AddCookie(&http.Cookie{Name: "igor", Value: key})
	resp, err := p.slow.Do(q)
	if err != nil {
		return errors.New("it stopped answering while the new version was sent")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(io.LimitReader(resp.Body, 300))
		return errors.New(strings.TrimSpace(string(b)))
	}
	slog.Info("A new version was sent", "to", f.Name)
	return nil
}

// reach finds a device that answers; it says so when there is none.
func (p *Panel) reach(w http.ResponseWriter, r *http.Request) (f Found, s *web.State, ok bool) {
	if f, ok = p.device(r.PathValue("id")); !ok {
		http.NotFound(w, r)
		return
	}
	s, err := p.state(r.Context(), f)
	if err != nil {
		http.Error(w, f.Name+": "+err.Error(), http.StatusBadGateway)
		return f, nil, false
	}
	return f, s, true
}

// look is one device again, without its settings: to follow an update.
func (p *Panel) look(w http.ResponseWriter, r *http.Request) {
	if f, s, ok := p.reach(w, r); ok {
		s.Groups = nil
		o := one{ID: f.ID, Name: f.Name, Room: f.Room, Area: f.Area, Address: f.Address, Is: s}
		p.fresh(&o)
		answer(w, o)
	}
}

func (p *Panel) system(w http.ResponseWriter, r *http.Request) {
	f, s, ok := p.reach(w, r)
	if !ok {
		return
	}
	if !s.Update.Can {
		http.Error(w, "It takes no updates over the network yet.", http.StatusConflict)
		return
	}
	body, size, sum := io.Reader(r.Body), r.ContentLength, ""
	// A small device wants to know the sum before; a whole system is too large to keep. Home Assistant passes a file on
	// without saying how large it is, so that is found out by reading.
	const small = 16 << 20
	if size <= small {
		b, err := io.ReadAll(io.LimitReader(r.Body, small+1))
		if err != nil || size > 0 && int64(len(b)) != size {
			http.Error(w, "It did not arrive whole.", http.StatusBadRequest)
			return
		}
		if body = bytes.NewReader(b); len(b) <= small {
			is := sha256.Sum256(b)
			size, sum = int64(len(b)), hex.EncodeToString(is[:])
		} else {
			body = io.MultiReader(body, r.Body)
		}
	}
	if err := p.send(r.Context(), f, body, size, sum); err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
	}
}

// name gives a device another name and room, in Home Assistant and on itself.
func (p *Panel) name(w http.ResponseWriter, r *http.Request) {
	var q struct{ Name, Room string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 2000)).Decode(&q) != nil {
		http.Error(w, "That could not be read.", http.StatusBadRequest)
		return
	}
	q.Name = strings.Join(strings.Fields(q.Name), " ")
	if q.Name == "" || len(q.Name) > 60 || len(q.Room) > 100 {
		http.Error(w, "A name of up to 60 letters is needed.", http.StatusBadRequest)
		return
	}
	f, ok := p.device(r.PathValue("id"))
	if !ok || p.Rename == nil {
		http.NotFound(w, r)
		return
	}
	room, err := p.Rename(r.Context(), f.ID, q.Name, q.Room)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	if _, err := p.ask(r.Context(), f, http.MethodPost, "/api/set", map[string]any{"set": map[string]any{"device.name": q.Name, "device.room": room}}); err != nil {
		http.Error(w, fmt.Sprintf("Home Assistant has the new name, but the device does not: %v.", err), http.StatusBadGateway)
	}
}
