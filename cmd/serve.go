package cmd

import (
	"context"
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/serve"
)

func serveCmd() *cobra.Command {
	var browser, listen string
	var noOpen, share, present bool
	c := &cobra.Command{
		Use:   "serve doc.md | dir",
		Short: "Show the page on this machine, rebuilt on every save",
		Long: `Serve the page on this machine and open it in a browser. Every save of the
source, its data or the brand rebuilds it and reloads the browser; a save that
does not build keeps the last good page on screen with the error over it.

  mdlive serve report.md
  mdlive serve report.md --browser vivaldi
  mdlive serve report.md --browser firefox --listen 127.0.0.1:8080
  mdlive serve charla.md --share     # the room follows the slides on its phones
  mdlive serve informes/             # every .md under it, from one index
  mdlive serve charla.md --present   # a clean window, already presenting

--browser is chrome, chromium, vivaldi, firefox, brave or edge; without it,
the system's default (or browser: in ~/.config/mdlive/config.yaml). The page
is served on localhost only: --listen 0.0.0.0:PORT shows it to the network,
and is never the default. Ctrl-C stops it.

A folder serves every .md under it from one server: an index at /, each
page built the first time it is opened and rebuilt on save from then on.

--present opens the talk already presenting, in an app window (no tabs, no
address bar) on a browser profile of its own, kept in ~/.cache/mdlive: your
extensions, notifications, bookmarks and translation bar stay off the screen
the room sees. Chrome, Chromium, Vivaldi, Brave or Edge.

Each file (or folder) has its own port, the same on every run: a tab left open reloads
itself when the server comes back, and serving a file already served opens
that one instead of starting another.

--share serves it to the local network for a talk: it prints a ?follow
address, and whoever opens it sees the slides you show, as you step. Only
this machine leads; other machines get the page and its pictures, never the
files beside the source.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := quarto.Version(); err != nil {
				return err
			}
			src := args[0]
			key := abs(src)
			// Served already: open that one, not a second server on
			// another port with a second build.
			if !cmd.Flags().Changed("listen") && !share {
				if url := serve.Running(key); url != "" {
					fmt.Fprintf(cmd.OutOrStdout(), "%s  already served by another mdlive serve; opened it\n", url)
					if present {
						return presentWindow(browserName(browser), url)
					}
					if !noOpen {
						return serve.Open(browserName(browser), url)
					}
					return nil
				}
			}
			logf := func(f string, a ...any) { fmt.Fprintf(cmd.ErrOrStderr(), f+"\n", a...) }
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			if st, err := os.Stat(src); err == nil && st.IsDir() {
				if share || present {
					return fmt.Errorf("--share and --present take one talk, not a folder. Fix: mdlive serve charla.md --present")
				}
				return serveDir(cmd, ctx, key, listen, browser, noOpen, logf)
			}
			s, watch, err := serve.New(builder(src, logf), filepath.Dir(abs(src)), logf)
			if err != nil {
				return err
			}
			s.Owns(key)
			if share {
				_, port, err := net.SplitHostPort(listen)
				if err != nil {
					return fmt.Errorf("--listen %s: %w", listen, err)
				}
				listen = net.JoinHostPort("0.0.0.0", port)
				s.Share()
			}
			var url string
			if cmd.Flags().Changed("listen") {
				url, err = s.Listen(ctx, listen)
			} else {
				host, _, _ := net.SplitHostPort(listen)
				url, err = s.ListenOwn(ctx, host, key)
			}
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  serving %s — Ctrl-C to stop\n", url, src)
			if share {
				_, port, _ := net.SplitHostPort(strings.TrimSuffix(strings.TrimPrefix(url, "http://"), "/"))
				ips := lanAddrs()
				if len(ips) == 0 {
					logf("mdlive: --share: this machine has no network address besides localhost")
				}
				for _, ip := range ips {
					fmt.Fprintf(cmd.OutOrStdout(), "http://%s/?follow  the room follows your slides here\n", net.JoinHostPort(ip, port))
				}
			}
			switch {
			case present:
				if err := presentWindow(browserName(browser), url); err != nil {
					logf("mdlive: %v", err)
				}
			case !noOpen:
				if err := serve.Open(browserName(browser), url); err != nil {
					logf("mdlive: %v", err)
				}
			}
			return s.Watch(ctx, watch)
		},
	}
	c.Flags().StringVar(&browser, "browser", "", "chrome, chromium, vivaldi, firefox, brave or edge (default: the system's)")
	c.Flags().StringVar(&listen, "listen", "127.0.0.1:0", "address to serve on (default: localhost, on the file's own port); port 0 picks a free one")
	c.Flags().BoolVar(&noOpen, "no-open", false, "serve without opening a browser")
	c.Flags().BoolVar(&present, "present", false, "open it presenting, in an app window on a profile of its own: no tabs, extensions or notifications on the screen")
	c.Flags().BoolVar(&share, "share", false, "serve to the local network: others follow the slides at the ?follow address it prints")
	return c
}

// lanAddrs are this machine's IPv4 addresses on its networks, for the
// address a room opens: not loopback, not a link-local one.
func lanAddrs() []string {
	var out []string
	ifs, err := net.Interfaces()
	if err != nil {
		return nil
	}
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 || virtual(i.Name) {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			n, ok := a.(*net.IPNet)
			if !ok || n.IP.To4() == nil || n.IP.IsLinkLocalUnicast() {
				continue
			}
			out = append(out, n.IP.String())
		}
	}
	return out
}

// virtual is a bridge that containers and VMs hang off: no one in the room
// reaches this machine through it.
func virtual(name string) bool {
	for _, p := range []string{"docker", "br-", "veth", "virbr", "vboxnet", "vmnet", "lxc", "cni", "flannel", "podman"} {
		if strings.HasPrefix(name, p) {
			return true
		}
	}
	return false
}

func abs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return a
}

// browserName is --browser, or browser: in the config.
func browserName(flag string) string {
	if flag != "" {
		return flag
	}
	return mdliveConfig().Browser
}

// builder renders src for serve, and names the directories whose changes
// rebuild it.
func builder(src string, logf func(string, ...any)) serve.Build {
	return func() (string, []string, error) {
		d, err := doc.Read(src)
		if err != nil {
			return "", []string{filepath.Dir(abs(src))}, err
		}
		b, err := pickBrand(d)
		if err != nil {
			return "", []string{filepath.Dir(abs(src))}, err
		}
		rules, err := guardRules(d, b)
		if err != nil {
			return "", []string{filepath.Dir(abs(src))}, err
		}
		work, err := os.MkdirTemp("", "mdlive-serve-")
		if err != nil {
			return "", nil, err
		}
		page, refs, err := render(d, b, quarto.Serve, work, serve.ReloadScript, renderOpt{Rules: rules}, func(w string) { logf("warning: %s", w) })
		watch := append([]string{filepath.Dir(abs(src))}, refs...)
		if b.Dir != "" {
			watch = append(watch, b.Dir)
		}
		if err != nil {
			_ = os.RemoveAll(work)
			return "", watch, err
		}
		return page, watch, nil
	}
}

// serveDir serves every .md under dir from one index (see serve.Hub).
func serveDir(cmd *cobra.Command, ctx context.Context, dir, listen, browser string, noOpen bool, logf func(string, ...any)) error {
	out := cmd.OutOrStdout()
	if !cmd.Flags().Changed("listen") {
		if url := serve.Running(dir); url != "" {
			fmt.Fprintf(out, "%s  already served by another mdlive serve; opened it\n", url)
			if !noOpen {
				return serve.Open(browserName(browser), url)
			}
			return nil
		}
	}
	open := func(src string) (*serve.Server, []string, error) {
		return serve.New(builder(src, logf), filepath.Dir(src), logf)
	}
	title := func(src string) string {
		d, err := doc.Read(src)
		if err != nil {
			return ""
		}
		t, _ := d.Meta["title"].(string)
		return t
	}
	h := serve.NewHub(dir, open, title, logf)
	h.Start(ctx)
	var url string
	var err error
	if cmd.Flags().Changed("listen") {
		url, err = serve.ListenHandler(ctx, h, listen)
	} else {
		host, _, _ := net.SplitHostPort(listen)
		url, err = serve.ListenHandlerOwn(ctx, h, host, dir)
	}
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s  serving %d page(s) under %s — Ctrl-C to stop\n", url, len(h.Sources()), dir)
	if !noOpen {
		if err := serve.Open(browserName(browser), url); err != nil {
			logf("mdlive: %v", err)
		}
	}
	<-ctx.Done()
	return nil
}

// presentWindow opens url presenting from its first slide, on the profile
// mdlive keeps for it.
func presentWindow(browser, url string) error {
	cache, err := os.UserCacheDir()
	if err != nil {
		return err
	}
	profile := filepath.Join(cache, "mdlive", "present")
	if err := os.MkdirAll(profile, 0o700); err != nil {
		return err
	}
	return serve.Present(browser, url+"#slide-1", profile)
}
