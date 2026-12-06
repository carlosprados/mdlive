package site

import (
	"bytes"
	"encoding/base64"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A library left inline is 2 MB on every page; one split wrongly is a page
// that loads without it, or a page that changes when nothing did.
func TestSplit(t *testing.T) {
	big := strings.Repeat("x=1;", minInline)
	font := base64.StdEncoding.EncodeToString([]byte("FACE"))
	css := "@font-face{src:url(data:font/woff2;base64," + font + ")}" + strings.Repeat(".a{}", minInline)
	page := `<html><head>
<script src="data:application/javascript;base64,` + base64.StdEncoding.EncodeToString([]byte("lib()")) + `"></script>
<script id="q" type="text/javascript">` + big + `</script>
<script>small()</script>
<script type="application/json" id="cfg">` + strings.Repeat(" ", minInline) + `{}</script>
<!-- <script>` + big + `</script> -->
<link href="data:text/css;base64,` + base64.StdEncoding.EncodeToString([]byte(css)) + `" rel="stylesheet">
<style>` + css + `</style>
<link rel="icon" href="data:image/svg+xml;base64,PHN2Zy8+">
</head></html>`
	out, files, err := Split([]byte(page), "/live/_mdlive/")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		`<script id="q" type="text/javascript" src="/live/_mdlive/`,
		`<script>small()</script>`,
		`<script type="application/json" id="cfg">`,
		`<!-- <script>`,
		`<link rel="icon" href="data:image/svg+xml`,
		`<link rel="stylesheet" href="/live/_mdlive/`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s", want)
		}
	}
	if strings.Contains(s, "data:application/javascript") || strings.Contains(s, "data:text/css") || strings.Contains(s, "data:font") {
		t.Errorf("a library stayed inside the page")
	}
	// lib, the big script, one stylesheet (the link and the style are the
	// same bytes, so the same file) and its face.
	if len(files) != 4 {
		t.Errorf("want 4 files, got %d", len(files))
	}
	var face string
	for n, raw := range files {
		if !Shared(n) {
			t.Errorf("%s is not a shared name", n)
		}
		if bytes.Equal(raw, []byte("FACE")) {
			face = n
		}
	}
	if !strings.HasSuffix(face, ".woff2") {
		t.Fatalf("the face was not split out: %q", face)
	}
	for n, raw := range files {
		if strings.HasSuffix(n, ".css") && !strings.Contains(string(raw), "url("+face+")") {
			t.Errorf("the stylesheet does not name its face beside it")
		}
	}
	again, _, _ := Split([]byte(page), "/live/_mdlive/")
	if !bytes.Equal(out, again) {
		t.Error("two splits of one page differ")
	}

	// refs and unused, on disk.
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, Dir), 0o755)
	os.MkdirAll(filepath.Join(dir, "p"), 0o755)
	for n, raw := range files {
		os.WriteFile(filepath.Join(dir, Dir, n), raw, 0o644)
	}
	os.WriteFile(filepath.Join(dir, Dir, "0123456789abcdef.js"), []byte("old"), 0o644)
	os.WriteFile(filepath.Join(dir, "p", "index.html"), out, 0o644)
	refs, err := Refs(filepath.Join(dir, "p", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if len(refs) != 4 || !strings.HasPrefix(refs[0], Dir+"/") {
		t.Errorf("refs: %v", refs)
	}
	unused, err := Unused(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(unused) != 1 || unused[0] != "0123456789abcdef.js" {
		t.Errorf("unused: %v", unused)
	}
	os.Remove(filepath.Join(dir, Dir, face))
	if _, err := Refs(filepath.Join(dir, "p", "index.html")); err == nil || !strings.Contains(err.Error(), face) {
		t.Errorf("a missing face must stop refs: %v", err)
	}
}

// A diagram's own <style> (Mermaid writes one of 5 KB or more) moved to a
// <link> inside its <svg> is never loaded: the diagram comes out blank.
func TestSplitKeepsSVGStyle(t *testing.T) {
	css := strings.Repeat(".n{fill:red}", minInline)
	page := `<p><svg viewBox="0 0 1 1"><style>` + css + `</style><g><svg><rect/></svg></g><style>` + css + `</style></svg></p><style>` + css + `</style>`
	out, files, err := Split([]byte(page), "/_mdlive/")
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(out), "<style>"); n != 2 {
		t.Errorf("want both styles inside the svg kept, %d kept", n)
	}
	if !strings.HasSuffix(string(out), `<link rel="stylesheet" href="/_mdlive/`+firstName(files)+`">`) || len(files) != 1 {
		t.Errorf("the page's own style after the svg was not split: %s", out[len(out)-80:])
	}
}

func firstName(files map[string][]byte) string {
	for n := range files {
		return n
	}
	return ""
}

// A slide's background stayed in every page as 300 KB of base64, twice; a
// picture that belongs to an inline drawing, or one no browser shows by
// type, stays where it is.
func TestSplitPictures(t *testing.T) {
	jpg := base64.StdEncoding.EncodeToString([]byte("JPEG"))
	page := `<img class="mdlive-dark" src="data:image/svg+xml;base64,PHN2Zy8+" alt>
<section id="t" data-background-image="data:image/jpeg;base64,` + jpg + `" data-background-opacity="0.3">
<h2 data-background-image="data:image/jpeg;base64,` + jpg + `">T</h2>
<svg><image href="data:image/png;base64,UE5H"/><img src="data:image/png;base64,UE5H"></svg>
<img src="data:image/tiff;base64,VElGRg==">`
	out, files, err := Split([]byte(page), "/live/_mdlive/")
	if err != nil {
		t.Fatal(err)
	}
	s := string(out)
	for _, want := range []string{
		`<img class="mdlive-dark" src="/live/_mdlive/`,
		`.svg" alt>`,
		`<section id="t" data-background-image="/live/_mdlive/`,
		`.jpg" data-background-opacity="0.3">`,
		`<h2 data-background-image="/live/_mdlive/`,
		`<svg><image href="data:image/png;base64,UE5H"/><img src="data:image/png;base64,UE5H"></svg>`,
		`<img src="data:image/tiff;base64,VElGRg==">`,
	} {
		if !strings.Contains(s, want) {
			t.Errorf("missing %s in\n%s", want, s)
		}
	}
	// The logo and one JPEG, shared by the section and its heading.
	if len(files) != 2 {
		t.Errorf("want 2 files, got %v", len(files))
	}
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, Dir), 0o755)
	for n, raw := range files {
		os.WriteFile(filepath.Join(dir, Dir, n), raw, 0o644)
	}
	os.WriteFile(filepath.Join(dir, "index.html"), out, 0o644)
	if unused, err := Unused(dir); err != nil || len(unused) != 0 {
		t.Errorf("a page's pictures counted as unused: %v, %v", unused, err)
	}
}
