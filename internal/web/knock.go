package web

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
)

// Knock is a device saying to Igor Hub where it is, when nobody connects to it.
type Knock struct {
	MAC     string `json:"mac"`
	Name    string `json:"name"`
	Model   string `json:"model"`
	Address string `json:"address"`
	Once    string `json:"once"`            // what the app gave it to prove with
	Proof   string `json:"proof,omitempty"` // that it is one of the house: see Prove
}

// Prove is the proof, made with the key that the devices of a house share.
func (k Knock) Prove(key string) string {
	m := hmac.New(sha256.New, []byte(key))
	for _, s := range []string{"here", k.Once, k.MAC, k.Address} {
		m.Write([]byte(s))
		m.Write([]byte{0})
	}
	return hex.EncodeToString(m.Sum(nil))
}

// Proved says whether it is right.
func (k Knock) Proved(key string) bool {
	return key != "" && hmac.Equal([]byte(k.Prove(key)), []byte(k.Proof))
}

// What the app answers.
const (
	Known   = "known" // Home Assistant was sent here
	Unknown = "new"   // it waits for being added
	Later   = "later" // it was only just here
)

// home lets somebody without the code say where Home Assistant is, for as long as the device belongs to none: the
// code of one without a screen is only shown there.
func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	lost := s.Lost()
	if r.Method == http.MethodGet {
		say := ""
		if lost && s.Homed != nil {
			say = s.Homed()
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"lost": lost, "said": say})
		return
	}
	var q struct{ Home string }
	if r.Method != http.MethodPost || !lost || json.NewDecoder(http.MaxBytesReader(w, r.Body, 1000)).Decode(&q) != nil || q.Home == "" {
		http.Error(w, "That did not work. Type the code instead.", http.StatusForbidden)
		return
	}
	if err := s.Set.Set("device.home", q.Home); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
	}
}
