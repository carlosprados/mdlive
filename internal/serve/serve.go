// Package serve shows a page on the owner's screen: a local server, a
// rebuild on every save, and a reload in the browser. A failed build keeps
// the last good page on screen and lays the error over it.
package serve

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/carlosprados/mdlive/internal/failpage"
	"github.com/carlosprados/mdlive/internal/talknotes"
	"github.com/fsnotify/fsnotify"
)

// Build renders the page into a fresh directory and returns the page's path.
// It also returns the directories whose changes call for a rebuild.
type Build func() (page string, watch []string, err error)

// ReloadScript is appended to a served page: it listens for the server's
// events. "builderror" rather than "error", which EventSource already uses
// for its own connection errors.
const ReloadScript = `<script>
(() => {
  // Opened from disk (the browser check opens it so), there is no server.
  if (!location.protocol.startsWith("http")) return;
  // A page served by mdlive leads its followers; the same page on a static
  // host must not post its every slide to a server that is not there.
  window.__mdliveServed = true;
  // Relative: under serve dir/ the page sits at /<path>.md/.
  const es = new EventSource("_mdlive/events");
  es.addEventListener("reload", () => location.reload());
  // The server restarted (same port, see Ports): the page it serves now
  // may differ from this one, so a tab left open takes it on reconnecting.
  let lost = false;
  es.addEventListener("error", () => { lost = true; });
  es.addEventListener("open", () => { if (lost) location.reload(); });
  // --share: where the speaker is, for a page opened with ?follow.
  es.addEventListener("follow", (e) => dispatchEvent(new CustomEvent("mdlive-follow", { detail: JSON.parse(e.data) })));
  // A failed build: its banner (escaped by the server) over the last good
  // page, scrolled on its own; the next good build reloads it away.
  es.addEventListener("builderror", (e) => {
    let d = document.getElementById("mdlive-error");
    if (!d) {
      d = document.createElement("div");
      d.id = "mdlive-error";
      d.style.cssText = "position:fixed;left:0;right:0;top:0;max-height:70vh;overflow:auto;z-index:99999;box-shadow:0 6px 24px rgba(0,0,0,.45)";
      document.body.appendChild(d);
    }
    d.innerHTML = JSON.parse(e.data);
  });
})();
</script>
`

// EventsPath is where a served page listens for reloads.
const EventsPath = "/_mdlive/events"

// FollowPath is where the speaker's page says which slide it shows, for the
// pages that follow it (serve --share).
const FollowPath = "/_mdlive/follow"

// SourcePath answers, to this machine only, what a server serves: a second
// serve of the same file finds the first on its port and opens it.
const SourcePath = "/_mdlive/source"

// NotesPath is where the speaker's window keeps what is jotted during the
// talk, beside the source (see talknotes), and reads it back after a reload.
const NotesPath = "/_mdlive/notes"

// Server holds the current page and the browsers listening for changes.
type Server struct {
	build  Build
	source string // the source's directory: pictures the page links
	doc    string // the source, named with its lines on a failed build
	logf   func(string, ...any)
	key    string // what it serves, as SourcePath answers (see Owns)

	mu      sync.Mutex
	page    string // path of the last good page
	clients map[chan event]bool

	// share serves the page to the network (serve --share), where it may
	// be followed; follow is the speaker's last slide, for who joins late.
	share  bool
	follow string
}

// Owns names what the server serves, for SourcePath: the source's absolute
// path.
func (s *Server) Owns(key string) { s.key = key }

// Share opens the page to the network: other machines may follow the
// slides, and see only the page and its media (see ServeHTTP).
func (s *Server) Share() { s.share = true }

type event struct{ name, data string }

// New builds doc once; a first build that fails is returned as an error,
// since there is no good page to keep on screen.
func New(build Build, doc string, logf func(string, ...any)) (*Server, []string, error) {
	s := &Server{build: build, source: filepath.Dir(doc), doc: doc, logf: logf, clients: map[chan event]bool{}}
	page, watch, err := build()
	if err != nil {
		return nil, nil, err
	}
	s.page = page
	return s, watch, nil
}

// Listen binds addr ("127.0.0.1:0" picks a free port) and returns the URL.
func (s *Server) Listen(ctx context.Context, addr string) (string, error) {
	return ListenHandler(ctx, s, addr)
}

// ListenHandler serves h on addr until ctx ends, and returns the URL.
func ListenHandler(ctx context.Context, h http.Handler, addr string) (string, error) {
	ln, err := net.Listen("tcp", addr)
	if err != nil {
		return "", err
	}
	srv := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second}
	go func() {
		<-ctx.Done()
		shut, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shut)
	}()
	go func() { _ = srv.Serve(ln) }()
	host, port, _ := net.SplitHostPort(ln.Addr().String())
	if host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}
	return fmt.Sprintf("http://%s/", net.JoinHostPort(host, port)), nil
}

func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == EventsPath {
		s.events(w, r)
		return
	}
	if r.URL.Path == FollowPath {
		s.lead(w, r)
		return
	}
	if r.URL.Path == NotesPath {
		s.notes(w, r)
		return
	}
	if r.URL.Path == SourcePath {
		if !local(r) || s.key == "" {
			http.NotFound(w, r)
			return
		}
		fmt.Fprint(w, s.key)
		return
	}
	// From another machine, only the page and what it shows: the source's
	// directory may hold the Markdown, data or a .env, which a guessed name
	// would otherwise hand to anyone on the network.
	if s.share && !local(r) && !shown(r.URL.Path) {
		http.NotFound(w, r)
		return
	}
	s.mu.Lock()
	page := s.page
	s.mu.Unlock()
	Files(page, s.source).ServeHTTP(w, r)
}

// lead takes the slide the speaker's page shows and tells the followers.
// Only this machine leads: a follower must not move everyone's slides.
func (s *Server) lead(w http.ResponseWriter, r *http.Request) {
	if !s.share {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if r.Method != http.MethodPost || !local(r) {
		http.Error(w, "only the speaker's machine leads", http.StatusForbidden)
		return
	}
	// Only these fields are passed on: nothing the page sent goes out as is.
	var st struct {
		On    bool `json:"on"`
		Slide int  `json:"slide"`
		Step  int  `json:"step"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&st); err != nil || st.Slide < 0 || st.Step < 0 {
		http.Error(w, "bad slide", http.StatusBadRequest)
		return
	}
	b, _ := json.Marshal(st)
	s.mu.Lock()
	s.follow = string(b)
	s.mu.Unlock()
	s.broadcast(event{"follow", string(b)})
	w.WriteHeader(http.StatusNoContent)
}

// notes keeps a note jotted on a slide, or lists those kept. Only this
// machine: a note is written to disk beside the source.
func (s *Server) notes(w http.ResponseWriter, r *http.Request) {
	if !local(r) || s.doc == "" {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case http.MethodGet:
		ns, err := talknotes.Read(s.doc)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if ns == nil {
			ns = []talknotes.Note{}
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(ns)
	case http.MethodPost:
		var n talknotes.Note
		if err := json.NewDecoder(io.LimitReader(r.Body, 64*1024)).Decode(&n); err != nil || n.Slide < 1 || strings.TrimSpace(n.Text) == "" {
			http.Error(w, "bad note", http.StatusBadRequest)
			return
		}
		n.At = time.Now().Truncate(time.Second)
		if err := talknotes.Append(s.doc, n); err != nil {
			s.logf("note: %v", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		s.logf("%s  noted on slide %d: %s", n.At.Format("15:04:05"), n.Slide, talknotes.Path(s.doc))
		w.WriteHeader(http.StatusNoContent)
	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

func local(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// shown is a path another machine may fetch: the page, or a medium it
// shows, never a hidden file.
func shown(p string) bool {
	if p == "/" || p == "/index.html" || p == "/favicon.ico" || p == EventsPath {
		return true
	}
	for _, seg := range strings.Split(p, "/") {
		if strings.HasPrefix(seg, ".") {
			return false
		}
	}
	switch strings.ToLower(path.Ext(p)) {
	case ".png", ".jpg", ".jpeg", ".gif", ".svg", ".webp", ".avif", ".mp4", ".webm",
		".woff", ".woff2", ".ttf", ".otf", ".css", ".js", ".map":
		return true
	}
	return false
}

// Files serves page at / and, for any other path, the page's own assets
// first, then what the author linked beside the source. The browser check
// serves a page this way too, so it sees what the reader would.
func Files(page, source string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		switch r.URL.Path {
		case "/favicon.ico":
			// Browsers ask for it on their own; a 404 is a console error.
			w.WriteHeader(http.StatusNoContent)
			return
		case EventsPath, FollowPath, NotesPath:
			// No server events here (the browser check serves this way):
			// 204 tells EventSource to stop, and the slides that nobody
			// follows, without an error to log.
			w.WriteHeader(http.StatusNoContent)
			return
		}
		if r.URL.Path == "/" || r.URL.Path == "/index.html" {
			http.ServeFile(w, r, page)
			return
		}
		// Path.Clean on a rooted path cannot climb out of either root.
		rel := filepath.FromSlash(filepath.Clean(r.URL.Path))
		for _, root := range []string{filepath.Dir(page), source} {
			p := filepath.Join(root, rel)
			if st, err := os.Stat(p); err == nil && !st.IsDir() {
				http.ServeFile(w, r, p)
				return
			}
		}
		http.NotFound(w, r)
	})
}

func (s *Server) events(w http.ResponseWriter, r *http.Request) {
	fl, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	ch := make(chan event, 4)
	s.mu.Lock()
	s.clients[ch] = true
	s.mu.Unlock()
	defer func() {
		s.mu.Lock()
		delete(s.clients, ch)
		s.mu.Unlock()
	}()
	fmt.Fprint(w, ": connected\n\n")
	s.mu.Lock()
	last := s.follow
	s.mu.Unlock()
	if last != "" { // who joins late starts where the speaker is
		fmt.Fprintf(w, "event: follow\ndata: %s\n\n", last)
	}
	fl.Flush()
	for {
		select {
		case <-r.Context().Done():
			return
		case e := <-ch:
			fmt.Fprintf(w, "event: %s\ndata: %s\n\n", e.name, e.data)
			fl.Flush()
		}
	}
}

func (s *Server) broadcast(e event) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for ch := range s.clients {
		select {
		case ch <- e:
		default: // a stalled browser misses one event, not the server
		}
	}
}

// Debounce is how long the tree must stay quiet before a rebuild: one save is
// a burst of events (create, write, chmod, rename).
const Debounce = 300 * time.Millisecond

// Watch rebuilds on every change under dirs until ctx ends. It watches
// directories, not files: editors save by writing a temporary and renaming
// it over the original, which drops a watch held on the file.
func (s *Server) Watch(ctx context.Context, dirs []string) error {
	w, err := fsnotify.NewWatcher()
	if err != nil {
		return err
	}
	defer w.Close()
	watched := map[string]bool{}
	add := func(ds []string) {
		for _, d := range ds {
			if d != "" && !watched[d] {
				if err := w.Add(d); err == nil {
					watched[d] = true
				}
			}
		}
	}
	add(dirs)
	var timer <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return nil
		case ev := <-w.Events:
			if ignored(ev.Name) {
				continue
			}
			timer = time.After(Debounce)
		case err := <-w.Errors:
			s.logf("watch: %v", err)
		case <-timer:
			timer = nil
			start := time.Now()
			page, more, err := s.build()
			stamp := start.Format("15:04:05")
			if err != nil {
				s.logf("%s  build failed, last good page kept:\n%v", stamp, err)
				// The same banner a failed build writes on its page, over
				// the last good one; the next good build reloads it away.
				good := ""
				if st, e := os.Stat(lastPage(s)); e == nil {
					good = st.ModTime().Format("2006-01-02 15:04:05")
				}
				data, _ := json.Marshal(failpage.Banner(s.doc, err.Error(), start, good))
				s.broadcast(event{"builderror", string(data)})
				continue
			}
			s.mu.Lock()
			old := s.page
			s.page = page
			s.mu.Unlock()
			if filepath.Dir(old) != filepath.Dir(page) {
				_ = os.RemoveAll(filepath.Dir(old))
			}
			add(more)
			s.logf("%s  rebuilt in %.1fs", stamp, time.Since(start).Seconds())
			s.broadcast(event{"reload", "{}"})
		}
	}
}

// inputs are the kinds of file a page can be made of. Anything else beside
// the source — a log, the built .html, an editor's swap file — is not, and a
// log written on every rebuild rebuilt the page in a loop.
var inputs = map[string]bool{
	".md": true, ".markdown": true, ".yaml": true, ".yml": true, ".json": true,
	".csv": true, ".tsv": true, ".d2": true, ".mmd": true,
	".svg": true, ".png": true, ".jpg": true, ".jpeg": true, ".gif": true, ".webp": true,
}

// ignored is a file whose change cannot change the page.
func ignored(path string) bool {
	b := filepath.Base(path)
	if strings.HasPrefix(b, ".") || strings.HasSuffix(b, "~") {
		return true
	}
	return !inputs[strings.ToLower(filepath.Ext(b))]
}

// lastPage is the last good page's path.
func lastPage(s *Server) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.page
}
