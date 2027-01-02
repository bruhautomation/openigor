// Package update reads and writes parcels: a new version of Igor on its way to a device.
//
// A parcel is a gzipped tar. It begins with manifest.json, which names every file that follows and what
// it must add up to. There are two kinds. A "program" holds Igor alone, runs as the ordinary user it
// always is, and is taken from whoever the device lets in. A "system" replaces what runs as root, so it
// is taken only with the signature of the key whose public half came with the system that runs now.
package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// The kinds.
const (
	Program = "program"
	System  = "system"
)

// Most is the size no parcel's contents reach.
const Most = 600 << 20

// Part is one file.
type Part struct {
	Name string `json:"name"`
	Size int64  `json:"size"`
	Sum  string `json:"sha256"`
	Run  bool   `json:"run,omitempty"` // it is a program
}

// Manifest says what is in a parcel.
type Manifest struct {
	Kind    string `json:"kind"`
	Version string `json:"version"`
	Arch    string `json:"arch,omitempty"`   // a program is for every device with this processor
	Device  string `json:"device,omitempty"` // a system is for one device
	Parts   []Part `json:"parts"`
}

// domain goes before what is signed, so that a signature made for anything else is none here. Devices up to 0.9.9 know
// only the first of the two, so that one is still what gets signed; from the release after 0.9.10 it can be the other.
var domain = [...]string{"OpenIgor system 1\n", "Igor system 1\n"}

var version = regexp.MustCompile(`^\d{1,5}(\.\d{1,5}){2,3}$`)

// Newer is whether version a comes after b.
func Newer(a, b string) bool {
	x, y := strings.Split(a, "."), strings.Split(b, ".")
	for i := range 4 {
		var p, q int
		if i < len(x) {
			p, _ = strconv.Atoi(x[i])
		}
		if i < len(y) {
			q, _ = strconv.Atoi(y[i])
		}
		if p != q {
			return p > q
		}
	}
	return false
}

// OSOf is the full number of the Igor OS whose folder is base. One from before Igor OS 1 was numbered like the Igor in it.
func OSOf(base string) string {
	for _, f := range []string{"os", "version"} {
		if b, err := os.ReadFile(filepath.Join(base, f)); err == nil {
			return strings.TrimSpace(string(b))
		}
	}
	return ""
}

// OSName is an Igor OS number as people see it. The full one also says which Igor was built into it: 1.0.920 is Igor OS 1.
// From before Igor OS 1 there are numbers such as 0.9.3, and they stay as they are.
func OSName(v string) string {
	if n, _, _ := strings.Cut(v, "."); n != "0" {
		return n
	}
	return v
}

// Fits is whether it is newer than what is there. The two kinds are numbered apart.
func (m Manifest) Fits(here Here) error {
	if m.Kind == System {
		if !Newer(m.Version, here.OS) {
			return fmt.Errorf("Igor OS %s is no newer than what is on the device (%s)", OSName(m.Version), OSName(here.OS))
		}
	} else if !Newer(m.Version, here.Version) {
		return fmt.Errorf("Igor %s is no newer than what is on the device (%s)", m.Version, here.Version)
	}
	return nil
}

// What a program may bring. Nothing in it is run or read by root.
var programFile = regexp.MustCompile(`^(igord|version|models/[a-z0-9_-]+\.(json|tflite)|devices/[a-z0-9-]+/device\.yaml)$`)
var systemFile = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

func (m Manifest) check() error {
	if m.Kind != Program && m.Kind != System || !version.MatchString(m.Version) || len(m.Parts) == 0 || len(m.Parts) > 500 {
		return errors.New("this is not an Igor update")
	}
	var all int64
	seen := map[string]bool{}
	for _, p := range m.Parts {
		ok := programFile
		if m.Kind == System {
			ok = systemFile
		}
		if !ok.MatchString(p.Name) || seen[p.Name] || p.Size < 0 || p.Size > Most {
			return fmt.Errorf("the update holds a file that has no place in it: %q", p.Name)
		}
		seen[p.Name] = true
		all += p.Size
	}
	if all > Most {
		return errors.New("the update is too large")
	}
	if m.Kind == Program && !seen["igord"] {
		return errors.New("the update holds no program")
	}
	return nil
}

// Write makes a parcel of files, each under its name. A system is signed.
func Write(w io.Writer, m Manifest, files map[string]string, order []string, key ed25519.PrivateKey) error {
	m.Parts = nil
	for _, n := range order {
		f, err := os.Open(files[n])
		if err != nil {
			return err
		}
		h := sha256.New()
		size, err := io.Copy(h, f)
		f.Close()
		if err != nil {
			return err
		}
		m.Parts = append(m.Parts, Part{Name: n, Size: size, Sum: hex.EncodeToString(h.Sum(nil)), Run: n == "igord"})
	}
	if err := m.check(); err != nil {
		return err
	}
	about, err := json.Marshal(m)
	if err != nil {
		return err
	}
	z := gzip.NewWriter(w)
	t := tar.NewWriter(z)
	small := func(name string, b []byte) error {
		if err := t.WriteHeader(&tar.Header{Name: name, Mode: 0o644, Size: int64(len(b)), Format: tar.FormatUSTAR}); err != nil {
			return err
		}
		_, err := t.Write(b)
		return err
	}
	if err := small("manifest.json", about); err != nil {
		return err
	}
	if m.Kind == System {
		if len(key) != ed25519.PrivateKeySize {
			return errors.New("a system has to be signed")
		}
		if err := small("manifest.sig", []byte(base64.StdEncoding.EncodeToString(ed25519.Sign(key, append([]byte(domain[0]), about...))))); err != nil {
			return err
		}
	}
	for _, p := range m.Parts {
		f, err := os.Open(files[p.Name])
		if err != nil {
			return err
		}
		if err = t.WriteHeader(&tar.Header{Name: p.Name, Mode: 0o644, Size: p.Size, Format: tar.FormatUSTAR}); err == nil {
			_, err = io.Copy(t, f)
		}
		f.Close()
		if err != nil {
			return err
		}
	}
	if err := t.Close(); err != nil {
		return err
	}
	return z.Close()
}

// Here is what a device can take.
type Here struct {
	Arch, Device string
	Version      string // the Igor that is on it for good; no older or equal program is taken
	OS           string // the number of its Igor OS; no older or equal system is taken
	Key          ed25519.PublicKey
}

func small(t *tar.Reader, name string, most int64) ([]byte, error) {
	h, err := t.Next()
	if err != nil || h.Name != name || h.Typeflag != tar.TypeReg || h.Size > most {
		return nil, errors.New("this is not an Igor update")
	}
	return io.ReadAll(t)
}

// Look reads only what a parcel says about itself, and believes it: for showing, not for installing.
func Look(r io.Reader) (m Manifest, err error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return m, errors.New("this is not an Igor update")
	}
	b, err := small(tar.NewReader(z), "manifest.json", 1<<20)
	if err != nil {
		return m, err
	}
	if json.Unmarshal(b, &m) != nil {
		return m, errors.New("this is not an Igor update")
	}
	return m, m.check()
}

// Take unpacks a parcel of one kind into a folder that is not there yet. When it fails, nothing of it stays.
func Take(r io.Reader, kind, to string, here Here) (m Manifest, err error) {
	z, err := gzip.NewReader(r)
	if err != nil {
		return m, errors.New("this is not an Igor update")
	}
	t := tar.NewReader(z)
	about, err := small(t, "manifest.json", 1<<20)
	if err != nil {
		return m, err
	}
	d := json.NewDecoder(bytes.NewReader(about))
	if d.Decode(&m) != nil {
		return m, errors.New("this is not an Igor update")
	}
	if err := m.check(); err != nil {
		return m, err
	}
	if m.Kind != kind {
		return m, fmt.Errorf("this is a %s update, not a %s update", m.Kind, kind)
	}
	if kind == System {
		sig, err := small(t, "manifest.sig", 1000)
		if err != nil {
			return m, err
		}
		s, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(sig)))
		if err != nil || len(here.Key) != ed25519.PublicKeySize || !slices.ContainsFunc(domain[:], func(d string) bool { return ed25519.Verify(here.Key, append([]byte(d), about...), s) }) {
			return m, errors.New("the update is not signed with this device's key")
		}
		if m.Device != here.Device {
			return m, fmt.Errorf("the update is for another device (%s)", m.Device)
		}
	} else if m.Arch != here.Arch {
		return m, fmt.Errorf("the update is for another processor (%s)", m.Arch)
	}
	if err := m.Fits(here); err != nil {
		return m, err
	}
	if err := os.Mkdir(to, 0o755); err != nil {
		return m, err
	}
	defer func() {
		if err != nil {
			os.RemoveAll(to)
		}
	}()
	for _, p := range m.Parts {
		h, err := t.Next()
		if err != nil || h.Name != p.Name || h.Typeflag != tar.TypeReg || h.Size != p.Size {
			return m, errors.New("the update is not whole")
		}
		at := filepath.Join(to, filepath.FromSlash(p.Name))
		if err := os.MkdirAll(filepath.Dir(at), 0o755); err != nil {
			return m, err
		}
		mode := os.FileMode(0o644)
		if p.Run {
			mode = 0o755
		}
		if err := put(at, mode, t, p); err != nil {
			return m, err
		}
	}
	if _, err := t.Next(); err != io.EOF {
		return m, errors.New("the update holds more than it says")
	}
	return m, nil
}

func put(at string, mode os.FileMode, r io.Reader, p Part) error {
	f, err := os.OpenFile(at, os.O_CREATE|os.O_EXCL|os.O_WRONLY, mode)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, h), r)
	if err != nil {
		return fmt.Errorf("the update is not whole: %w", err)
	}
	if n != p.Size || hex.EncodeToString(h.Sum(nil)) != p.Sum {
		return fmt.Errorf("%s arrived damaged", p.Name)
	}
	if err := f.Chmod(mode); err != nil { // whatever the umask
		return err
	}
	return f.Sync()
}

// PublicKey reads the key a device believes: one line of base64.
func PublicKey(at string) (ed25519.PublicKey, error) {
	b, err := os.ReadFile(at)
	if err != nil {
		return nil, err
	}
	k, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(b)))
	if err != nil || len(k) != ed25519.PublicKeySize {
		return nil, errors.New("the key is not one")
	}
	return k, nil
}
