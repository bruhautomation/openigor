package panel

import (
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/bruhautomation/igor/internal/update"
)

const newsFile = "../../homeassistant/CHANGELOG.md"

// The page shows its version at once, and has what is new.
func TestVersionAndNews(t *testing.T) {
	h := (&Panel{Dir: t.TempDir(), Version: "1.2.3", News: newsFile}).Handler()
	get := func(at string) (int, string) {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest(http.MethodGet, at, nil))
		return w.Code, w.Body.String()
	}
	if _, b := get("/"); !strings.Contains(b, ">v1.2.3</button>") || strings.Contains(b, "{{") {
		t.Error("the page does not say its version")
	}
	if c, b := get("/CHANGELOG.md"); c != 200 || !strings.Contains(b, "## 0.4.1") {
		t.Error("nothing is new", c)
	}
	h = (&Panel{Dir: t.TempDir(), News: "none"}).Handler()
	if c, _ := get("/CHANGELOG.md"); c != http.StatusNotFound {
		t.Error("a missing file answered", c)
	}
}

// In Home Assistant the app may only read what its profile names, and has only what its image was given.
func TestAppMayReadTheNews(t *testing.T) {
	for file, want := range map[string]string{"apparmor.txt": "  /CHANGELOG.md r,", "Dockerfile": " CHANGELOG.md "} {
		if b, err := os.ReadFile("../../homeassistant/" + file); err != nil || !strings.Contains(string(b), want) {
			t.Errorf("%s does not name CHANGELOG.md (%v)", file, err)
		}
	}
}

// Each line of the news belongs to one of the pieces there are, and the newest is this version.
func TestNewsAreSorted(t *testing.T) {
	b, err := os.ReadFile(newsFile)
	if err != nil {
		t.Fatal(err)
	}
	version, err := os.ReadFile("../../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	config, err := os.ReadFile("../../homeassistant/config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	now := strings.TrimSpace(string(version))
	if m := regexp.MustCompile(`(?m)^## (.+?)\r?$`).FindStringSubmatch(string(b)); m == nil || m[1] != now || !strings.Contains(string(config), `version: "`+now+`"`) {
		t.Errorf("VERSION is %s, the news begin with %v, or the app has another version", now, m)
	}
	page, err := os.ReadFile("news.js") // which has a button for each
	if err != nil {
		t.Fatal(err)
	}
	numbered := regexp.MustCompile(`^(Igor OS) [1-9][0-9]*$`)
	system, err := os.ReadFile("../../OS")
	if err != nil {
		t.Fatal(err)
	}
	// Igor OS gets its part in the changelog with the release, so the number may be one ahead here, and never behind.
	if v := newestOS(newsFile); v == "" || !strings.Contains(v, ".") && update.Newer(v, strings.TrimSpace(string(system))) {
		t.Errorf("OS is %s, and the news have Igor OS %s", system, v)
	}
	in, part := "", ""
	for i, l := range strings.Split(string(b), "\n") {
		l = strings.TrimRight(l, "\r")
		switch {
		case strings.HasPrefix(l, "## "):
			in, part = l, ""
		case strings.HasPrefix(l, "### "):
			if part = numbered.ReplaceAllString(l[4:], "$1"); !strings.Contains(string(page), "'"+part+"'") {
				t.Errorf("line %d: %s is no part", i+1, part)
			}
		case in != "" && l != "" && part == "":
			t.Errorf("line %d belongs to no part of %s", i+1, in)
		}
	}
}
