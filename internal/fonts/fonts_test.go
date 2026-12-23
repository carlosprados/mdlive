package fonts

import "testing"

// Google's CSS names each block's subset in a comment; only Latin and Latin
// Extended are kept, which is where every Western European letter and the
// euro sign are.
func TestParseKeepsTheLatinSubsets(t *testing.T) {
	css := `/* cyrillic */
@font-face {
  font-family: 'Inter';
  font-style: normal;
  font-weight: 400;
  src: url(https://example.com/cyr.woff2) format('woff2');
  unicode-range: U+0301, U+0400-045F;
}
/* latin-ext */
@font-face {
  font-family: 'Inter';
  font-style: normal;
  font-weight: 400;
  src: url(https://example.com/ext.woff2) format('woff2');
  unicode-range: U+0100-02BA;
}
/* latin */
@font-face {
  font-family: 'Inter';
  font-style: italic;
  font-weight: 600;
  src: url(https://example.com/lat.woff2) format('woff2');
  unicode-range: U+0000-00FF, U+20AC;
}
`
	rules, err := parse(css)
	if err != nil {
		t.Fatal(err)
	}
	if len(rules) != 2 {
		t.Fatalf("%d rules, want latin and latin-ext: %+v", len(rules), rules)
	}
	if rules[1].src != "https://example.com/lat.woff2" || rules[1].style != "italic" || rules[1].weight != "600" || rules[1].unicodeRange != "U+0000-00FF, U+20AC" {
		t.Errorf("latin rule %+v", rules[1])
	}
}

func TestMergeEmbedsAVariableFileOnce(t *testing.T) {
	got := merge([]rule{
		{style: "normal", weight: "400", src: "v.woff2", unicodeRange: "U+0000-00FF"},
		{style: "normal", weight: "600", src: "v.woff2", unicodeRange: "U+0000-00FF"},
		{style: "italic", weight: "400", src: "i.woff2", unicodeRange: "U+0000-00FF"},
	})
	if len(got) != 2 || got[0].weight != "400 600" || got[1].weight != "400" {
		t.Errorf("%+v", got)
	}
}

func TestGoogleURLAsksForTheWeightsOnly(t *testing.T) {
	if got := googleURL(Face{Family: "Roboto Mono", Weights: []int{400}}); got != "https://fonts.googleapis.com/css2?family=Roboto+Mono:wght@400&display=swap" {
		t.Error(got)
	}
	if got := googleURL(Face{Family: "Inter", Weights: []int{600, 400}, Italic: true}); got != "https://fonts.googleapis.com/css2?family=Inter:ital,wght@0,400;0,600;1,400;1,600&display=swap" {
		t.Error(got)
	}
	// A family of one weight is asked for whole: Bebas Neue refuses wght@500.
	if got := googleURL(Face{Family: "Bebas Neue"}); got != "https://fonts.googleapis.com/css2?family=Bebas+Neue&display=swap" {
		t.Error(got)
	}
}
