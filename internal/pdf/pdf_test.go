package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/jpeg"
	"regexp"
	"strconv"
	"testing"
)

// A wrong offset in the xref opens in forgiving readers and fails in the
// rest: every entry must point at its own object.
func TestImagesXref(t *testing.T) {
	var pic bytes.Buffer
	if err := jpeg.Encode(&pic, image.NewRGBA(image.Rect(0, 0, 8, 4)), nil); err != nil {
		t.Fatal(err)
	}
	out, err := Images([][]byte{pic.Bytes(), pic.Bytes()}, 960, 540)
	if err != nil {
		t.Fatal(err)
	}
	m := regexp.MustCompile(`startxref\n(\d+)\n`).FindSubmatch(out)
	if m == nil {
		t.Fatal("no startxref")
	}
	at, _ := strconv.Atoi(string(m[1]))
	if !bytes.HasPrefix(out[at:], []byte("xref\n0 9\n")) {
		t.Fatalf("startxref %d does not point at the xref of 9 entries: %q", at, out[at:at+12])
	}
	entries := regexp.MustCompile(`(\d{10}) 00000 n `).FindAllSubmatch(out[at:], -1)
	if len(entries) != 8 {
		t.Fatalf("%d entries, want 8", len(entries))
	}
	for i, e := range entries {
		off, _ := strconv.Atoi(string(e[1]))
		if want := fmt.Sprintf("%d 0 obj\n", i+1); !bytes.HasPrefix(out[off:], []byte(want)) {
			t.Errorf("entry %d points at %q", i+1, out[off:off+10])
		}
	}
	if !bytes.Contains(out, []byte("/Count 2")) || !bytes.Contains(out, []byte("/Width 8 /Height 4")) {
		t.Error("pages or image size missing")
	}
}
