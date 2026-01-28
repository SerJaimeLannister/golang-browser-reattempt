// Package css provides CSS parsing functionality
package css

import (
	"strconv"
	"strings"
	"unicode"
)

// Stylesheet represents a parsed CSS stylesheet
type Stylesheet struct {
	Rules []Rule
}

// Rule represents a CSS rule with selectors and declarations
type Rule struct {
	Selectors    []Selector
	Declarations []Declaration
	Order        uint32
	Media        string
}

// Declaration represents a CSS property-value pair
type Declaration struct {
	Name  string
	Value string
}

// Selector represents a CSS selector
type Selector struct {
	Parts []CompoundSelector
}

// Specificity returns the specificity of this selector
func (s *Selector) Specificity() Specificity {
	spec := Specificity{}
	for _, part := range s.Parts {
		spec = spec.Add(part.Specificity())
	}
	return spec
}

// Specificity represents CSS selector specificity
type Specificity struct {
	IDs     uint16
	Classes uint16
	Tags    uint16
}

// Add adds two specificities together
func (s Specificity) Add(other Specificity) Specificity {
	return Specificity{
		IDs:     s.IDs + other.IDs,
		Classes: s.Classes + other.Classes,
		Tags:    s.Tags + other.Tags,
	}
}

// CompoundSelector represents a single compound selector
type CompoundSelector struct {
	Tag          string
	ID           string
	Classes      []string
	Attributes   []AttributeSelector
	PseudoClasses []PseudoClass
	Unsupported  bool
}

// Specificity returns the specificity of this compound selector
func (c *CompoundSelector) Specificity() Specificity {
	s := Specificity{}
	if c.ID != "" {
		s.IDs = 1
	}
	s.Classes = uint16(len(c.Classes) + len(c.Attributes) + len(c.PseudoClasses))
	if c.Tag != "" {
		s.Tags = 1
	}
	return s
}

// AttributeSelector represents an attribute selector
type AttributeSelector struct {
	Name  string
	Value string
}

// PseudoClass represents a CSS pseudo-class
type PseudoClass int

const (
	PseudoLink PseudoClass = iota
	PseudoVisited
	PseudoHover
	PseudoRoot
	PseudoNthChild
)

// NthChildPattern represents :nth-child() pattern
type NthChildPattern struct {
	A int32
	B int32
}

// Parser represents a CSS parser
type Parser struct {
	input  string
	cursor int
	order  uint32
}

// Parse parses a CSS stylesheet
func Parse(source string) *Stylesheet {
	parser := &Parser{input: source, cursor: 0, order: 0}
	return parser.parseStylesheet()
}

// ParseInline parses inline CSS declarations
func ParseInline(source string) []Declaration {
	return parseDeclarations(source)
}

func (p *Parser) parseStylesheet() *Stylesheet {
	rules := p.parseRules("")
	return &Stylesheet{Rules: rules}
}

func (p *Parser) parseRules(media string) []Rule {
	var rules []Rule

	for p.skipWSAndComments() {
		if p.peekChar() == '@' {
			if p.peekMediaAtRule() {
				p.parseMediaAtRule(&rules, media)
			} else {
				p.skipAtRule()
			}
			continue
		}

		selectorsText := p.consumeUntil('{')
		if selectorsText == "" && p.peekChar() != '{' {
			break
		}

		selectors := parseSelectorGroup(selectorsText)

		if p.peekChar() != '{' {
			break
		}
		p.cursor++

		block := p.consumeBlockContents()
		declarations := parseDeclarations(block)

		if len(selectors) > 0 && len(declarations) > 0 {
			rules = append(rules, Rule{
				Selectors:    selectors,
				Declarations: declarations,
				Order:        p.order,
				Media:        media,
			})
			p.order++
		}
	}

	return rules
}

func (p *Parser) peekMediaAtRule() bool {
	rest := p.input[p.cursor:]
	if !strings.HasPrefix(rest, "@") {
		return false
	}
	keyword := "media"
	if len(rest) < len(keyword)+1 {
		return false
	}
	for i, expected := range keyword {
		actual := rest[i+1]
		if unicode.ToLower(rune(actual)) != expected {
			return false
		}
	}
	after := ' '
	if len(rest) > len(keyword)+1 {
		after = rune(rest[len(keyword)+1])
	}
	return !unicode.IsLetter(after) && after != '-' && after != '_'
}

func (p *Parser) parseMediaAtRule(out *[]Rule, outerMedia string) {
	if p.peekChar() != '@' {
		return
	}
	p.cursor++
	p.consumeUntilWordEnd() // consume "media"

	mediaText := p.consumeUntil('{')
	if p.peekChar() != '{' {
		return
	}
	p.cursor++

	innerCSS := p.consumeBlockContents()
	innerMedia := strings.TrimSpace(mediaText)
	combined := innerMedia
	if outerMedia != "" {
		combined = outerMedia + " and " + innerMedia
	}

	nested := &Parser{input: innerCSS, cursor: 0, order: p.order}
	nestedRules := nested.parseRules(combined)
	*out = append(*out, nestedRules...)
	p.order = nested.order
}

func (p *Parser) consumeUntilWordEnd() string {
	start := p.cursor
	for {
		ch := p.peekChar()
		if ch == 0 || unicode.IsSpace(rune(ch)) || ch == ';' || ch == '{' {
			break
		}
		p.cursor++
	}
	return strings.TrimSpace(p.input[start:p.cursor])
}

func (p *Parser) skipWSAndComments() bool {
	progressed := false
	for {
		before := p.cursor
		p.skipWhitespace()
		p.skipComment()
		if p.cursor == before {
			break
		}
		progressed = true
	}
	return p.cursor < len(p.input) || progressed
}

func (p *Parser) skipWhitespace() {
	for p.cursor < len(p.input) && unicode.IsSpace(rune(p.input[p.cursor])) {
		p.cursor++
	}
}

func (p *Parser) skipComment() {
	if !strings.HasPrefix(p.input[p.cursor:], "/*") {
		return
	}
	p.cursor += 2
	if idx := strings.Index(p.input[p.cursor:], "*/"); idx != -1 {
		p.cursor += idx + 2
	} else {
		p.cursor = len(p.input)
	}
}

func (p *Parser) skipAtRule() {
	if p.peekChar() != '@' {
		return
	}

	for p.cursor < len(p.input) {
		ch := p.input[p.cursor]
		p.cursor++
		if ch == ';' {
			return
		}
		if ch == '{' {
			depth := 1
			for p.cursor < len(p.input) && depth > 0 {
				next := p.input[p.cursor]
				p.cursor++
				if next == '{' {
					depth++
				} else if next == '}' {
					depth--
				}
			}
			return
		}
	}
}

func (p *Parser) peekChar() byte {
	if p.cursor >= len(p.input) {
		return 0
	}
	return p.input[p.cursor]
}

func (p *Parser) consumeUntil(delimiter byte) string {
	start := p.cursor
	for p.cursor < len(p.input) && p.input[p.cursor] != delimiter {
		p.cursor++
	}
	return p.input[start:p.cursor]
}

func (p *Parser) consumeBlockContents() string {
	start := p.cursor
	depth := 1
	for p.cursor < len(p.input) && depth > 0 {
		ch := p.input[p.cursor]
		if ch == '{' {
			depth++
		} else if ch == '}' {
			depth--
			if depth == 0 {
				break
			}
		}
		p.cursor++
	}
	return p.input[start:p.cursor]
}

// parseSelectorGroup parses a comma-separated list of selectors
func parseSelectorGroup(input string) []Selector {
	var selectors []Selector
	parts := splitSelectors(input)
	for _, part := range parts {
		if sel := parseSelector(strings.TrimSpace(part)); sel != nil {
			selectors = append(selectors, *sel)
		}
	}
	return selectors
}

func splitSelectors(input string) []string {
	var parts []string
	depth := 0
	start := 0
	for i, ch := range input {
		switch ch {
		case '(':
			depth++
		case ')':
			depth--
		case ',':
			if depth == 0 {
				parts = append(parts, input[start:i])
				start = i + 1
			}
		}
	}
	if start < len(input) {
		parts = append(parts, input[start:])
	}
	return parts
}

// parseSelector parses a single selector
func parseSelector(input string) *Selector {
	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	var parts []CompoundSelector
	current := CompoundSelector{}

	for input != "" {
		input = strings.TrimLeftFunc(input, unicode.IsSpace)
		if input == "" {
			break
		}

		ch := input[0]
		switch ch {
		case '#':
			if current.Tag != "" || current.ID != "" || len(current.Classes) > 0 {
				parts = append(parts, current)
				current = CompoundSelector{}
			}
			input = input[1:]
			nameEnd := 0
			for i, c := range input {
				if c == '[' || c == ':' || c == '.' || c == '#' || c == '>' || c == '+' || c == '~' || unicode.IsSpace(c) {
					break
				}
				nameEnd = i + 1
			}
			current.ID = input[:nameEnd]
			input = input[nameEnd:]
		case '.':
			if current.Tag != "" || current.ID != "" || len(current.Classes) > 0 {
				parts = append(parts, current)
				current = CompoundSelector{}
			}
			input = input[1:]
			nameEnd := 0
			for i, c := range input {
				if c == '[' || c == ':' || c == '.' || c == '#' || c == '>' || c == '+' || c == '~' || unicode.IsSpace(c) {
					break
				}
				nameEnd = i + 1
			}
			current.Classes = append(current.Classes, input[:nameEnd])
			input = input[nameEnd:]
		case '[':
			input = input[1:]
			attrEnd := strings.Index(input, "]")
			if attrEnd == -1 {
				input = ""
				break
			}
			attr := input[:attrEnd]
			input = input[attrEnd+1:]
			if eqIdx := strings.Index(attr, "="); eqIdx != -1 {
				current.Attributes = append(current.Attributes, AttributeSelector{
					Name:  strings.TrimSpace(attr[:eqIdx]),
					Value: strings.Trim(strings.TrimSpace(attr[eqIdx+1:]), "\"'"),
				})
			} else {
				current.Attributes = append(current.Attributes, AttributeSelector{
					Name: strings.TrimSpace(attr),
				})
			}
		case ':':
			input = input[1:]
			if strings.HasPrefix(input, ":") {
				input = input[1:] // ::pseudo-element
			}
			nameEnd := 0
			for i, c := range input {
				if c == '(' || c == '[' || c == ':' || c == '.' || c == '#' || c == '>' || c == '+' || c == '~' || unicode.IsSpace(c) {
					break
				}
				nameEnd = i + 1
			}
			pseudoName := input[:nameEnd]
			input = input[nameEnd:]
			if strings.HasPrefix(input, "(") {
				// Skip pseudo-class arguments
				depth := 1
				input = input[1:]
				for i, c := range input {
					if c == '(' {
						depth++
					} else if c == ')' {
						depth--
						if depth == 0 {
							input = input[i+1:]
							break
						}
					}
				}
			}
			_ = pseudoName // Store if needed
		case '>':
			if current.Tag != "" || current.ID != "" || len(current.Classes) > 0 || len(current.Attributes) > 0 {
				parts = append(parts, current)
				current = CompoundSelector{}
			}
			current.Unsupported = true
			input = input[1:]
		case '+', '~':
			if current.Tag != "" || current.ID != "" || len(current.Classes) > 0 || len(current.Attributes) > 0 {
				parts = append(parts, current)
				current = CompoundSelector{}
			}
			current.Unsupported = true
			input = input[1:]
		default:
			if current.Tag != "" || current.ID != "" || len(current.Classes) > 0 {
				parts = append(parts, current)
				current = CompoundSelector{}
			}
			nameEnd := 0
			for i, c := range input {
				if c == '[' || c == ':' || c == '.' || c == '#' || c == '>' || c == '+' || c == '~' || unicode.IsSpace(c) {
					break
				}
				nameEnd = i + 1
			}
			current.Tag = strings.ToLower(input[:nameEnd])
			input = input[nameEnd:]
		}
	}

	if current.Tag != "" || current.ID != "" || len(current.Classes) > 0 || len(current.Attributes) > 0 {
		parts = append(parts, current)
	}

	if len(parts) == 0 {
		return nil
	}

	return &Selector{Parts: parts}
}

// parseDeclarations parses CSS declarations from a block
func parseDeclarations(input string) []Declaration {
	var declarations []Declaration
	input = strings.TrimSpace(input)

	for input != "" {
		input = strings.TrimLeftFunc(input, unicode.IsSpace)
		if input == "" {
			break
		}

		// Skip comments
		if strings.HasPrefix(input, "/*") {
			if end := strings.Index(input, "*/"); end != -1 {
				input = input[end+2:]
				continue
			}
			break
		}

		// Find property name
		colonIdx := -1
		depth := 0
		for i, ch := range input {
			if ch == '(' || ch == '{' {
				depth++
			} else if ch == ')' || ch == '}' {
				depth--
			} else if ch == ':' && depth == 0 {
				colonIdx = i
				break
			}
		}

		if colonIdx == -1 {
			break
		}

		name := strings.TrimSpace(input[:colonIdx])
		input = input[colonIdx+1:]

		// Find value end (semicolon or end of string)
		valueEnd := len(input)
		depth = 0
		for i, ch := range input {
			if ch == '(' || ch == '{' {
				depth++
			} else if ch == ')' || ch == '}' {
				depth--
			} else if ch == ';' && depth == 0 {
				valueEnd = i
				break
			}
		}

		value := strings.TrimSpace(input[:valueEnd])
		if valueEnd < len(input) {
			input = input[valueEnd+1:] // skip semicolon
		} else {
			input = ""
		}

		if name != "" && value != "" {
			declarations = append(declarations, Declaration{
				Name:  strings.ToLower(name),
				Value: value,
			})
		}
	}

	return declarations
}

// ParseColor parses a CSS color value
func ParseColor(value string) (r, g, b, a uint8, ok bool) {
	value = strings.TrimSpace(value)
	value = strings.ToLower(value)

	// Named colors
	namedColors := map[string][3]uint8{
		"black":   {0, 0, 0},
		"white":   {255, 255, 255},
		"red":     {255, 0, 0},
		"green":   {0, 128, 0},
		"blue":    {0, 0, 255},
		"yellow":  {255, 255, 0},
		"cyan":    {0, 255, 255},
		"magenta": {255, 0, 255},
		"silver":  {192, 192, 192},
		"gray":    {128, 128, 128},
		"grey":    {128, 128, 128},
		"maroon":  {128, 0, 0},
		"olive":   {128, 128, 0},
		"lime":    {0, 255, 0},
		"aqua":    {0, 255, 255},
		"teal":    {0, 128, 128},
		"navy":    {0, 0, 128},
		"fuchsia": {255, 0, 255},
		"purple":  {128, 0, 128},
		"orange":  {255, 165, 0},
	}

	if rgb, ok := namedColors[value]; ok {
		return rgb[0], rgb[1], rgb[2], 255, true
	}

	// Hex colors
	if strings.HasPrefix(value, "#") {
		hex := value[1:]
		if len(hex) == 3 {
			r = hexDigit(hex[0]) * 17
			g = hexDigit(hex[1]) * 17
			b = hexDigit(hex[2]) * 17
			return r, g, b, 255, true
		} else if len(hex) == 6 {
			r = hexDigit(hex[0])*16 + hexDigit(hex[1])
			g = hexDigit(hex[2])*16 + hexDigit(hex[3])
			b = hexDigit(hex[4])*16 + hexDigit(hex[5])
			return r, g, b, 255, true
		}
	}

	// rgb() / rgba()
	if strings.HasPrefix(value, "rgb") {
		start := strings.Index(value, "(")
		end := strings.Index(value, ")")
		if start != -1 && end != -1 {
			args := value[start+1 : end]
			parts := strings.Split(args, ",")
			if len(parts) >= 3 {
				r64, _ := strconv.ParseFloat(strings.TrimSpace(parts[0]), 64)
				g64, _ := strconv.ParseFloat(strings.TrimSpace(parts[1]), 64)
				b64, _ := strconv.ParseFloat(strings.TrimSpace(parts[2]), 64)
				a64 := 255.0
				if len(parts) >= 4 {
					a64, _ = strconv.ParseFloat(strings.TrimSpace(parts[3]), 64)
					a64 *= 255
				}
				return uint8(r64), uint8(g64), uint8(b64), uint8(a64), true
			}
		}
	}

	return 0, 0, 0, 255, false
}

func hexDigit(b byte) uint8 {
	if b >= '0' && b <= '9' {
		return b - '0'
	}
	if b >= 'a' && b <= 'f' {
		return b - 'a' + 10
	}
	if b >= 'A' && b <= 'F' {
		return b - 'A' + 10
	}
	return 0
}

// ParseLength parses a CSS length value
func ParseLength(value string) (float64, string, bool) {
	value = strings.TrimSpace(value)
	if value == "0" {
		return 0, "px", true
	}

	// Extract numeric part
	numEnd := 0
	for i, ch := range value {
		if (ch >= '0' && ch <= '9') || ch == '.' || ch == '-' {
			numEnd = i + 1
		} else {
			break
		}
	}

	if numEnd == 0 {
		return 0, "", false
	}

	num, err := strconv.ParseFloat(value[:numEnd], 64)
	if err != nil {
		return 0, "", false
	}

	unit := value[numEnd:]
	return num, unit, true
}
