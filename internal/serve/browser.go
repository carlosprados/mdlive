package serve

import (
	"fmt"
	"runtime"
	"sort"
	"strings"

	"github.com/carlosprados/mdlive/internal/run"
)

// browsers maps the names an owner types to the binaries that answer to them,
// in the order they are tried: packages name them differently.
var browsers = map[string][]string{
	"chrome":   {"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"},
	"chromium": {"chromium", "chromium-browser"},
	"vivaldi":  {"vivaldi", "vivaldi-stable"},
	"firefox":  {"firefox"},
	"brave":    {"brave-browser", "brave"},
	"edge":     {"microsoft-edge", "microsoft-edge-stable"},
}

// macApps are the same browsers as macOS application names.
var macApps = map[string]string{
	"chrome": "Google Chrome", "chromium": "Chromium", "vivaldi": "Vivaldi",
	"firefox": "Firefox", "brave": "Brave Browser", "edge": "Microsoft Edge",
}

// Open shows url in the named browser, or in the system's default when name
// is "". It does not wait for the browser.
func Open(name, url string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	if runtime.GOOS == "darwin" {
		if name == "" {
			return run.Start("open", url)
		}
		app, ok := macApps[name]
		if !ok {
			return unknown(name)
		}
		return run.Start("open", "-a", app, url)
	}
	if name == "" {
		if run.Look("xdg-open") == "" {
			return fmt.Errorf("no default browser to open (xdg-open is not installed): pass --browser, or open %s", url)
		}
		return run.Start("xdg-open", url)
	}
	bins, ok := browsers[name]
	if !ok {
		return unknown(name)
	}
	for _, b := range bins {
		if run.Look(b) != "" {
			return run.Start(b, "--new-window", url)
		}
	}
	return fmt.Errorf("%s is not installed here (looked for %s); open %s yourself", name, strings.Join(bins, ", "), url)
}

func unknown(name string) error {
	names := make([]string, 0, len(browsers))
	for n := range browsers {
		names = append(names, n)
	}
	sort.Strings(names)
	return fmt.Errorf("browser %q: mdlive knows %s", name, strings.Join(names, ", "))
}

// chromium are the browsers that take Chrome's flags, for Present.
var chromium = []string{"chrome", "chromium", "vivaldi", "brave", "edge"}

// Present opens url as a presentation: an app window (no tabs, no address
// bar) on a profile of its own under profile, so the owner's extensions,
// notifications, bookmarks and translation bar stay off the screen the room
// sees. Only Chrome's family has app windows; name picks which, and "" or a
// browser without them takes the first installed.
func Present(name, url, profile string) error {
	name = strings.ToLower(strings.TrimSpace(name))
	order := chromium
	for _, c := range chromium {
		if c == name {
			order = append([]string{name}, chromium...)
		}
	}
	args := []string{
		"--user-data-dir=" + profile, "--app=" + url, "--start-maximized",
		"--no-first-run", "--no-default-browser-check", "--disable-extensions",
		"--disable-notifications", "--disable-sync", "--disable-features=Translate,MediaRouter",
		"--password-store=basic",
	}
	if runtime.GOOS == "darwin" {
		for _, n := range order {
			if app := macApps[n]; app != "" {
				// -n: a new instance, or the profile flag is ignored by the
				// one already running.
				if err := run.Start("open", append([]string{"-na", app, "--args"}, args...)...); err == nil {
					return nil
				}
			}
		}
		return fmt.Errorf("--present needs Chrome, Chromium, Vivaldi, Brave or Edge")
	}
	for _, n := range order {
		for _, b := range browsers[n] {
			if run.Look(b) != "" {
				return run.Start(b, args...)
			}
		}
	}
	return fmt.Errorf("--present needs Chrome, Chromium, Vivaldi, Brave or Edge, and none is installed; open %s yourself", url)
}
