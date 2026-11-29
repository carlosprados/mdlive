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
	"sync"
	"time"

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
