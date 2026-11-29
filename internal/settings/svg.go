package settings

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
)

const (
	svgNamespace = "http://www.w3.org/2000/svg"

	// A logo is a small piece of artwork. These limits make it impossible for
	// a crafted file to exhaust the server with an extremely deep tree while
	// still leaving plenty of room for real-world vector logos.
	maxSVGDepth    = 256
	maxSVGElements = 200000
)

var errUnsafeSVG = errors.New("SVG отклонён")

// allowedSVGElements is an explicit allowlist. Anything not listed here is
// rejected instead of being copied through, so future SVG additions cannot
// silently become an attack surface. The basic shape elements cover logos
// produced by common editors; gradients keep multi-colour logos intact.
var allowedSVGElements = map[string]bool{
	"svg":            true,
	"g":              true,
	"defs":           true,
	"path":           true,
	"rect":           true,
	"circle":         true,
	"ellipse":        true,
	"polygon":        true,
	"polyline":       true,
	"line":           true,
	"title":          true,
	"desc":           true,
	"linearGradient": true,
	"radialGradient": true,
	"stop":           true,
}

// allowedSVGAttributes contains geometry, grouping, paint and presentation
// attributes that a normal logo needs. Event handlers (on*), links (href,
// xlink:href), style and animation/reference attributes are intentionally
// absent and therefore rejected.
var allowedSVGAttributes = map[string]bool{
	"id":                  true,
	"version":             true,
	"width":               true,
	"height":              true,
	"viewBox":             true,
	"preserveAspectRatio": true,
	"x":                   true,
	"y":                   true,
	"x1":                  true,
	"y1":                  true,
	"x2":                  true,
	"y2":                  true,
	"cx":                  true,
	"cy":                  true,
	"r":                   true,
	"rx":                  true,
	"ry":                  true,
	"d":                   true,
	"points":              true,
	"transform":           true,
	"gradientTransform":   true,
	"fill":                true,
	"fill-opacity":        true,
	"fill-rule":           true,
	"stroke":              true,
	"stroke-width":        true,
	"stroke-opacity":      true,
	"stroke-linecap":      true,
	"stroke-linejoin":     true,
	"stroke-miterlimit":   true,
	"stroke-dasharray":    true,
	"stroke-dashoffset":   true,
	"opacity":             true,
	"color":               true,
	"paint-order":         true,
	"vector-effect":       true,
	"stop-color":          true,
	"stop-opacity":        true,
	"offset":              true,
	"gradientUnits":       true,
	"spreadMethod":        true,
	"fx":                  true,
	"fy":                  true,
	"clip-path":           true,
	"clip-rule":           true,
	"display":             true,
	"visibility":          true,
	"shape-rendering":     true,
}

// sanitizeLogoSVG rebuilds an SVG from an explicit allowlist using a real XML
// parser. It never writes the original bytes: comments, processing
// instructions, unknown elements and unknown attributes are dropped or
// rejected. DOCTYPE and XML directives are rejected outright, and the Go XML
// decoder does not resolve external or custom entities.
func sanitizeLogoSVG(data []byte) ([]byte, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true

	var out bytes.Buffer
	encoder := xml.NewEncoder(&out)

	depth := 0
	elements := 0
	rootSeen := false
	rootClosed := false
	xmlDeclarationSeen := false

	for {
		token, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: некорректный XML: %v", errUnsafeSVG, err)
		}

		switch value := token.(type) {
		case xml.ProcInst:
			if rootSeen || xmlDeclarationSeen {
				return nil, fmt.Errorf("%w: XML-инструкции в логотипе запрещены", errUnsafeSVG)
			}
			if !strings.EqualFold(value.Target, "xml") {
				return nil, fmt.Errorf("%w: XML-инструкции в логотипе запрещены", errUnsafeSVG)
			}
			xmlDeclarationSeen = true

		case xml.Directive:
			return nil, fmt.Errorf("%w: DOCTYPE и XML-директивы запрещены", errUnsafeSVG)

		case xml.Comment:
			// Comments carry no rendering information and are deliberately
			// removed from the stored sanitized file.

		case xml.StartElement:
			if rootClosed {
				return nil, fmt.Errorf("%w: данные после корневого элемента запрещены", errUnsafeSVG)
			}
			if depth == 0 {
				if rootSeen {
					return nil, fmt.Errorf("%w: в логотипе должен быть один корневой элемент", errUnsafeSVG)
				}
				if value.Name.Local != "svg" ||
					(value.Name.Space != "" && value.Name.Space != svgNamespace) {
					return nil, fmt.Errorf("%w: корневой элемент должен быть svg", errUnsafeSVG)
				}
				rootSeen = true
			} else {
				if !allowedSVGElements[value.Name.Local] ||
					(value.Name.Space != "" && value.Name.Space != svgNamespace) {
					return nil, fmt.Errorf(
						"%w: элемент %q не разрешён",
						errUnsafeSVG,
						value.Name.Local,
					)
				}
				elements++
				if elements > maxSVGElements {
					return nil, fmt.Errorf("%w: слишком много элементов", errUnsafeSVG)
				}
				if depth >= maxSVGDepth {
					return nil, fmt.Errorf("%w: слишком глубокая вложенность", errUnsafeSVG)
				}
			}

			sanitized, err := sanitizeSVGStartElement(value, depth == 0)
			if err != nil {
				return nil, err
			}
			if err := encoder.EncodeToken(sanitized); err != nil {
				return nil, fmt.Errorf("%w: не удалось собрать SVG", errUnsafeSVG)
			}
			depth++

		case xml.EndElement:
			if depth == 0 {
				return nil, fmt.Errorf("%w: лишний закрывающий элемент", errUnsafeSVG)
			}
			depth--
			if err := encoder.EncodeToken(xml.EndElement{
				Name: xml.Name{Local: value.Name.Local},
			}); err != nil {
				return nil, fmt.Errorf("%w: не удалось собрать SVG", errUnsafeSVG)
			}
			if depth == 0 {
				rootClosed = true
			}

		case xml.CharData:
			if !rootSeen || rootClosed {
				if len(bytes.TrimSpace(value)) != 0 {
					return nil, fmt.Errorf("%w: текст вне корневого элемента запрещён", errUnsafeSVG)
				}
				continue
			}
			if err := encoder.EncodeToken(xml.CharData(append([]byte(nil), value...))); err != nil {
				return nil, fmt.Errorf("%w: не удалось собрать SVG", errUnsafeSVG)
			}
		}
	}

	if !rootSeen || !rootClosed || depth != 0 {
		return nil, fmt.Errorf("%w: файл не содержит завершённого элемента svg", errUnsafeSVG)
	}

	if err := encoder.Flush(); err != nil {
		return nil, fmt.Errorf("%w: не удалось собрать SVG", errUnsafeSVG)
	}

	return out.Bytes(), nil
}

func sanitizeSVGStartElement(element xml.StartElement, root bool) (xml.StartElement, error) {
	clean := xml.StartElement{Name: xml.Name{Local: element.Name.Local}}

	if root {
		// Always emit a canonical SVG namespace. A missing namespace is common
		// in hand-written files; an incorrect default namespace is rejected
		// below rather than being silently rewritten.
		clean.Attr = append(clean.Attr, xml.Attr{
			Name:  xml.Name{Local: "xmlns"},
			Value: svgNamespace,
		})
	}

	for _, attr := range element.Attr {
		local := attr.Name.Local

		// Namespace declarations are not copied. The root always receives the
		// canonical SVG namespace above, and prefixed attributes are rejected.
		if attr.Name.Space == "xmlns" {
			continue
		}
		if attr.Name.Space == "" && local == "xmlns" {
			if !root || attr.Value != svgNamespace {
				return xml.StartElement{}, fmt.Errorf(
					"%w: неверное пространство имён SVG",
					errUnsafeSVG,
				)
			}
			continue
		}
		if attr.Name.Space != "" {
			return xml.StartElement{}, fmt.Errorf(
				"%w: атрибуты с пространством имён %q запрещены",
				errUnsafeSVG,
				attr.Name.Space,
			)
		}

		if strings.HasPrefix(strings.ToLower(local), "on") {
			return xml.StartElement{}, fmt.Errorf(
				"%w: обработчики событий %q запрещены",
				errUnsafeSVG,
				local,
			)
		}
		if local == "style" {
			return xml.StartElement{}, fmt.Errorf("%w: CSS-стили в атрибутах запрещены", errUnsafeSVG)
		}
		if !allowedSVGAttributes[local] {
			return xml.StartElement{}, fmt.Errorf(
				"%w: атрибут %q не разрешён",
				errUnsafeSVG,
				local,
			)
		}
		if err := validateSVGAttributeValue(local, attr.Value); err != nil {
			return xml.StartElement{}, err
		}

		clean.Attr = append(clean.Attr, xml.Attr{
			Name:  xml.Name{Local: local},
			Value: attr.Value,
		})
	}

	return clean, nil
}

func validateSVGAttributeValue(name, value string) error {
	// Presentation and geometry values are plain ASCII. Restricting them to
	// printable ASCII also makes the URL scan below unambiguous and rejects
	// control characters and CSS escape tricks.
	for _, r := range value {
		switch r {
		case '\t', '\n', '\r':
			continue
		}
		if r < 0x20 || r > 0x7e {
			return fmt.Errorf("%w: недопустимые символы в атрибуте %q", errUnsafeSVG, name)
		}
	}

	if err := validateSVGURLReferences(value); err != nil {
		return err
	}

	lower := strings.ToLower(value)
	for _, forbidden := range []string{
		"javascript:",
		"vbscript:",
		"data:",
		"file:",
		"http:",
		"https:",
		"ftp:",
		"expression",
		"-moz-binding",
		"behavior:",
		"@import",
		"/*",
		"*/",
		"<",
		">",
		`\`,
	} {
		if strings.Contains(lower, forbidden) {
			return fmt.Errorf("%w: опасное значение атрибута %q", errUnsafeSVG, name)
		}
	}

	if name == "id" && value != "" && !validSVGID(value) {
		return fmt.Errorf("%w: недопустимый идентификатор %q", errUnsafeSVG, value)
	}

	return nil
}

// validateSVGURLReferences permits only same-document references such as
// fill="url(#gradient)". Any external URL, data URI or malformed url() value
// is rejected, including obfuscated forms with comments or CSS escapes (those
// characters are rejected before this function runs).
func validateSVGURLReferences(value string) error {
	lower := strings.ToLower(value)
	for offset := 0; offset < len(lower); {
		index := strings.Index(lower[offset:], "url")
		if index < 0 {
			return nil
		}
		start := offset + index
		position := start + 3
		for position < len(value) && isSVGSpace(value[position]) {
			position++
		}
		if position >= len(value) || value[position] != '(' {
			offset = start + 3
			continue
		}
		position++
		for position < len(value) && isSVGSpace(value[position]) {
			position++
		}
		if position >= len(value) || value[position] != '#' {
			return fmt.Errorf("%w: внешние ссылки в SVG запрещены", errUnsafeSVG)
		}
		position++
		idStart := position
		for position < len(value) && isSVGIDChar(value[position]) {
			position++
		}
		if position == idStart {
			return fmt.Errorf("%w: некорректная внутренняя ссылка в SVG", errUnsafeSVG)
		}
		for position < len(value) && isSVGSpace(value[position]) {
			position++
		}
		if position >= len(value) || value[position] != ')' {
			return fmt.Errorf("%w: некорректная ссылка в SVG", errUnsafeSVG)
		}
		offset = position + 1
	}
	return nil
}

func isSVGSpace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\n' || value == '\r'
}

func isSVGIDChar(value byte) bool {
	return value >= 'a' && value <= 'z' ||
		value >= 'A' && value <= 'Z' ||
		value >= '0' && value <= '9' ||
		value == '_' || value == '-' || value == '.'
}

func validSVGID(value string) bool {
	if value == "" {
		return false
	}
	first := value[0]
	if !(first >= 'a' && first <= 'z' ||
		first >= 'A' && first <= 'Z' ||
		first == '_') {
		return false
	}
	for i := 1; i < len(value); i++ {
		if !isSVGIDChar(value[i]) {
			return false
		}
	}
	return true
}
