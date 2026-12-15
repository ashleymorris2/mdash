package markdown

import (
	"bytes"
	"fmt"

	"github.com/alecthomas/chroma/v3"
	chromahtml "github.com/alecthomas/chroma/v3/formatters/html"
	"github.com/alecthomas/chroma/v3/styles"
	highlighting "github.com/yuin/goldmark-highlighting/v3"
	"github.com/yuin/goldmark/v2/parser"
	"github.com/yuin/goldmark/v2/renderer/html"
)

// formatterOptions are shared by the renderer and the CSS, so both agree on
// how tokens are named.
var formatterOptions = []chromahtml.Option{chromahtml.WithClasses(true)}

func highlightParser() parser.Extension {
	return highlighting.NewParser()
}

// highlightRenderer writes fenced code blocks with CSS classes instead of
// inline colors, so the stylesheet decides the colors and can follow the
// page's light/dark mode.
func highlightRenderer() html.Extension {
	return highlighting.NewHTMLRenderer(
		highlighting.WithFormatterOptions(formatterOptions...),
	)
}

// HighlightThemeExists reports whether theme is a known Chroma theme.
func HighlightThemeExists(theme string) bool {
	_, ok := styles.Lookup(theme)
	return ok
}

// HighlightThemes returns the names of all known Chroma themes.
func HighlightThemes() []string {
	return styles.Names()
}

func HighlightCSS(theme string) ([]byte, error) {
	if !HighlightThemeExists(theme) {
		return nil, fmt.Errorf("unknown highlight theme %q", theme)
	}

	light, err := themeCSS(styles.GetForMode(theme, chroma.Light))
	if err != nil {
		return nil, err
	}
	dark, err := themeCSS(styles.GetForMode(theme, chroma.Dark))
	if err != nil {
		return nil, err
	}

	var b bytes.Buffer
	// A layer loses to unlayered rules, so the page's own stylesheet can
	// override any of this (e.g. the code block background) without a
	// specificity fight.
	b.WriteString("@layer highlight {\n")
	writeScoped(&b, "light", "dark", light)
	writeScoped(&b, "dark", "light", dark)
	b.WriteString("}\n")

	return b.Bytes(), nil
}

func writeScoped(b *bytes.Buffer, mode, other string, css []byte) {
	fmt.Fprintf(b, "\n@media (prefers-color-scheme: %s) {\n:root:not([data-theme=%q]) {\n", mode, other)
	b.Write(css)
	fmt.Fprintf(b, "}\n}\n\n:root[data-theme=%q] {\n", mode)
	b.Write(css)
	b.WriteString("}\n")
}

func themeCSS(style *chroma.Style) ([]byte, error) {
	var b bytes.Buffer
	if err := chromahtml.New(formatterOptions...).WriteCSS(&b, style); err != nil {
		return nil, fmt.Errorf("write %s css: %w", style.Name, err)
	}
	return b.Bytes(), nil
}
