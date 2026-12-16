package markdown

import (
	"strings"
	"testing"
)

func TestRender(t *testing.T) {
	src := []byte("# Hello\n\n" +
		"| a | b |\n|---|---|\n| 1 | 2 |\n\n" +
		"```go\nfunc main() {}\n```\n")

	body, title, err := Render(src)
	if err != nil {
		t.Fatal(err)
	}

	if title != "Hello" {
		t.Errorf("title = %q, want %q", title, "Hello")
	}

	// One check per configured feature
	for _, want := range []string{
		`<h1 id="hello">Hello</h1>`,    // parser.WithAutoHeadingID
		"<table>",                      // GFM tables
		`<pre class="chroma">`,         // highlighting is on
		`<span class="kd">func</span>`, // ...with classes, not inline styles
	} {
		if !strings.Contains(string(body), want) {
			t.Errorf("body does not contain %q\nbody:\n%s", want, body)
		}
	}
	if strings.Contains(string(body), `style="`) {
		t.Errorf("body has inline styles; highlight.css can't theme them\nbody:\n%s", body)
	}
}

func TestRenderTitle(t *testing.T) {
	tests := []struct {
		name string
		src  string
		want string
	}{
		{"first level-1 heading", "# First\n\n# Second\n", "First"},
		{"level-1 after other content", "intro\n\n# Title\n", "Title"},
		{"setext heading", "Title\n=====\n", "Title"},
		{"only level-2 headings", "## Not a title\n", ""},
		{"no headings", "just text\n", ""},
		{"empty document", "", ""},
	}
	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				_, got, err := Render([]byte(tt.src))
				if err != nil {
					t.Fatal(err)
				}
				if got != tt.want {
					t.Errorf("title = %q, want %q", got, tt.want)
				}
			},
		)
	}
}

func TestDefaultHighlightThemeExists(t *testing.T) {
	if !HighlightThemeExists(DefaultHighlightTheme) {
		t.Fatalf("default theme %q is not a Chroma theme", DefaultHighlightTheme)
	}
}

func TestHighlightCSS(t *testing.T) {
	css, err := HighlightCSS(DefaultHighlightTheme)
	if err != nil {
		t.Fatal(err)
	}

	for _, want := range []string{
		"@layer highlight",                     // page CSS can override it
		"@media (prefers-color-scheme: light)", // follows the OS...
		"@media (prefers-color-scheme: dark)",
		`:root:not([data-theme="dark"])`, // ...unless the user chose
		`:root[data-theme="light"]`,      // the user's choice wins
		`:root[data-theme="dark"]`,
		".chroma .kd", // the class Render emits
	} {
		if !strings.Contains(string(css), want) {
			t.Errorf("CSS does not contain %q", want)
		}
	}
}

func TestHighlightCSSUnknownTheme(t *testing.T) {
	if _, err := HighlightCSS("no-such-theme"); err == nil {
		t.Fatal("HighlightCSS(no-such-theme): want an error")
	}
}
