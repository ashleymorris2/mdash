package assets

import (
	"io/fs"
	"regexp"
	"testing"
)

var (
	tokenUse = regexp.MustCompile(`var\(\s*(--[a-zA-Z0-9-]+)`)
	tokenDef = regexp.MustCompile(`(--[a-zA-Z0-9-]+)\s*:`)
)

// requiredTokens returns the custom properties a style must define: those
// base.css uses but does not define itself. A property base.css defines
// (such as --callout-accent, set per callout type) is internal to base.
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

// TestStylesDefineBaseTokens checks that every style defines each custom
// property base.css uses. A missing one would silently leave colors or sizes
// unset in that style.
func TestStylesDefineBaseTokens(t *testing.T) {
	base, err := fs.ReadFile(FS, "base.css")
	if err != nil {
		t.Fatal(err)
	}

	tokens := requiredTokens(string(base))
	if len(tokens) == 0 {
		t.Fatal("base.css needs no custom properties; the token check is not finding them")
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
