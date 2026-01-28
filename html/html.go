// Package html provides HTML parsing functionality
package html

import (
	"strings"
	"unicode"

	"gobrowser/dom"
)

// Void elements that don't need closing tags
var voidElements = map[string]bool{
	"area": true, "base": true, "br": true, "col": true, "embed": true,
	"hr": true, "img": true, "input": true, "link": true, "meta": true,
	"param": true, "source": true, "track": true, "wbr": true,
}

// Raw text elements that contain unparsed content
var rawTextElements = map[string]bool{
	"style":  true,
	"script": true,
}

// Parser represents an HTML parser
type Parser struct {
	input  string
	cursor int
}

// ParseDocument parses an HTML document from source
func ParseDocument(source string) *dom.Document {
	parser := &Parser{input: source, cursor: 0}
	return parser.parseDocument()
}

func (p *Parser) parseDocument() *dom.Document {
	stack := []*dom.Element{
		{
			Name:       "#document",
			Attributes: dom.NewAttributes(),
			Children:   make([]dom.Node, 0),
		},
	}

	for {
		fragment := p.nextFragment()
		if fragment == nil {
			break
		}

		switch f := fragment.(type) {
		case *textFragment:
			text := decodeEntities(f.text)
			if strings.TrimSpace(text) != "" {
				stack[len(stack)-1].Children = append(
					stack[len(stack)-1].Children,
					&dom.Text{Content: text},
				)
			}
		case *startTagFragment:
			if f.selfClosing || voidElements[f.name] {
				stack[len(stack)-1].Children = append(
					stack[len(stack)-1].Children,
					&dom.Element{
						Name:       f.name,
						Attributes: f.attributes,
						Children:   make([]dom.Node, 0),
					},
				)
				continue
			}

			if rawTextElements[f.name] {
				stack = append(stack, &dom.Element{
					Name:       f.name,
					Attributes: f.attributes,
					Children:   make([]dom.Node, 0),
				})
				text := p.consumeRawTextUntilEndTag(f.name)
				if text != "" {
					stack[len(stack)-1].Children = append(
						stack[len(stack)-1].Children,
						&dom.Text{Content: text},
					)
				}
				p.closeElement(&stack, f.name)
				continue
			}

			stack = append(stack, &dom.Element{
				Name:       f.name,
				Attributes: f.attributes,
				Children:   make([]dom.Node, 0),
			})
		case *endTagFragment:
			p.closeElement(&stack, f.name)
		}
	}

	// Close any remaining open elements
	for len(stack) > 1 {
		p.closeTop(&stack)
	}

	return &dom.Document{Root: stack[0]}
}

func (p *Parser) closeElement(stack *[]*dom.Element, name string) {
	if len(*stack) <= 1 {
		return
	}

	// Find the element in the stack
	for i := len(*stack) - 1; i >= 0; i-- {
		if (*stack)[i].Name == name {
			// Close all elements from current position to found element
			for len(*stack) > i {
				p.closeTop(stack)
			}
			return
		}
	}
}

func (p *Parser) closeTop(stack *[]*dom.Element) {
	if len(*stack) <= 1 {
		return
	}

	element := (*stack)[len(*stack)-1]
	*stack = (*stack)[:len(*stack)-1]
	(*stack)[len(*stack)-1].Children = append(
		(*stack)[len(*stack)-1].Children,
		element,
	)
}

type fragment interface{}

type textFragment struct {
	text string
}

type startTagFragment struct {
	name        string
	attributes  dom.Attributes
	selfClosing bool
}

type endTagFragment struct {
	name string
}

func (p *Parser) nextFragment() fragment {
	if p.cursor >= len(p.input) {
		return nil
	}

	if p.input[p.cursor] != '<' {
		return &textFragment{text: p.consumeTextUntil('<')}
	}

	// Skip comments
	if p.startsWith("<!--") {
		p.consumeComment()
		return p.nextFragment()
	}

	// Skip DOCTYPE and processing instructions
	if p.startsWith("<!") || p.startsWith("<?") {
		p.consumeUntil('>')
		return p.nextFragment()
	}

	p.cursor++ // skip '<'
	raw := p.consumeUntil('>')
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return p.nextFragment()
	}

	isEnd := strings.HasPrefix(raw, "/")
	raw = strings.TrimPrefix(raw, "/")
	raw = strings.TrimSpace(raw)

	name, rest, selfClosing := parseTagName(raw)
	if name == "" {
		return p.nextFragment()
	}

	name = strings.ToLower(name)

	if isEnd {
		return &endTagFragment{name: name}
	}

	attrs := parseAttributes(rest)
	return &startTagFragment{
		name:        name,
		attributes:  attrs,
		selfClosing: selfClosing,
	}
}

func (p *Parser) consumeTextUntil(delimiter byte) string {
	start := p.cursor
	for p.cursor < len(p.input) && p.input[p.cursor] != delimiter {
		p.cursor++
	}
	return p.input[start:p.cursor]
}

func (p *Parser) consumeUntil(delimiter byte) string {
	start := p.cursor
	for p.cursor < len(p.input) && p.input[p.cursor] != delimiter {
		p.cursor++
	}
	result := p.input[start:p.cursor]
	if p.cursor < len(p.input) {
		p.cursor++ // skip delimiter
	}
	return result
}

func (p *Parser) startsWith(s string) bool {
	return strings.HasPrefix(p.input[p.cursor:], s)
}

func (p *Parser) consumeComment() {
	if !p.startsWith("<!--") {
		return
	}
	p.cursor += len("<!--")
	if idx := strings.Index(p.input[p.cursor:], "-->"); idx != -1 {
		p.cursor += idx + len("-->")
	} else {
		p.cursor = len(p.input)
	}
}

func (p *Parser) consumeRawTextUntilEndTag(tagName string) string {
	start := p.cursor
	endTag := "</" + tagName + ">"
	lowerEndTag := "</" + strings.ToLower(tagName) + ">"

	for p.cursor < len(p.input) {
		remaining := p.input[p.cursor:]
		if strings.HasPrefix(strings.ToLower(remaining), lowerEndTag) {
			text := p.input[start:p.cursor]
			p.cursor += len(endTag)
			return text
		}
		p.cursor++
	}

	return p.input[start:]
}

func parseTagName(contents string) (name, rest string, selfClosing bool) {
	trimmed := strings.TrimRightFunc(contents, unicode.IsSpace)
	selfClosing = strings.HasSuffix(trimmed, "/")
	trimmed = strings.TrimSuffix(trimmed, "/")

	// Find end of tag name
	nameEnd := 0
	for i, ch := range trimmed {
		if unicode.IsSpace(ch) || ch == '/' || ch == '>' {
			break
		}
		nameEnd = i + 1
	}

	if nameEnd > len(trimmed) {
		nameEnd = len(trimmed)
	}

	name = trimmed[:nameEnd]
	rest = trimmed[nameEnd:]
	return
}

func parseAttributes(input string) dom.Attributes {
	attrs := dom.NewAttributes()
	input = strings.TrimSpace(input)

	for input != "" {
		input = strings.TrimLeftFunc(input, unicode.IsSpace)
		if input == "" {
			break
		}

		// Find attribute name
		nameEnd := 0
		for i, ch := range input {
			if ch == '=' || unicode.IsSpace(ch) {
				break
			}
			nameEnd = i + 1
		}

		if nameEnd == 0 {
			break
		}

		name := strings.ToLower(input[:nameEnd])
		input = input[nameEnd:]
		input = strings.TrimLeftFunc(input, unicode.IsSpace)

		value := ""
		if strings.HasPrefix(input, "=") {
			input = strings.TrimPrefix(input, "=")
			input = strings.TrimLeftFunc(input, unicode.IsSpace)

			if strings.HasPrefix(input, "\"") {
				input = strings.TrimPrefix(input, "\"")
				if idx := strings.Index(input, "\""); idx != -1 {
					value = input[:idx]
					input = input[idx+1:]
				} else {
					value = input
					input = ""
				}
			} else if strings.HasPrefix(input, "'") {
				input = strings.TrimPrefix(input, "'")
				if idx := strings.Index(input, "'"); idx != -1 {
					value = input[:idx]
					input = input[idx+1:]
				} else {
					value = input
					input = ""
				}
			} else {
				// Unquoted value
				valEnd := 0
				for i, ch := range input {
					if unicode.IsSpace(ch) {
						break
					}
					valEnd = i + 1
				}
				value = input[:valEnd]
				input = input[valEnd:]
			}
		}

		switch name {
		case "id":
			attrs.ID = value
		case "class":
			attrs.Classes = strings.Fields(value)
		case "style":
			attrs.Style = value
		default:
			attrs.Others[name] = value
		}
	}

	return attrs
}

// HTML entity decoding
var entityMap = map[string]string{
	"&amp;":   "&",
	"&lt;":    "<",
	"&gt;":    ">",
	"&quot;":  "\"",
	"&apos;":  "'",
	"&nbsp;":  " ",
	"&#39;":   "'",
}

func decodeEntities(text string) string {
	result := text
	for entity, char := range entityMap {
		result = strings.ReplaceAll(result, entity, char)
	}
	return result
}
