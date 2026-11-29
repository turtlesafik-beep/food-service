package settings

import (
	"bytes"
	"strings"
	"testing"
)

const validLogoSVG = `<?xml version="1.0" encoding="UTF-8"?>
<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 100 100">
    <!-- a normal vector logo -->
    <title>Test logo</title>
    <defs>
        <linearGradient id="warm" x1="0" y1="0" x2="1" y2="1">
            <stop offset="0" stop-color="#ff6600"/>
            <stop offset="1" stop-color="#ffcc00"/>
        </linearGradient>
    </defs>
    <g fill="none" stroke-linecap="round">
        <path d="M10 10 L90 90" fill="url(#warm)" stroke="#334455" stroke-width="3"/>
        <circle cx="50" cy="50" r="20" fill="#ffffff" fill-opacity="0.8"/>
    </g>
</svg>`

func TestSanitizeLogoSVGPreservesVectorLogo(t *testing.T) {
	sanitized, err := sanitizeLogoSVG([]byte(validLogoSVG))
	if err != nil {
		t.Fatalf("valid logo was rejected: %v", err)
	}

	for _, expected := range []string{
		`<svg xmlns="http://www.w3.org/2000/svg"`,
		`viewBox="0 0 100 100"`,
		`<path`,
		`d="M10 10 L90 90"`,
		`fill="url(#warm)"`,
		`stroke="#334455"`,
		`<linearGradient id="warm"`,
		`stop-color="#ff6600"`,
		`<circle`,
	} {
		if !strings.Contains(string(sanitized), expected) {
			t.Errorf("sanitized SVG is missing %q:\n%s", expected, sanitized)
		}
	}

	// Comments and the XML declaration are not copied into the stored file.
	for _, unexpected := range []string{"<!--", "<?xml", "<!DOCTYPE"} {
		if bytes.Contains(sanitized, []byte(unexpected)) {
			t.Errorf("sanitized SVG still contains %q:\n%s", unexpected, sanitized)
		}
	}
}

func TestSanitizeLogoSVGAcceptsSVGWithoutNamespace(t *testing.T) {
	sanitized, err := sanitizeLogoSVG([]byte(`<svg viewBox="0 0 10 10"><rect width="10" height="10" fill="#000"/></svg>`))
	if err != nil {
		t.Fatalf("namespace-less SVG was rejected: %v", err)
	}
	if !strings.Contains(string(sanitized), `xmlns="http://www.w3.org/2000/svg"`) {
		t.Fatalf("canonical SVG namespace was not added: %s", sanitized)
	}
}

func TestSanitizeLogoSVGRejectsDangerousContent(t *testing.T) {
	tests := map[string]string{
		"script element":         `<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`,
		"onload":                 `<svg xmlns="http://www.w3.org/2000/svg" onload="alert(1)"><path d="M0 0"/></svg>`,
		"onerror":                `<svg xmlns="http://www.w3.org/2000/svg"><image onerror="alert(1)"/></svg>`,
		"foreignObject":          `<svg xmlns="http://www.w3.org/2000/svg"><foreignObject><body xmlns="http://www.w3.org/1999/xhtml">x</body></foreignObject></svg>`,
		"external image":         `<svg xmlns="http://www.w3.org/2000/svg"><image href="https://evil.example/logo.png"/></svg>`,
		"external use":           `<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><use xlink:href="https://evil.example/logo.svg"/></svg>`,
		"external fill":          `<svg xmlns="http://www.w3.org/2000/svg"><rect fill="url(https://evil.example/paint)"/></svg>`,
		"javascript":             `<svg xmlns="http://www.w3.org/2000/svg"><rect fill="javascript:alert(1)"/></svg>`,
		"encoded javascript":     `<svg xmlns="http://www.w3.org/2000/svg"><rect fill="&#x6a;avascript:alert(1)"/></svg>`,
		"style element":          `<svg xmlns="http://www.w3.org/2000/svg"><style>path{fill:url(https://evil.example)}</style></svg>`,
		"style attribute":        `<svg xmlns="http://www.w3.org/2000/svg"><path style="fill:url(https://evil.example)" d="M0 0"/></svg>`,
		"css comment":            `<svg xmlns="http://www.w3.org/2000/svg"><rect fill="url(/**/#x)"/></svg>`,
		"DOCTYPE":                `<!DOCTYPE svg><svg xmlns="http://www.w3.org/2000/svg"/>`,
		"custom entity":          `<!DOCTYPE svg [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><svg xmlns="http://www.w3.org/2000/svg">&xxe;</svg>`,
		"processing instruction": `<?xml-stylesheet href="https://evil.example/x.css"?><svg/>`,
		"anchor":                 `<svg xmlns="http://www.w3.org/2000/svg"><a href="https://evil.example"><path d="M0 0"/></a></svg>`,
		"wrong root":             `<html><body/></html>`,
		"malformed XML":          `<svg><path></svg>`,
		"empty file":             ``,
	}

	for name, input := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := sanitizeLogoSVG([]byte(input)); err == nil {
				t.Fatalf("dangerous SVG was accepted: %s", input)
			}
		})
	}
}
