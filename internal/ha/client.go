// Package ha is the device's two lines to Home Assistant: the one every ESPHome device has, by which
// Home Assistant finds it, controls it and talks with it; and, once somebody signed in, Home
// Assistant's own, for photos and the weather.
package ha

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"

	"github.com/bruhautomation/igor/internal/settings"
)

// access is a sign-in as it is kept.
type access struct {
	URL      string `json:"url"`
	ClientID string `json:"client_id"`
	Refresh  string `json:"refresh_token"`
	Key      string `json:"key,omitempty"` // instead of a sign-in: what Igor Hub lets this device in with
}

// Client is the signed-in line. It keeps itself connected.
type Client struct {
	path string
	http *http.Client

	mu      sync.Mutex
	acc     access
	token   string
	until   time.Time
	conn    *websocket.Conn
	next    int
	waiting map[int]chan answer
	events  map[int]func(json.RawMessage)
	kick    chan struct{}

	// Up is told when the line comes and goes.
	Up func(bool)
}

type answer struct {
	Result json.RawMessage
	Err    error
}

// NewClient reads the sign-in kept in dir.
func NewClient(dir string) *Client {
	c := &Client{path: filepath.Join(dir, "home-assistant.json"), http: &http.Client{Timeout: 60 * time.Second, Transport: &http.Transport{DialContext: Dial, IdleConnTimeout: time.Minute}}, kick: make(chan struct{}, 1), Up: func(bool) {}}
	if b, err := os.ReadFile(c.path); err == nil {
		_ = json.Unmarshal(b, &c.acc)
	}
	return c
}

// Base is Home Assistant's address, or "" before somebody signed in.
func (c *Client) Base() string { c.mu.Lock(); defer c.mu.Unlock(); return c.acc.URL }

func (c *Client) grant(base string, form url.Values) (access, string, time.Time, error) {
	resp, err := c.http.PostForm(base+"/auth/token", form)
	if err != nil {
		return access{}, "", time.Time{}, err
	}
	defer resp.Body.Close()
	var t struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		In      int    `json:"expires_in"`
		Error   string `json:"error"`
	}
	_ = json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&t)
	if resp.StatusCode != http.StatusOK || t.Access == "" {
		if t.Error != "" && resp.StatusCode < 500 {
			return access{}, "", time.Time{}, fmt.Errorf("%w: %s", errRefused, t.Error)
		}
		return access{}, "", time.Time{}, fmt.Errorf("Home Assistant said %s", resp.Status)
	}
	return access{URL: base, ClientID: form.Get("client_id"), Refresh: t.Refresh}, t.Access, time.Now().Add(time.Duration(t.In)*time.Second - 2*time.Minute), nil
}

var errRefused = errors.New("Home Assistant no longer takes this sign-in")

// SignIn trades the code Home Assistant gave the browser for a sign-in of the device's own.
func (c *Client) SignIn(base, clientID, code string) error {
	base = strings.TrimRight(base, "/")
	acc, token, until, err := c.grant(base, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "client_id": {clientID}})
	if err != nil {
		return err
	}
	b, _ := json.Marshal(acc)
	if err := settings.Write(c.path, b); err != nil {
		return err
	}
	c.mu.Lock()
	c.acc, c.token, c.until = acc, token, until
	conn := c.conn
	c.mu.Unlock()
	if conn != nil {
		conn.Close()
	}
	select {
	case c.kick <- struct{}{}:
	default:
	}
	return nil
}

// Given is Igor Hub saying that it passes on what the device asks Home Assistant, so that nobody has to
// sign it in. A sign-in somebody made is kept. An empty key takes back what was given.
func (c *Client) Given(base, key string) error {
	c.mu.Lock()
	if c.acc.Refresh != "" || c.acc.URL == base && c.acc.Key == key || key == "" && c.acc.Key == "" {
		c.mu.Unlock()
		return nil
	}
	acc := access{URL: base, Key: key}
	if key == "" {
		acc = access{}
	}
	b, _ := json.Marshal(acc)
	if err := settings.Write(c.path, b); err != nil {
		c.mu.Unlock()
		return err
	}
	c.acc, c.token = acc, ""
	conn := c.conn
	c.mu.Unlock()
	if conn != nil {
		conn.Close()
	}
	select {
	case c.kick <- struct{}{}:
	default:
	}
	return nil
}

func (c *Client) bearer() (access, string, error) {
	c.mu.Lock()
	acc, token, until := c.acc, c.token, c.until
	c.mu.Unlock()
	if acc.URL == "" {
		return acc, "", errors.New("nobody signed in to Home Assistant yet")
	}
	if acc.Key != "" {
		return acc, acc.Key, nil
	}
	if token != "" && time.Now().Before(until) {
		return acc, token, nil
	}
	_, token, until, err := c.grant(acc.URL, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {acc.Refresh}, "client_id": {acc.ClientID}})
	if err != nil {
		return acc, "", err
	}
	c.mu.Lock()
	c.token, c.until = token, until
	c.mu.Unlock()
	return acc, token, nil
}

// Run keeps the line up until ctx is done.
func (c *Client) Run(ctx context.Context) {
	wait := time.Second
	for ctx.Err() == nil {
		began := time.Now()
		err := c.once(ctx)
		if time.Since(began) > time.Minute {
			wait = time.Second
		}
		if errors.Is(err, errRefused) { // asking again would only get the device banned
			wait = time.Hour
		}
		if c.Base() != "" {
			slog.Info("No line to Home Assistant", "why", err, "again in", wait)
		} else {
			wait = time.Hour
		}
		select {
		case <-ctx.Done():
		case <-c.kick:
			wait = time.Second
		case <-time.After(wait):
			wait = min(wait*2, 30*time.Second)
		}
	}
}

func (c *Client) once(ctx context.Context) error {
	acc, token, err := c.bearer()
	if err != nil {
		return err
	}
	d := websocket.Dialer{HandshakeTimeout: 10 * time.Second, NetDialContext: Dial}
	conn, _, err := d.DialContext(ctx, "ws"+strings.TrimPrefix(acc.URL, "http")+"/api/websocket", nil)
	if err != nil {
		return err
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close() })
	defer stop()
	conn.SetReadLimit(16 << 20)
	_ = conn.SetReadDeadline(time.Now().Add(20 * time.Second))
	var m struct {
		Type string `json:"type"`
	}
	if err := conn.ReadJSON(&m); err != nil {
		return err
	}
	if err := conn.WriteJSON(map[string]string{"type": "auth", "access_token": token}); err != nil {
		return err
	}
	if err := conn.ReadJSON(&m); err != nil {
		return err
	}
	if m.Type != "auth_ok" {
		return errRefused
	}
	c.mu.Lock()
	c.conn, c.next, c.waiting, c.events = conn, 0, map[int]chan answer{}, map[int]func(json.RawMessage){}
	c.mu.Unlock()
	defer func() {
		c.mu.Lock()
		c.conn = nil
		for _, w := range c.waiting {
			w <- answer{Err: errors.New("the line to Home Assistant went")}
		}
		c.waiting = nil
		c.mu.Unlock()
		c.Up(false)
	}()
	go c.Up(true)
	go func() {
		t := time.NewTicker(25 * time.Second)
		defer t.Stop()
		for range t.C {
			c.mu.Lock()
			if c.conn != conn {
				c.mu.Unlock()
				return
			}
			c.next++
			_ = conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			_ = conn.WriteJSON(map[string]any{"id": c.next, "type": "ping"})
			c.mu.Unlock()
		}
	}()
	for {
		_ = conn.SetReadDeadline(time.Now().Add(time.Minute))
		var r struct {
			ID      int             `json:"id"`
			Type    string          `json:"type"`
			Success bool            `json:"success"`
			Result  json.RawMessage `json:"result"`
			Event   json.RawMessage `json:"event"`
			Error   struct {
				Message string `json:"message"`
			} `json:"error"`
		}
		if err := conn.ReadJSON(&r); err != nil {
			return err
		}
		c.mu.Lock()
		w, ev := c.waiting[r.ID], c.events[r.ID]
		if r.Type == "result" {
			delete(c.waiting, r.ID)
		}
		c.mu.Unlock()
		switch {
		case r.Type == "result" && w != nil:
			a := answer{Result: r.Result}
			if !r.Success {
				a.Err = errors.New(r.Error.Message)
			}
			w <- a
		case r.Type == "event" && ev != nil:
			ev(r.Event)
		}
	}
}

// Call asks Home Assistant one thing. on, when it is given, is told what follows.
func (c *Client) Call(ctx context.Context, cmd map[string]any, on func(json.RawMessage)) (json.RawMessage, error) {
	w := make(chan answer, 1)
	c.mu.Lock()
	if c.conn == nil {
		c.mu.Unlock()
		return nil, errors.New("no line to Home Assistant")
	}
	c.next++
	id := c.next
	cmd["id"] = id
	c.waiting[id] = w
	if on != nil {
		c.events[id] = on
	}
	_ = c.conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
	err := c.conn.WriteJSON(cmd)
	c.mu.Unlock()
	if err != nil {
		return nil, err
	}
	ctx, done := context.WithTimeout(ctx, 30*time.Second)
	defer done()
	select {
	case a := <-w:
		return a.Result, a.Err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// Media is an entry of Home Assistant's media browser.
type Media struct {
	Title    string  `json:"title"`
	ID       string  `json:"media_content_id"`
	Kind     string  `json:"media_content_type"`
	Folder   bool    `json:"can_expand"`
	Children []Media `json:"children"`
}

// Photos lists the pictures in a folder of Home Assistant's media, and in those inside it.
func (c *Client) Photos(ctx context.Context, folder string) (out []string, err error) {
	root := strings.Trim(folder, "/ ")
	if !strings.HasPrefix(root, "media-source:") {
		root = strings.TrimRight("media-source://media_source/local/"+root, "/")
	}
	todo := []string{root}
	for n := 0; len(todo) > 0 && n < 200 && len(out) < 20000; n++ {
		at := todo[0]
		todo = todo[1:]
		b, err := c.Call(ctx, map[string]any{"type": "media_source/browse_media", "media_content_id": at}, nil)
		if err != nil {
			if n == 0 {
				return nil, err
			}
			continue
		}
		var m Media
		if err := json.Unmarshal(b, &m); err != nil {
			return out, err
		}
		for _, k := range m.Children {
			switch {
			case strings.HasPrefix(k.Title, "."):
			case k.Folder:
				todo = append(todo, k.ID)
			case k.Kind == "image/jpeg" || k.Kind == "image/png":
				out = append(out, k.ID)
			}
		}
	}
	return out, nil
}

// Fetch gets what a media source entry stands for.
func (c *Client) Fetch(ctx context.Context, id string) ([]byte, error) {
	b, err := c.Call(ctx, map[string]any{"type": "media_source/resolve_media", "media_content_id": id}, nil)
	if err != nil {
		return nil, err
	}
	var r struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.Full(r.URL), nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("a photo could not be fetched: %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 40<<20))
}

// Full makes one of Home Assistant's own addresses whole.
func (c *Client) Full(u string) string {
	if !strings.HasPrefix(u, "/") {
		return u
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.acc.Key != "" {
		return c.acc.URL + "/" + c.acc.Key + u
	}
	return c.acc.URL + u
}

// Through says whether Igor Hub passes everything on, and nobody signed this device in.
func (c *Client) Through() bool { c.mu.Lock(); defer c.mu.Unlock(); return c.acc.Key != "" }

// Hour and Day are pieces of a forecast.
type Hour struct {
	At   time.Time
	Sky  string
	Temp float64
	Rain float64 // the chance, percent
}
type Day struct {
	At        time.Time
	Sky       string
	High, Low float64
	Rain      float64
}

// Weather is what a weather entity says.
type Weather struct {
	Sky      string
	Temp     float64
	Unit     string
	Humidity float64
	Wind     float64
	WindUnit string
	Hours    []Hour
	Days     []Day
}

// Weather follows a weather entity for as long as the line lasts.
func (c *Client) Weather(ctx context.Context, entity string, tell func(Weather)) error {
	var mu sync.Mutex
	var w Weather
	num := func(m map[string]any, k string) float64 { v, _ := m[k].(float64); return v }
	str := func(m map[string]any, k string) string { v, _ := m[k].(string); return v }
	state := func(s string, a map[string]any) {
		if s != "" {
			w.Sky = s
		}
		for k, to := range map[string]*float64{"temperature": &w.Temp, "humidity": &w.Humidity, "wind_speed": &w.Wind} {
			if _, ok := a[k]; ok {
				*to = num(a, k)
			}
		}
		if u := str(a, "temperature_unit"); u != "" {
			w.Unit = u
		}
		if u := str(a, "wind_speed_unit"); u != "" {
			w.WindUnit = u
		}
	}
	_, err := c.Call(ctx, map[string]any{"type": "subscribe_entities", "entity_ids": []string{entity}}, func(b json.RawMessage) {
		type ent struct {
			S string         `json:"s"`
			A map[string]any `json:"a"`
		}
		var e struct {
			A map[string]ent `json:"a"`
			C map[string]struct {
				Plus ent `json:"+"`
			} `json:"c"`
		}
		if json.Unmarshal(b, &e) != nil {
			return
		}
		mu.Lock()
		if n, ok := e.A[entity]; ok {
			state(n.S, n.A)
		}
		if n, ok := e.C[entity]; ok {
			state(n.Plus.S, n.Plus.A)
		}
		now := w
		mu.Unlock()
		tell(now)
	})
	if err != nil {
		return err
	}
	for _, kind := range []string{"daily", "hourly"} {
		_, err := c.Call(ctx, map[string]any{"type": "weather/subscribe_forecast", "entity_id": entity, "forecast_type": kind}, func(b json.RawMessage) {
			var e struct {
				Forecast []map[string]any `json:"forecast"`
			}
			if json.Unmarshal(b, &e) != nil {
				return
			}
			mu.Lock()
			var hours []Hour
			var days []Day
			for _, f := range e.Forecast {
				at, _ := time.Parse(time.RFC3339, str(f, "datetime"))
				if kind == "daily" {
					days = append(days, Day{at, str(f, "condition"), num(f, "temperature"), num(f, "templow"), num(f, "precipitation_probability")})
				} else {
					hours = append(hours, Hour{at, str(f, "condition"), num(f, "temperature"), num(f, "precipitation_probability")})
				}
			}
			if kind == "daily" {
				w.Days = days
			} else {
				w.Hours = hours
			}
			now := w
			mu.Unlock()
			tell(now)
		})
		if err != nil { // some weather has only one of the two
			slog.Info("No such forecast", "kind", kind, "why", err)
		}
	}
	return nil
}

// Zone is Home Assistant's time zone.
func (c *Client) Zone(ctx context.Context) string {
	b, err := c.Call(ctx, map[string]any{"type": "get_config"}, nil)
	if err != nil {
		return ""
	}
	var v struct {
		Zone string `json:"time_zone"`
	}
	_ = json.Unmarshal(b, &v)
	return v.Zone
}

// Stream is where a camera's video is to be had.
func (c *Client) Stream(ctx context.Context, camera string) (string, error) {
	b, err := c.Call(ctx, map[string]any{"type": "camera/stream", "entity_id": camera, "format": "hls"}, nil)
	if err != nil {
		return "", err
	}
	var r struct {
		URL string `json:"url"`
	}
	if err := json.Unmarshal(b, &r); err != nil || r.URL == "" {
		return "", errors.New("it is not streamed")
	}
	return c.Full(r.URL), nil
}

// own is what Home Assistant calls the device with this hardware address, for itself.
func (c *Client) own(ctx context.Context, mac string) (string, error) {
	var devices []struct {
		ID    string     `json:"id"`
		Conns [][]string `json:"connections"`
	}
	b, err := c.Call(ctx, map[string]any{"type": "config/device_registry/list"}, nil)
	if err == nil {
		err = json.Unmarshal(b, &devices)
	}
	if err != nil {
		return "", err
	}
	for _, d := range devices {
		for _, k := range d.Conns {
			if len(k) == 2 && k[0] == "mac" && strings.EqualFold(k[1], mac) {
				return d.ID, nil
			}
		}
	}
	return "", errors.New("Home Assistant does not have this device")
}

type area struct {
	ID   string `json:"area_id"`
	Name string `json:"name"`
}

func (c *Client) areas(ctx context.Context) (out []area, err error) {
	b, err := c.Call(ctx, map[string]any{"type": "config/area_registry/list"}, nil)
	if err == nil {
		err = json.Unmarshal(b, &out)
	}
	return out, err
}

// Rooms are the names of the rooms Home Assistant has.
func (c *Client) Rooms(ctx context.Context) (out []string, err error) {
	all, err := c.areas(ctx)
	for _, a := range all {
		out = append(out, a.Name)
	}
	slices.Sort(out)
	return out, err
}

// Rename tells Home Assistant what the device with this hardware address is called and which room it is in.
// A room it does not have yet is made.
func (c *Client) Rename(ctx context.Context, mac, name, room string) error {
	own, err := c.own(ctx, mac)
	if err != nil {
		return err
	}
	q := map[string]any{"type": "config/device_registry/update", "device_id": own, "name_by_user": name, "area_id": nil}
	if room != "" {
		all, err := c.areas(ctx)
		if err != nil {
			return err
		}
		is := area{}
		if i := slices.IndexFunc(all, func(a area) bool { return strings.EqualFold(a.Name, room) }); i >= 0 {
			is = all[i]
		} else if b, err := c.Call(ctx, map[string]any{"type": "config/area_registry/create", "name": room}, nil); err != nil {
			return err
		} else if err := json.Unmarshal(b, &is); err != nil {
			return err
		}
		q["area_id"] = is.ID
	}
	_, err = c.Call(ctx, q, nil)
	return err
}

// Title is the name of what the device with this hardware address plays, as Home Assistant knows it.
func (c *Client) Title(ctx context.Context, mac string) string {
	own, err := c.own(ctx, mac)
	if err != nil {
		return ""
	}
	var ents []struct {
		Entity string `json:"entity_id"`
		Device string `json:"device_id"`
	}
	b, err := c.Call(ctx, map[string]any{"type": "config/entity_registry/list"}, nil)
	if err != nil || json.Unmarshal(b, &ents) != nil {
		return ""
	}
	for _, e := range ents {
		if e.Device != own || !strings.HasPrefix(e.Entity, "media_player.") {
			continue
		}
		var states []struct {
			Entity string         `json:"entity_id"`
			Attr   map[string]any `json:"attributes"`
		}
		b, err = c.Call(ctx, map[string]any{"type": "get_states"}, nil)
		if err != nil || json.Unmarshal(b, &states) != nil {
			return ""
		}
		for _, s := range states {
			if s.Entity == e.Entity {
				t, _ := s.Attr["media_title"].(string)
				return t
			}
		}
	}
	return ""
}
