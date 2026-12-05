// Package browser is headless Chrome over the DevTools protocol, started
// once per build and only when a block needs it. It draws what only a
// browser can lay out (Mermaid) and, later, opens the finished page to check
// it. chromedp launches Chrome itself; mdlive's own code never starts a
// process outside package run.
package browser

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/log"
	"github.com/chromedp/cdproto/network"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/cdproto/runtime"
	"github.com/chromedp/chromedp"

	"github.com/carlosprados/mdlive/internal/run"
)

// Chrome's names on the PATH, in the order they are tried.
var names = []string{"google-chrome", "google-chrome-stable", "chromium", "chromium-browser"}

// Find is the Chrome binary on the PATH, or "".
func Find() string {
	for _, n := range names {
		if p := run.Look(n); p != "" {
			return p
		}
	}
	return ""
}

// Browser is a lazily started headless Chrome.
type Browser struct {
	mu     sync.Mutex
	ctx    context.Context
	cancel func()
	err    error
}

// New returns a browser that starts on first use.
func New() *Browser { return &Browser{} }

func (b *Browser) start() error {
	if b.ctx != nil || b.err != nil {
		return b.err
	}
	bin := Find()
	if bin == "" {
		b.err = errors.New("this page needs headless Chrome, which is not installed: https://www.google.com/chrome/ (or chromium)")
		return b.err
	}
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(bin),
		// No request leaves the machine: whatever a block draws, it draws
		// from what mdlive gave it.
		chromedp.ProxyServer("127.0.0.1:9"),
	)
	actx, acancel := chromedp.NewExecAllocator(context.Background(), opts...)
	ctx, cancel := chromedp.NewContext(actx)
	if err := chromedp.Do(ctx); err != nil {
		cancel()
		acancel()
		b.err = fmt.Errorf("headless Chrome did not start: %w", err)
		return b.err
	}
	b.ctx = ctx
	b.cancel = func() { cancel(); acancel() }
	return nil
}

// Close stops Chrome, if it was started.
func (b *Browser) Close() {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.cancel != nil {
		b.cancel()
	}
	b.ctx, b.cancel = nil, nil
}

// Page is a tab holding a document mdlive wrote, with scripts in it.
type Page struct {
	ctx    context.Context
	cancel func()
}

// Open starts Chrome if needed and opens a tab on html.
func (b *Browser) Open(html string) (*Page, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.start(); err != nil {
		return nil, err
	}
	ctx, cancel := chromedp.NewContext(b.ctx)
	if err := chromedp.Do(ctx, chromedp.Navigate("about:blank"), setContent(html)); err != nil {
		cancel()
		return nil, err
	}
	return &Page{ctx: ctx, cancel: cancel}, nil
}

func setContent(html string) chromedp.Action[chromedp.Void] {
	js, _ := json.Marshal(html)
	write := chromedp.Evaluate[bool](fmt.Sprintf(`document.open(); document.write(%s); document.close(); true`, js))
	return func(ctx context.Context, t *chromedp.Target) (chromedp.Void, error) {
		_, err := write(ctx, t)
		return chromedp.Void{}, err
	}
}

// Eval runs js, awaiting it if it is a promise, and decodes its result into
// out. It gives up after timeout: a script that hangs must not hang a build.
func (p *Page) Eval(js string, out any, timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(p.ctx, timeout)
	defer cancel()
	raw, err := chromedp.Run(ctx, chromedp.Evaluate[json.RawMessage](js, chromedp.EvalAwaitPromise))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

// Close closes the tab.
func (p *Page) Close() { p.cancel() }

// Event is something the page did on its own that a check must see: a
// console error, an uncaught exception, a request.
type Event struct {
	Kind string // "console", "exception", "request"
	Text string
}

// Visit opens url in a new tab at width x height and records what the page
// logs, throws and requests until the tab is closed.
func (b *Browser) Visit(url string, width, height int64) (*Page, func() []Event, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if err := b.start(); err != nil {
		return nil, nil, err
	}
	var mu sync.Mutex
	var events []Event
	add := func(kind, text string) {
		mu.Lock()
		events = append(events, Event{kind, text})
		mu.Unlock()
	}
	ctx, cancel := chromedp.NewContext(b.ctx, chromedp.WithListener(func(ev any) {
		switch e := ev.(type) {
		case *runtime.EventConsoleAPICalled:
			if e.Type == runtime.ConsoleAPICalledTypeError {
				var parts []string
				for _, a := range e.Args {
					if a.Description != "" {
						parts = append(parts, a.Description)
					} else if len(a.Value) > 0 {
						parts = append(parts, strings.Trim(string(a.Value), `"`))
					}
				}
				add("console", strings.Join(parts, " "))
			}
		case *runtime.EventExceptionThrown:
			d := e.ExceptionDetails
			text := d.Text
			if d.Exception != nil && d.Exception.Description != "" {
				text = d.Exception.Description
			}
			add("exception", text)
		case *log.EventEntryAdded:
			if e.Entry.Level == log.EntryLevelError {
				add("console", strings.TrimSpace(e.Entry.Text+" "+e.Entry.URL))
			}
		case *network.EventRequestWillBeSent:
			add("request", e.Request.URL)
		}
	}))
	if err := chromedp.Do(ctx, chromedp.EmulateViewport(width, height), chromedp.Navigate(url)); err != nil {
		cancel()
		return nil, nil, err
	}
	get := func() []Event {
		mu.Lock()
		defer mu.Unlock()
		return append([]Event(nil), events...)
	}
	return &Page{ctx: ctx, cancel: cancel}, get, nil
}

// Resize sets the tab's viewport.
func (p *Page) Resize(width, height int64) error {
	return chromedp.Do(p.ctx, chromedp.EmulateViewport(width, height))
}

// ResizeScaled sets the viewport at scale device pixels per CSS pixel: a
// screenshot at 2 stays sharp on a high-density screen or a projector.
func (p *Page) ResizeScaled(width, height int64, scale float64) error {
	return chromedp.Do(p.ctx, chromedp.EmulateViewport(width, height, chromedp.EmulateScale(scale)))
}

// Screenshot is the viewport as JPEG.
func (p *Page) Screenshot(quality int64) ([]byte, error) {
	return chromedp.Run(p.ctx, chromedp.Action[[]byte](func(ctx context.Context, t *chromedp.Target) ([]byte, error) {
		r, err := cdp.Call(ctx, t, page.CaptureScreenshot, page.CaptureScreenshotParams{Format: page.CaptureScreenshotFormatJpeg, Quality: &quality})
		if err != nil {
			return nil, err
		}
		return r.Data, nil
	}))
}
