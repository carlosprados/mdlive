package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/carlosprados/mdlive/internal/doc"
	"github.com/carlosprados/mdlive/internal/quarto"
	"github.com/carlosprados/mdlive/internal/serve"
)

func serveCmd() *cobra.Command {
	var browser, listen string
	var noOpen bool
	c := &cobra.Command{
		Use:   "serve doc.md",
		Short: "Show the page on this machine, rebuilt on every save",
		Long: `Serve the page on this machine and open it in a browser. Every save of the
source, its data or the brand rebuilds it and reloads the browser; a save that
does not build keeps the last good page on screen with the error over it.

  mdlive serve report.md
  mdlive serve report.md --browser vivaldi
  mdlive serve report.md --browser firefox --listen 127.0.0.1:8080

--browser is chrome, chromium, vivaldi, firefox, brave or edge; without it,
the system's default (or browser: in ~/.config/mdlive/config.yaml). The page
is served on localhost only: --listen 0.0.0.0:PORT shows it to the network,
and is never the default. Ctrl-C stops it.`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if _, err := quarto.Version(); err != nil {
				return err
			}
			src := args[0]
			logf := func(f string, a ...any) { fmt.Fprintf(cmd.ErrOrStderr(), f+"\n", a...) }
			build := func() (string, []string, error) {
				d, err := doc.Read(src)
				if err != nil {
					return "", []string{filepath.Dir(abs(src))}, err
				}
				b, err := pickBrand(d)
				if err != nil {
					return "", []string{filepath.Dir(abs(src))}, err
				}
				work, err := os.MkdirTemp("", "mdlive-serve-")
				if err != nil {
					return "", nil, err
				}
				page, refs, err := render(d, b, quarto.Serve, work, serve.ReloadScript, func(w string) { logf("warning: %s", w) })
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
			s, watch, err := serve.New(build, filepath.Dir(abs(src)), logf)
			if err != nil {
				return err
			}
			ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
			defer stop()
			url, err := s.Listen(ctx, listen)
			if err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s  serving %s — Ctrl-C to stop\n", url, src)
			if !noOpen {
				name := browser
				if name == "" {
					name = mdliveConfig().Browser
				}
				if err := serve.Open(name, url); err != nil {
					logf("mdlive: %v", err)
				}
			}
			return s.Watch(ctx, watch)
		},
	}
	c.Flags().StringVar(&browser, "browser", "", "chrome, chromium, vivaldi, firefox, brave or edge (default: the system's)")
	c.Flags().StringVar(&listen, "listen", "127.0.0.1:0", "address to serve on; port 0 picks a free one")
	c.Flags().BoolVar(&noOpen, "no-open", false, "serve without opening a browser")
	return c
}

func abs(p string) string {
	a, err := filepath.Abs(p)
	if err != nil {
		return p
	}
	return a
}
