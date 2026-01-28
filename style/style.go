// Package style provides CSS style computation
package style

import (
	"strconv"
	"strings"

	"gobrowser/css"
	"gobrowser/dom"
)

// FontFamily represents font family types
type FontFamily int

const (
	FontSansSerif FontFamily = iota
	FontSerif
	FontMonospace
)

// Color represents an RGBA color
type Color struct {
	R, G, B, A uint8
}

// IsZero returns true if the color is zero/transparent
func (c Color) IsZero() bool {
	return c.R == 0 && c.G == 0 && c.B == 0 && c.A == 0
}

// Common colors
var (
	ColorTransparent = Color{0, 0, 0, 0}
	ColorBlack       = Color{0, 0, 0, 255}
	ColorWhite       = Color{255, 255, 255, 255}
)

// DisplayType represents CSS display property
type DisplayType int

const (
	DisplayBlock DisplayType = iota
	DisplayInline
	DisplayInlineBlock
	DisplayNone
	DisplayFlex
	DisplayTable
	DisplayTableCell
	DisplayTableRow
	DisplayListItem
)

// PositionType represents CSS position property
type PositionType int

const (
	PositionStatic PositionType = iota
	PositionRelative
	PositionAbsolute
	PositionFixed
	PositionSticky
)

// FloatType represents CSS float property
type FloatType int

const (
	FloatNone FloatType = iota
	FloatLeft
	FloatRight
)

// TextAlignType represents CSS text-align property
type TextAlignType int

const (
	TextAlignLeft TextAlignType = iota
	TextAlignCenter
	TextAlignRight
	TextAlignJustify
)

// OverflowType represents CSS overflow property
type OverflowType int

const (
	OverflowVisible OverflowType = iota
	OverflowHidden
	OverflowScroll
	OverflowAuto
)

// ComputedStyle holds all computed CSS properties for an element
type ComputedStyle struct {
	// Display
	Display DisplayType
	// Positioning
	Position   PositionType
	Float      FloatType
	ZIndex     int
	IsZIndexAuto bool
	// Box model
	Width           Value
	Height          Value
	MinWidth        Value
	MinHeight       Value
	MaxWidth        Value
	MaxHeight       Value
	MarginTop       Value
	MarginRight     Value
	MarginBottom    Value
	MarginLeft      Value
	PaddingTop      Value
	PaddingRight    Value
	PaddingBottom   Value
	PaddingLeft     Value
	BorderTopWidth    Value
	BorderRightWidth  Value
	BorderBottomWidth Value
	BorderLeftWidth   Value
	// Colors
	BackgroundColor Color
	BorderTopColor    Color
	BorderRightColor  Color
	BorderBottomColor Color
	BorderLeftColor   Color
	Color           Color
	// Text
	FontSize        Value
	FontFamily      FontFamily
	FontWeight      int
	FontStyle       string
	LineHeight      Value
	TextAlign       TextAlignType
	TextDecoration  string
	LetterSpacing   Value
	// Visual
	Opacity         float64
	OverflowX       OverflowType
	OverflowY       OverflowType
	BorderTopLeftRadius     Value
	BorderTopRightRadius    Value
	BorderBottomLeftRadius  Value
	BorderBottomRightRadius Value
	// Flex
	FlexDirection   string
	FlexWrap        string
	JustifyContent  string
	AlignItems      string
	// List
	ListStyleType   string
	ListStylePosition string
	// Background
	BackgroundImage string
	BackgroundSize  string
	BackgroundPosition string
	BackgroundRepeat string
	// Other
	WhiteSpace      string
	VerticalAlign   string
	Cursor          string
	Visibility      string
	// Content
	Content         string
}

// Value represents a CSS value that can be auto, a length, or a percentage
type Value struct {
	IsAuto      bool
	Pixels      float64
	Percentage  float64
	IsPercentage bool
}

// IsZero returns true if the value is zero
func (v Value) IsZero() bool {
	return !v.IsAuto && v.Pixels == 0 && (!v.IsPercentage || v.Percentage == 0)
}

// PixelsOr returns the pixel value or a default
func (v Value) PixelsOr(defaultVal float64) float64 {
	if v.IsAuto {
		return defaultVal
	}
	if v.IsPercentage {
		return 0 // Percentages need context
	}
	return v.Pixels
}

// StyleComputer computes styles for DOM elements
type StyleComputer struct {
	stylesheets []*css.Stylesheet
	inlineCache map[*dom.Element]map[string]string
}

// NewStyleComputer creates a new style computer
func NewStyleComputer() *StyleComputer {
	return &StyleComputer{
		stylesheets: make([]*css.Stylesheet, 0),
		inlineCache: make(map[*dom.Element]map[string]string),
	}
}

// Empty creates an empty style computer
func Empty() *StyleComputer {
	return NewStyleComputer()
}

// AddStylesheet adds a stylesheet to the style computer
func (sc *StyleComputer) AddStylesheet(sheet *css.Stylesheet) {
	sc.stylesheets = append(sc.stylesheets, sheet)
}

// ComputeStyle computes the style for an element
func (sc *StyleComputer) ComputeStyle(element *dom.Element, parent *ComputedStyle) ComputedStyle {
	style := DefaultStyle()

	if parent != nil {
		// Inherit certain properties from parent
		style.Color = parent.Color
		style.FontFamily = parent.FontFamily
		style.FontSize = parent.FontSize
		style.FontWeight = parent.FontWeight
		style.FontStyle = parent.FontStyle
		style.LineHeight = parent.LineHeight
		style.TextAlign = parent.TextAlign
		style.LetterSpacing = parent.LetterSpacing
		style.WhiteSpace = parent.WhiteSpace
		style.Visibility = parent.Visibility
	}

	// Apply matching CSS rules
	declarations := sc.getMatchingDeclarations(element)
	for _, decl := range declarations {
		sc.applyDeclaration(&style, decl.Name, decl.Value)
	}

	// Apply inline styles (highest priority)
	if element.Attributes.Style != "" {
		inlineDecls := css.ParseInline(element.Attributes.Style)
		for _, decl := range inlineDecls {
			sc.applyDeclaration(&style, decl.Name, decl.Value)
		}
	}

	return style
}

// getMatchingDeclarations gets all declarations matching an element, sorted by specificity
func (sc *StyleComputer) getMatchingDeclarations(element *dom.Element) []css.Declaration {
	type match struct {
		decl       css.Declaration
		specificity css.Specificity
		order      uint32
	}

	var matches []match

	for _, sheet := range sc.stylesheets {
		for _, rule := range sheet.Rules {
			for _, sel := range rule.Selectors {
				if selectorMatches(&sel, element) {
					spec := sel.Specificity()
					for _, decl := range rule.Declarations {
						matches = append(matches, match{
							decl:       decl,
							specificity: spec,
							order:      rule.Order,
						})
					}
				}
			}
		}
	}

	// Sort by specificity, then by order
	for i := 0; i < len(matches); i++ {
		for j := i + 1; j < len(matches); j++ {
			if matches[j].specificity.IDs > matches[i].specificity.IDs ||
				(matches[j].specificity.IDs == matches[i].specificity.IDs &&
					matches[j].specificity.Classes > matches[i].specificity.Classes) ||
				(matches[j].specificity.IDs == matches[i].specificity.IDs &&
					matches[j].specificity.Classes == matches[i].specificity.Classes &&
					matches[j].specificity.Tags > matches[i].specificity.Tags) ||
				(matches[j].specificity.IDs == matches[i].specificity.IDs &&
					matches[j].specificity.Classes == matches[i].specificity.Classes &&
					matches[j].specificity.Tags == matches[i].specificity.Tags &&
					matches[j].order > matches[i].order) {
				matches[i], matches[j] = matches[j], matches[i]
			}
		}
	}

	result := make([]css.Declaration, len(matches))
	for i, m := range matches {
		result[i] = m.decl
	}
	return result
}

// selectorMatches checks if a selector matches an element
func selectorMatches(sel *css.Selector, element *dom.Element) bool {
	if len(sel.Parts) == 0 {
		return false
	}

	// For now, only handle simple single-part selectors
	part := sel.Parts[0]

	if part.Tag != "" && part.Tag != element.Name {
		return false
	}

	if part.ID != "" && part.ID != element.Attributes.ID {
		return false
	}

	for _, class := range part.Classes {
		if !element.Attributes.HasClass(class) {
			return false
		}
	}

	return true
}

// applyDeclaration applies a CSS declaration to a style
func (sc *StyleComputer) applyDeclaration(style *ComputedStyle, name, value string) {
	name = strings.ToLower(name)
	value = strings.TrimSpace(value)

	switch name {
	case "display":
		style.Display = parseDisplay(value)
	case "position":
		style.Position = parsePosition(value)
	case "float":
		style.Float = parseFloat(value)
	case "z-index":
		if value == "auto" {
			style.IsZIndexAuto = true
		} else {
			style.ZIndex, _ = strconv.Atoi(value)
			style.IsZIndexAuto = false
		}
	case "width":
		style.Width = parseValue(value)
	case "height":
		style.Height = parseValue(value)
	case "min-width":
		style.MinWidth = parseValue(value)
	case "min-height":
		style.MinHeight = parseValue(value)
	case "max-width":
		style.MaxWidth = parseValue(value)
	case "max-height":
		style.MaxHeight = parseValue(value)
	case "margin", "margin-top":
		style.MarginTop = parseValue(value)
	case "margin-right":
		style.MarginRight = parseValue(value)
	case "margin-bottom":
		style.MarginBottom = parseValue(value)
	case "margin-left":
		style.MarginLeft = parseValue(value)
	case "padding", "padding-top":
		style.PaddingTop = parseValue(value)
	case "padding-right":
		style.PaddingRight = parseValue(value)
	case "padding-bottom":
		style.PaddingBottom = parseValue(value)
	case "padding-left":
		style.PaddingLeft = parseValue(value)
	case "border-width", "border-top-width":
		style.BorderTopWidth = parseValue(value)
	case "border-right-width":
		style.BorderRightWidth = parseValue(value)
	case "border-bottom-width":
		style.BorderBottomWidth = parseValue(value)
	case "border-left-width":
		style.BorderLeftWidth = parseValue(value)
	case "background-color":
		if r, g, b, a, ok := css.ParseColor(value); ok {
			style.BackgroundColor = Color{R: r, G: g, B: b, A: a}
		}
	case "border-color", "border-top-color":
		if r, g, b, a, ok := css.ParseColor(value); ok {
			style.BorderTopColor = Color{R: r, G: g, B: b, A: a}
		}
	case "border-right-color":
		if r, g, b, a, ok := css.ParseColor(value); ok {
			style.BorderRightColor = Color{R: r, G: g, B: b, A: a}
		}
	case "border-bottom-color":
		if r, g, b, a, ok := css.ParseColor(value); ok {
			style.BorderBottomColor = Color{R: r, G: g, B: b, A: a}
		}
	case "border-left-color":
		if r, g, b, a, ok := css.ParseColor(value); ok {
			style.BorderLeftColor = Color{R: r, G: g, B: b, A: a}
		}
	case "color":
		if r, g, b, a, ok := css.ParseColor(value); ok {
			style.Color = Color{R: r, G: g, B: b, A: a}
		}
	case "font-size":
		style.FontSize = parseValue(value)
	case "font-family":
		style.FontFamily = parseFontFamily(value)
	case "font-weight":
		if w, err := strconv.Atoi(value); err == nil {
			style.FontWeight = w
		} else if value == "bold" {
			style.FontWeight = 700
		} else if value == "normal" {
			style.FontWeight = 400
		}
	case "font-style":
		style.FontStyle = value
	case "line-height":
		style.LineHeight = parseValue(value)
	case "text-align":
		style.TextAlign = parseTextAlign(value)
	case "text-decoration":
		style.TextDecoration = value
	case "letter-spacing":
		style.LetterSpacing = parseValue(value)
	case "opacity":
		if o, err := strconv.ParseFloat(value, 64); err == nil {
			style.Opacity = o
		}
	case "overflow":
		style.OverflowX = parseOverflow(value)
		style.OverflowY = parseOverflow(value)
	case "overflow-x":
		style.OverflowX = parseOverflow(value)
	case "overflow-y":
		style.OverflowY = parseOverflow(value)
	case "border-radius", "border-top-left-radius":
		style.BorderTopLeftRadius = parseValue(value)
	case "border-top-right-radius":
		style.BorderTopRightRadius = parseValue(value)
	case "border-bottom-left-radius":
		style.BorderBottomLeftRadius = parseValue(value)
	case "border-bottom-right-radius":
		style.BorderBottomRightRadius = parseValue(value)
	case "flex-direction":
		style.FlexDirection = value
	case "flex-wrap":
		style.FlexWrap = value
	case "justify-content":
		style.JustifyContent = value
	case "align-items":
		style.AlignItems = value
	case "list-style-type":
		style.ListStyleType = value
	case "list-style-position":
		style.ListStylePosition = value
	case "background-image":
		style.BackgroundImage = value
	case "background-size":
		style.BackgroundSize = value
	case "background-position":
		style.BackgroundPosition = value
	case "background-repeat":
		style.BackgroundRepeat = value
	case "white-space":
		style.WhiteSpace = value
	case "vertical-align":
		style.VerticalAlign = value
	case "cursor":
		style.Cursor = value
	case "visibility":
		style.Visibility = value
	case "content":
		style.Content = value
	}
}

// DefaultStyle returns the default computed style
func DefaultStyle() ComputedStyle {
	return ComputedStyle{
		Display:       DisplayInline,
		Position:      PositionStatic,
		Float:         FloatNone,
		IsZIndexAuto:  true,
		Width:         Value{IsAuto: true},
		Height:        Value{IsAuto: true},
		MinWidth:      Value{IsAuto: true},
		MinHeight:     Value{IsAuto: true},
		MaxWidth:      Value{IsAuto: true},
		MaxHeight:     Value{IsAuto: true},
		MarginTop:     Value{Pixels: 0},
		MarginRight:   Value{Pixels: 0},
		MarginBottom:  Value{Pixels: 0},
		MarginLeft:    Value{Pixels: 0},
		PaddingTop:    Value{Pixels: 0},
		PaddingRight:  Value{Pixels: 0},
		PaddingBottom: Value{Pixels: 0},
		PaddingLeft:   Value{Pixels: 0},
		BorderTopWidth:    Value{Pixels: 0},
		BorderRightWidth:  Value{Pixels: 0},
		BorderBottomWidth: Value{Pixels: 0},
		BorderLeftWidth:   Value{Pixels: 0},
		BackgroundColor: ColorTransparent,
		BorderTopColor:    ColorBlack,
		BorderRightColor:  ColorBlack,
		BorderBottomColor: ColorBlack,
		BorderLeftColor:   ColorBlack,
		Color:           ColorBlack,
		FontSize:        Value{Pixels: 16},
		FontFamily:      FontSansSerif,
		FontWeight:      400,
		FontStyle:       "normal",
		LineHeight:      Value{Pixels: 20},
		TextAlign:       TextAlignLeft,
		LetterSpacing:   Value{Pixels: 0},
		Opacity:         1.0,
		OverflowX:       OverflowVisible,
		OverflowY:       OverflowVisible,
		WhiteSpace:      "normal",
		Visibility:      "visible",
	}
}

func parseDisplay(value string) DisplayType {
	switch value {
	case "block":
		return DisplayBlock
	case "inline":
		return DisplayInline
	case "inline-block":
		return DisplayInlineBlock
	case "none":
		return DisplayNone
	case "flex":
		return DisplayFlex
	case "table":
		return DisplayTable
	case "table-cell":
		return DisplayTableCell
	case "table-row":
		return DisplayTableRow
	case "list-item":
		return DisplayListItem
	default:
		return DisplayInline
	}
}

func parsePosition(value string) PositionType {
	switch value {
	case "static":
		return PositionStatic
	case "relative":
		return PositionRelative
	case "absolute":
		return PositionAbsolute
	case "fixed":
		return PositionFixed
	case "sticky":
		return PositionSticky
	default:
		return PositionStatic
	}
}

func parseFloat(value string) FloatType {
	switch value {
	case "left":
		return FloatLeft
	case "right":
		return FloatRight
	default:
		return FloatNone
	}
}

func parseTextAlign(value string) TextAlignType {
	switch value {
	case "left":
		return TextAlignLeft
	case "center":
		return TextAlignCenter
	case "right":
		return TextAlignRight
	case "justify":
		return TextAlignJustify
	default:
		return TextAlignLeft
	}
}

func parseOverflow(value string) OverflowType {
	switch value {
	case "hidden":
		return OverflowHidden
	case "scroll":
		return OverflowScroll
	case "auto":
		return OverflowAuto
	default:
		return OverflowVisible
	}
}

func parseFontFamily(value string) FontFamily {
	value = strings.ToLower(value)
	if strings.Contains(value, "monospace") || strings.Contains(value, "courier") {
		return FontMonospace
	}
	if strings.Contains(value, "serif") && !strings.Contains(value, "sans-serif") {
		return FontSerif
	}
	return FontSansSerif
}

func parseValue(value string) Value {
	value = strings.TrimSpace(value)
	value = strings.ToLower(value)

	if value == "auto" {
		return Value{IsAuto: true}
	}

	if strings.HasSuffix(value, "%") {
		pct, _ := strconv.ParseFloat(strings.TrimSuffix(value, "%"), 64)
		return Value{Percentage: pct, IsPercentage: true}
	}

	if strings.HasSuffix(value, "px") {
		px, _ := strconv.ParseFloat(strings.TrimSuffix(value, "px"), 64)
		return Value{Pixels: px}
	}

	if strings.HasSuffix(value, "em") {
		em, _ := strconv.ParseFloat(strings.TrimSuffix(value, "em"), 64)
		return Value{Pixels: em * 16} // Assume 1em = 16px
	}

	if strings.HasSuffix(value, "rem") {
		rem, _ := strconv.ParseFloat(strings.TrimSuffix(value, "rem"), 64)
		return Value{Pixels: rem * 16}
	}

	// Try parsing as a number
	if num, err := strconv.ParseFloat(value, 64); err == nil {
		return Value{Pixels: num}
	}

	return Value{IsAuto: true}
}
