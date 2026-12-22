package assets

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"
)

var (
	tokenUse = regexp.MustCompile(`var\(\s*(--[a-zA-Z0-9-]+)`)
	tokenDef = regexp.MustCompile(`(--[a-zA-Z0-9-]+)\s*:`)
)

// coreStylesheets are loaded on every page, whichever style is selected.
var coreStylesheets = []string{"base.css", "layout.css"}

// requiredTokens returns the custom properties a style must define: those
// the core stylesheets use but do not define themselves. A property they
// define (such as --callout-accent, set per callout type, or
// --sidebar-width) is internal to them.
func requiredTokens(base string) map[string]bool {
	defined := map[string]bool{}
	for _, m := range tokenDef.FindAllStringSubmatch(base, -1) {
		defined[m[1]] = true
	}

	required := map[string]bool{}
	for _, m := range tokenUse.FindAllStringSubmatch(base, -1) {
		if !defined[m[1]] {
			required[m[1]] = true
		}
	}
	return required
}

// TestStylesDefineCoreTokens checks that every style defines each custom
// property the core stylesheets use. A missing one would silently leave
// colors or sizes unset in that style.
func TestStylesDefineCoreTokens(t *testing.T) {
	var core strings.Builder
	for _, name := range coreStylesheets {
		css, err := fs.ReadFile(FS, name)
		if err != nil {
			t.Fatal(err)
		}
		core.Write(css)
	}

	tokens := requiredTokens(core.String())
	if len(tokens) == 0 {
		t.Fatal("core stylesheets need no custom properties; the token check is not finding them")
	}

	for _, name := range StyleNames() {
		css, err := fs.ReadFile(FS, "styles/"+name+".css")
		if err != nil {
			t.Fatal(err)
		}
		defined := map[string]bool{}
		for _, m := range tokenDef.FindAllStringSubmatch(string(css), -1) {
			defined[m[1]] = true
		}
		for token := range tokens {
			if !defined[token] {
				t.Errorf("style %q does not define %s", name, token)
			}
		}
	}
}

func TestRequiredTokens(t *testing.T) {
	base := `
.alert { --callout-accent: var(--surface); color: var(--callout-accent); }
.alert.note { --callout-accent: var(--info); }
body { background: var( --bg ); }`

	got := requiredTokens(base)
	for _, want := range []string{"--surface", "--info", "--bg"} {
		if !got[want] {
			t.Errorf("requiredTokens: missing %s", want)
		}
	}
	if got["--callout-accent"] {
		t.Error("requiredTokens: --callout-accent is defined in base, so it must not be required")
	}
}
