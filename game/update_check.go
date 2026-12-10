package game

// ---------------------------------------------------------------------------
// AUTOMATIC UPDATE (v1.9.210), part 1: is there a newer release on GitHub?
//
// Only Main starts it (update_ui.go: updStartup), in the background, with a short timeout and silent on any failure; never
// in tests, captures or quiet runs. One GET to the public API (no token, no data of the player: the User-Agent is just
// "PartyRock"). Drafts and prereleases are ignored. Download and install: update_install.go; the window: update_ui.go.
// settings.json: "update_check" (bool, a file without it: yes) and "update_skip" (a version not to be told about again);
// saveBindings keeps the entries it does not know, so nothing else has to change.
// ---------------------------------------------------------------------------

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	updAPI          = "https://api.github.com/repos/Frange/Party_hard/releases/latest"
	updPage         = "github.com/Frange/Party_hard/releases"
	updUserAgent    = "PartyRock"
	updSumsName     = "SHA256SUMS.txt"
	updCheckTimeout = 6 * time.Second
)

type updAsset struct {
	Name string `json:"name"`
	URL  string `json:"browser_download_url"`
	Size int64  `json:"size"`
}

// updRelease: a release newer than this game that has the zip of this platform (Sums may be empty: it is then not installed).
type updRelease struct {
	Version   string
	Zip, Sums updAsset
}

// updClient: where the updater talks to. The tests point api at a local server and widen allow.
type updClient struct {
	api   string
	allow func(*url.URL) bool
	httpc *http.Client
}

// updAllowedURL: only HTTPS and only the hosts of GitHub (the downloads redirect to *.githubusercontent.com).
func updAllowedURL(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || u.Port() != "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	return h == "github.com" || h == "api.github.com" || strings.HasSuffix(h, ".githubusercontent.com")
}

func newUpdClient(api string, allow func(*url.URL) bool) *updClient {
	c := &updClient{api: api, allow: allow}
	c.httpc = &http.Client{CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if len(via) > 8 || !c.allow(r.URL) {
			return errors.New("redirect not allowed")
		}
		return nil
	}}
	return c
}

// get: a GET of an allowed address; the caller closes the body. A 404 is errUpdNone.
var errUpdNone = errors.New("no release")

func (c *updClient) get(ctx context.Context, addr string) (*http.Response, error) {
	u, err := url.Parse(addr)
	if err != nil || !c.allow(u) {
		return nil, fmt.Errorf("address not allowed")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, addr, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", updUserAgent)
	res, err := c.httpc.Do(req)
	if err != nil {
		return nil, err
	}
	if res.StatusCode != http.StatusOK {
		res.Body.Close()
		if res.StatusCode == http.StatusNotFound {
			return nil, errUpdNone
		}
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	return res, nil
}

// updParseVersion: "v1.9.210" or "1.9.210" -> numbers.
func updParseVersion(s string) (v [3]int, ok bool) {
	p := strings.Split(strings.TrimPrefix(strings.TrimSpace(s), "v"), ".")
	if len(p) != 3 {
		return v, false
	}
	for i := range p {
		n, err := strconv.Atoi(p[i])
		if err != nil || n < 0 {
			return v, false
		}
		v[i] = n
	}
	return v, true
}

// updNewer: a is a later version than b (number by number: 1.9.210 > 1.9.99).
func updNewer(a, b string) bool {
	x, ok1 := updParseVersion(a)
	y, ok2 := updParseVersion(b)
	if !ok1 || !ok2 {
		return false
	}
	for i := range x {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}

// updAssetName: the zip of a platform ("" where there is none).
func updAssetName(goos string) string {
	switch goos {
	case "darwin":
		return "PartyRock-Mac.zip"
	case "windows":
		return "PartyRock-Windows.zip"
	}
	return ""
}

// latest: the newest release if it is newer than current and carries zipName; nil, nil when there is nothing to offer.
func (c *updClient) latest(ctx context.Context, current, zipName string) (*updRelease, error) {
	res, err := c.get(ctx, c.api)
	if errors.Is(err, errUpdNone) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	var r struct {
		Tag    string     `json:"tag_name"`
		Draft  bool       `json:"draft"`
		Pre    bool       `json:"prerelease"`
		Assets []updAsset `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(&r); err != nil {
		return nil, err
	}
	if r.Draft || r.Pre || !updNewer(r.Tag, current) {
		return nil, nil
	}
	out := &updRelease{Version: strings.TrimPrefix(strings.TrimSpace(r.Tag), "v")}
	for _, a := range r.Assets {
		switch a.Name {
		case zipName:
			out.Zip = a
		case updSumsName:
			out.Sums = a
		}
	}
	if out.Zip.URL == "" {
		return nil, nil
	}
	return out, nil
}

// ---- settings.json --------------------------------------------------------------------------------------------------

func updCheckEnabled() bool {
	on := true
	if m, ok := readSettingsFile()["update_check"]; ok && json.Unmarshal(m, &on) != nil {
		on = true
	}
	return on
}

func updSkipped() (v string) {
	if m, ok := readSettingsFile()["update_skip"]; ok && json.Unmarshal(m, &v) != nil {
		v = ""
	}
	return v
}

// updPutSetting writes one entry of settings.json and keeps all the others.
func updPutSetting(key string, v any) {
	path := settingsPath()
	if (noAssets && settingsFileOverride == "") || path == "" {
		return
	}
	out := readSettingsFile()
	if out == nil {
		if _, err := os.Stat(path); err == nil {
			return // a file that cannot be read is never overwritten
		}
		out = map[string]json.RawMessage{}
	}
	data, err := json.Marshal(v)
	if err != nil {
		return
	}
	out[key] = data
	if data, err = json.MarshalIndent(out, "", "  "); err == nil {
		if os.WriteFile(path, data, 0o644) == nil && settingsFileOverride == "" {
			mirrorSaved(path)
		}
	}
}

// updSetCheck: the switch of CRÉDITOS. Turning it on again also forgets the skipped version.
func updSetCheck(on bool) {
	updPutSetting("update_check", on)
	if on {
		updPutSetting("update_skip", "")
	}
}
