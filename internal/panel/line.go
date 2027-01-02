package panel

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httputil"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

// Line passes on what the devices ask Home Assistant: photos, calendars, the weather, cameras. So nobody has to
// sign each of them in. A device gets in with the key the app gave it, and may ask only for what it shows.
func (p *Panel) Line(h House) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /line/api/websocket", func(w http.ResponseWriter, r *http.Request) { p.pass(h, w, r) })
	mux.HandleFunc("GET /line/api/calendars", func(w http.ResponseWriter, r *http.Request) {
		key, ok := strings.CutPrefix(r.Header.Get("Authorization"), "Bearer ")
		if !ok || p.Pages.Whose(key) == "" {
			http.Error(w, "not known", http.StatusUnauthorized)
			return
		}
		through(w, r, h.REST+"/calendars", h.Token)
	})
	// Pictures, sound and video have addresses that are signed: they need nothing more, and get nothing more.
	mux.HandleFunc("GET /line/{key}/{rest...}", func(w http.ResponseWriter, r *http.Request) {
		if p.Pages.Whose(r.PathValue("key")) == "" {
			http.Error(w, "not known", http.StatusUnauthorized)
			return
		}
		rest := r.PathValue("rest")
		if strings.HasPrefix(rest, "auth/") || strings.Contains(rest, "..") || strings.EqualFold(r.Header.Get("Upgrade"), "websocket") {
			http.NotFound(w, r)
			return
		}
		to := (&url.URL{Path: "/" + rest, RawQuery: r.URL.RawQuery}).String()
		through(w, r, h.Core+to, "")
	})
	return mux
}

// through fetches one address of Home Assistant's, as it comes.
func through(w http.ResponseWriter, r *http.Request, to, token string) {
	at, err := url.Parse(to)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	(&httputil.ReverseProxy{FlushInterval: -1, Rewrite: func(q *httputil.ProxyRequest) {
		q.Out.URL, q.Out.Host = at, at.Host
		for _, k := range []string{"Authorization", "Cookie", "Origin", "Referer"} {
			q.Out.Header.Del(k)
		}
		if token != "" {
			q.Out.Header.Set("Authorization", "Bearer "+token)
		}
	}, ModifyResponse: func(a *http.Response) error { a.Header.Del("Set-Cookie"); return nil }}).ServeHTTP(w, r)
}

// may says whether a device may ask this. own is what Home Assistant calls the device itself.
func may(q map[string]json.RawMessage, own string) bool {
	str := func(k string) (s string) { _ = json.Unmarshal(q[k], &s); return s }
	only := func(k string, kinds ...string) bool {
		var ids []string
		if one := str(k); one != "" {
			ids = []string{one}
		} else if json.Unmarshal(q[k], &ids) != nil {
			return false
		}
		return len(ids) > 0 && !slices.ContainsFunc(ids, func(id string) bool {
			kind, _, _ := strings.Cut(id, ".")
			return !slices.Contains(kinds, kind)
		})
	}
	has := func(keys ...string) bool { // and nothing else
		for k := range q {
			if k != "id" && k != "type" && !slices.Contains(keys, k) {
				return false
			}
		}
		return true
	}
	switch str("type") {
	case "ping", "get_config", "get_states", "config/device_registry/list", "config/area_registry/list", "config/entity_registry/list":
		return has()
	case "config/entity_registry/get_entries":
		return has("entity_ids") && only("entity_ids", "calendar")
	case "subscribe_entities":
		return has("entity_ids") && only("entity_ids", "calendar", "weather")
	case "weather/subscribe_forecast":
		return has("entity_id", "forecast_type") && only("entity_id", "weather")
	case "camera/stream":
		return has("entity_id", "format") && only("entity_id", "camera")
	case "media_source/browse_media", "media_source/resolve_media":
		return has("media_content_id")
	case "config/area_registry/create":
		return has("name")
	case "config/device_registry/update":
		return has("device_id", "name_by_user", "area_id") && own != "" && str("device_id") == own
	case "call_service":
		var at struct {
			ID json.RawMessage `json:"entity_id"`
		}
		if str("domain") != "calendar" || str("service") != "get_events" || json.Unmarshal(q["target"], &at) != nil {
			return false
		}
		q = map[string]json.RawMessage{"entity_id": at.ID}
		return only("entity_id", "calendar")
	}
	return false
}

// playing are the states of what plays, out of all: there are secrets among the others.
func playing(b json.RawMessage) json.RawMessage {
	var all []json.RawMessage
	_ = json.Unmarshal(b, &all)
	out := []json.RawMessage{}
	for _, s := range all {
		var is struct {
			ID string `json:"entity_id"`
		}
		if json.Unmarshal(s, &is) == nil && strings.HasPrefix(is.ID, "media_player.") {
			out = append(out, s)
		}
	}
	b, _ = json.Marshal(out)
	return b
}

// pass is one device's line, for as long as it lasts.
func (p *Panel) pass(h House, w http.ResponseWriter, r *http.Request) {
	dev, err := (&websocket.Upgrader{HandshakeTimeout: 5 * time.Second}).Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer dev.Close()
	dev.SetReadLimit(64 << 10)
	_ = dev.SetReadDeadline(time.Now().Add(10 * time.Second))
	var mu sync.Mutex
	say := func(v any) error {
		mu.Lock()
		defer mu.Unlock()
		_ = dev.SetWriteDeadline(time.Now().Add(20 * time.Second))
		return dev.WriteJSON(v)
	}
	var in struct {
		Token string `json:"access_token"`
	}
	if say(map[string]string{"type": "auth_required"}) != nil || dev.ReadJSON(&in) != nil {
		return
	}
	node := p.Pages.Whose(in.Token)
	if node == "" {
		time.Sleep(200 * time.Millisecond)
		_ = say(map[string]string{"type": "auth_invalid"})
		return
	}
	ctx, done := context.WithTimeout(r.Context(), 15*time.Second)
	t, err := h.call(ctx)
	done()
	if err != nil {
		return // it tries again by itself
	}
	defer t.c.Close()
	_ = t.c.SetReadDeadline(time.Time{})
	if say(map[string]string{"type": "auth_ok"}) != nil {
		return
	}
	var states sync.Map // the questions whose answer is cut down
	go func() {
		defer dev.Close()
		for {
			var m map[string]json.RawMessage
			if t.c.ReadJSON(&m) != nil {
				return
			}
			if _, is := states.LoadAndDelete(string(m["id"])); is && m["result"] != nil {
				m["result"] = playing(m["result"])
			}
			if say(m) != nil {
				return
			}
		}
	}()
	for {
		_ = dev.SetReadDeadline(time.Now().Add(90 * time.Second)) // it says something every 25
		var q map[string]json.RawMessage
		if dev.ReadJSON(&q) != nil {
			return
		}
		p.mu.Lock()
		own := p.nodes[node]
		p.mu.Unlock()
		if !may(q, own) {
			if say(map[string]any{"id": q["id"], "type": "result", "success": false, "error": map[string]string{"code": "unauthorized", "message": "Igor Hub does not pass that on"}}) != nil {
				return
			}
			continue
		}
		if string(q["type"]) == `"get_states"` {
			states.Store(string(q["id"]), true)
		}
		_ = t.c.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if t.c.WriteJSON(q) != nil {
			return
		}
	}
}
