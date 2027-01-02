package update

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func parcel(t *testing.T, m Manifest, files map[string]string, key ed25519.PrivateKey) []byte {
	t.Helper()
	d, at, order := t.TempDir(), map[string]string{}, []string{}
	for n, what := range files {
		p := filepath.Join(d, strings.ReplaceAll(n, "/", "_"))
		if err := os.WriteFile(p, []byte(what), 0o600); err != nil {
			t.Fatal(err)
		}
		at[n], order = p, append(order, n)
	}
	var b bytes.Buffer
	if err := Write(&b, m, at, order, key); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestProgram(t *testing.T) {
	b := parcel(t, Manifest{Kind: Program, Version: "0.3.0", Arch: "arm64"}, map[string]string{"igord": "run me", "models/a.json": "{}", "devices/some-tablet/device.yaml": "x"}, nil)
	to := filepath.Join(t.TempDir(), "a")
	if _, err := Take(bytes.NewReader(b), Program, to, Here{Arch: "arm64", Version: "0.2.9"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := os.ReadFile(filepath.Join(to, "igord")); string(got) != "run me" {
		t.Errorf("igord is %q", got)
	}
	if m, err := Look(bytes.NewReader(b)); err != nil || m.Version != "0.3.0" {
		t.Errorf("Look: %v %v", m, err)
	}
	for name, h := range map[string]Here{"another processor": {Arch: "arm", Version: "0.2.9"}, "the same version": {Arch: "arm64", Version: "0.3.0"}, "an older one": {Arch: "arm64", Version: "0.10.0"}} {
		to := filepath.Join(t.TempDir(), "a")
		if _, err := Take(bytes.NewReader(b), Program, to, h); err == nil {
			t.Errorf("%s was taken", name)
		}
		if _, err := os.Stat(to); err == nil {
			t.Errorf("%s left something", name)
		}
	}
	if _, err := Take(bytes.NewReader(b), System, filepath.Join(t.TempDir(), "a"), Here{Arch: "arm64", Version: "0.2.9"}); err == nil {
		t.Error("a program was taken for a system")
	}
	for _, n := range []int{len(b) / 2, len(b) - 20} { // cut off on the way
		to := filepath.Join(t.TempDir(), "a")
		if _, err := Take(bytes.NewReader(b[:n]), Program, to, Here{Arch: "arm64", Version: "0.1.0"}); err == nil {
			t.Errorf("%d of %d bytes were taken", n, len(b))
		}
		if _, err := os.Stat(to); err == nil {
			t.Error("half an update stayed")
		}
	}
}

func TestSystemNeedsItsKey(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	other, _, _ := ed25519.GenerateKey(rand.Reader)
	b := parcel(t, Manifest{Kind: System, Version: "1.0.0", Device: "x"}, map[string]string{"system.img": "all of it"}, key)
	take := func(b []byte, h Here) error {
		_, err := Take(bytes.NewReader(b), System, filepath.Join(t.TempDir(), "a"), h)
		return err
	}
	if err := take(b, Here{Device: "x", OS: "0.9.0", Key: pub}); err != nil {
		t.Error(err)
	}
	if take(b, Here{Device: "x", OS: "0.9.0", Key: other}) == nil || take(b, Here{Device: "x", OS: "0.9.0"}) == nil {
		t.Error("taken without the right key")
	}
	if take(b, Here{Device: "y", OS: "0.9.0", Key: pub}) == nil {
		t.Error("taken for another device")
	}
}

// Whoever makes a parcel by hand must not reach outside its folder, nor bring what root would run.
// A device takes what was signed in the old way and in the new.
func TestBothSignatures(t *testing.T) {
	pub, key, _ := ed25519.GenerateKey(rand.Reader)
	was := domain
	defer func() { domain = was }()
	for _, first := range was {
		domain[0] = first
		b := parcel(t, Manifest{Kind: System, Version: "2.0.0", Device: "a"}, map[string]string{"system.img": "x"}, key)
		domain = was
		if _, err := Take(bytes.NewReader(b), System, filepath.Join(t.TempDir(), "a"), Here{Device: "a", OS: "1.0", Key: pub}); err != nil {
			t.Errorf("%q: %v", first, err)
		}
	}
}

func TestNothingOutside(t *testing.T) {
	for _, name := range []string{"../igord", "/etc/passwd", "start", "models/../../x.json", "models/x.sh", "device/setup"} {
		var b bytes.Buffer
		z := gzip.NewWriter(&b)
		w := tar.NewWriter(z)
		m, _ := json.Marshal(Manifest{Kind: Program, Version: "9.0.0", Arch: "arm", Parts: []Part{{Name: "igord"}, {Name: name}}})
		_ = w.WriteHeader(&tar.Header{Name: "manifest.json", Size: int64(len(m)), Mode: 0o644})
		_, _ = w.Write(m)
		w.Close()
		z.Close()
		if _, err := Take(&b, Program, filepath.Join(t.TempDir(), "a"), Here{Arch: "arm"}); err == nil || !strings.Contains(err.Error(), "no place") {
			t.Errorf("%s: %v", name, err)
		}
	}
	// A link in place of a file.
	var b bytes.Buffer
	z := gzip.NewWriter(&b)
	w := tar.NewWriter(z)
	m, _ := json.Marshal(Manifest{Kind: Program, Version: "9.0.0", Arch: "arm", Parts: []Part{{Name: "igord"}}})
	_ = w.WriteHeader(&tar.Header{Name: "manifest.json", Size: int64(len(m)), Mode: 0o644})
	_, _ = w.Write(m)
	_ = w.WriteHeader(&tar.Header{Name: "igord", Typeflag: tar.TypeSymlink, Linkname: "/bin/sh"})
	w.Close()
	z.Close()
	if _, err := Take(&b, Program, filepath.Join(t.TempDir(), "a"), Here{Arch: "arm"}); err == nil {
		t.Error("a link was taken")
	}
}

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{{"0.10.0", "0.9.9", true}, {"0.3.0", "0.3.0", false}, {"0.3.0.1", "0.3.0", true}, {"0.3.0", "0.3.0.1", false}, {"1.0.0", "", true}} {
		if Newer(c.a, c.b) != c.want {
			t.Errorf("Newer(%s, %s) is not %v", c.a, c.b, c.want)
		}
	}
}

// Igor and Igor OS are numbered apart, and every number that Igor OS gets now is taken by the devices from before.
func TestTwoNumbers(t *testing.T) {
	said, err := exec.Command("bash", "../../tools/os-version", "0.9.20").Output()
	if err != nil {
		t.Skip("no bash here:", err)
	}
	now := strings.TrimSpace(string(said))
	if !version.MatchString(now) || !strings.HasSuffix(now, ".0.920") || !Newer(now, "0.99.99") {
		t.Errorf("%s is no number for Igor OS", now)
	}
	here := Here{Version: "0.9.20", OS: now}
	for _, c := range []struct {
		kind, version string
		ok            bool
	}{
		{Program, "0.9.21", true}, {Program, "0.9.20", false}, {Program, "1.0.0", true},
		{System, now, false}, {System, "0.9.21", false}, {System, "99.0.920", true},
	} {
		if err := (Manifest{Kind: c.kind, Version: c.version}).Fits(here); (err == nil) != c.ok {
			t.Errorf("%+v: %v", c, err)
		}
	}
	for v, want := range map[string]string{"1.0.920": "1", "12.1.0": "12", "0.9.3": "0.9.3", "0.9.0.1": "0.9.0.1", "": ""} {
		if got := OSName(v); got != want {
			t.Errorf("%s is called %q", v, got)
		}
	}
	base := t.TempDir()
	_ = os.WriteFile(filepath.Join(base, "version"), []byte("0.9.3\n"), 0o600)
	if v := OSOf(base); v != "0.9.3" {
		t.Error("before there was a number of its own:", v)
	}
	_ = os.WriteFile(filepath.Join(base, "os"), []byte(now+"\n"), 0o600)
	if v := OSOf(base); v != now {
		t.Error(v)
	}
}
