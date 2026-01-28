// Package layout provides the layout engine for computing element positions
package layout

import (
	"gobrowser/dom"
	"gobrowser/style"
)

// Rect represents a rectangle with position and size
type Rect struct {
	X, Y, Width, Height float64
}

// Contains checks if a point is inside the rectangle
func (r *Rect) Contains(x, y float64) bool {
	return x >= r.X && x < r.X+r.Width && y >= r.Y && y < r.Y+r.Height
}

// LayoutBox represents a box in the layout tree
type LayoutBox struct {
	Element      *dom.Element
	Style        style.ComputedStyle
	ContentRect  Rect
	PaddingRect  Rect
	BorderRect   Rect
	MarginRect   Rect
	Children     []*LayoutBox
	TextContent  string
	IsText       bool
	LineHeight   float64
	Baseline     float64
}

// LayoutTree represents the complete layout tree for a document
type LayoutTree struct {
	Root       *LayoutBox
	Viewport   Viewport
	ScrollY    float64
	ContentHeight float64
}

// Viewport represents the visible area
type Viewport struct {
	Width  float64
	Height float64
}

// LayoutEngine computes layouts for DOM elements
type LayoutEngine struct {
	viewport  Viewport
	styleComp *style.StyleComputer
}

// NewLayoutEngine creates a new layout engine
func NewLayoutEngine(viewport Viewport, styleComp *style.StyleComputer) *LayoutEngine {
	return &LayoutEngine{
		viewport:  viewport,
		styleComp: styleComp,
	}
}

// Layout computes the layout for a document
func (le *LayoutEngine) Layout(document *dom.Document) *LayoutTree {
	rootElement := document.RenderRoot()
	if rootElement == nil {
		return &LayoutTree{
			Root:     nil,
			Viewport: le.viewport,
		}
	}

	rootStyle := le.styleComp.ComputeStyle(rootElement, nil)
	rootBox := le.layoutElement(rootElement, rootStyle, 0, 0, le.viewport.Width, nil)

	// Calculate content height
	contentHeight := rootBox.MarginRect.Y + rootBox.MarginRect.Height

	return &LayoutTree{
		Root:          rootBox,
		Viewport:      le.viewport,
		ContentHeight: contentHeight,
	}
}

func (le *LayoutEngine) layoutElement(element *dom.Element, elemStyle style.ComputedStyle, x, y, availableWidth float64, parent *style.ComputedStyle) *LayoutBox {
	box := &LayoutBox{
		Element: element,
		Style:   elemStyle,
		Children: make([]*LayoutBox, 0),
	}

	// Handle display: none
	if elemStyle.Display == style.DisplayNone {
		return box
	}

	// Calculate widths
	marginLeft := elemStyle.MarginLeft.PixelsOr(0)
	marginRight := elemStyle.MarginRight.PixelsOr(0)
	borderLeft := elemStyle.BorderLeftWidth.PixelsOr(0)
	borderRight := elemStyle.BorderRightWidth.PixelsOr(0)
	paddingLeft := elemStyle.PaddingLeft.PixelsOr(0)
	paddingRight := elemStyle.PaddingRight.PixelsOr(0)

	var width float64
	if elemStyle.Width.IsAuto {
		// Auto width fills available space for block elements
		if elemStyle.Display == style.DisplayBlock ||
			elemStyle.Display == style.DisplayFlex ||
			elemStyle.Display == style.DisplayTable {
			width = availableWidth - marginLeft - marginRight - borderLeft - borderRight - paddingLeft - paddingRight
			if width < 0 {
				width = 0
			}
		} else {
			width = 0 // Will be determined by content
		}
	} else if elemStyle.Width.IsPercentage {
		width = (elemStyle.Width.Percentage / 100.0) * availableWidth
	} else {
		width = elemStyle.Width.Pixels
	}

	// Calculate heights
	marginTop := elemStyle.MarginTop.PixelsOr(0)
	marginBottom := elemStyle.MarginBottom.PixelsOr(0)
	borderTop := elemStyle.BorderTopWidth.PixelsOr(0)
	borderBottom := elemStyle.BorderBottomWidth.PixelsOr(0)
	paddingTop := elemStyle.PaddingTop.PixelsOr(0)
	paddingBottom := elemStyle.PaddingBottom.PixelsOr(0)

	var height float64
	if elemStyle.Height.IsAuto {
		height = 0 // Will be determined by content
	} else if elemStyle.Height.IsPercentage {
		height = (elemStyle.Height.Percentage / 100.0) * le.viewport.Height
	} else {
		height = elemStyle.Height.Pixels
	}

	// Calculate content width
	contentWidth := width

	// Layout children
	childY := paddingTop
	var maxChildWidth float64

	for _, child := range element.Children {
		if textNode, ok := child.(*dom.Text); ok {
			// Text node
			textBox := le.layoutText(textNode, elemStyle, paddingLeft, childY, contentWidth)
			if textBox != nil {
				box.Children = append(box.Children, textBox)
				childY = textBox.MarginRect.Y + textBox.MarginRect.Height
				if textBox.MarginRect.Width > maxChildWidth {
					maxChildWidth = textBox.MarginRect.Width
				}
			}
		} else if childElem, ok := child.(*dom.Element); ok {
			// Element node
			childStyle := le.styleComp.ComputeStyle(childElem, &elemStyle)
			childBox := le.layoutElement(childElem, childStyle, paddingLeft, childY, contentWidth, &elemStyle)
			box.Children = append(box.Children, childBox)
			childY = childBox.MarginRect.Y + childBox.MarginRect.Height
			if childBox.MarginRect.Width > maxChildWidth {
				maxChildWidth = childBox.MarginRect.Width
			}
		}
	}

	// Auto width for inline elements uses content width
	if elemStyle.Width.IsAuto &&
		elemStyle.Display != style.DisplayBlock &&
		elemStyle.Display != style.DisplayFlex &&
		elemStyle.Display != style.DisplayTable {
		width = maxChildWidth + paddingLeft + paddingRight + borderLeft + borderRight
		contentWidth = maxChildWidth
	}

	// Auto height uses content height
	if elemStyle.Height.IsAuto {
		height = childY - paddingTop
		if height < 0 {
			height = 0
		}
	}

	// Set up rectangles
	box.ContentRect = Rect{
		X:      paddingLeft,
		Y:      paddingTop,
		Width:  contentWidth,
		Height: height,
	}

	box.PaddingRect = Rect{
		X:      0,
		Y:      0,
		Width:  contentWidth + paddingLeft + paddingRight,
		Height: height + paddingTop + paddingBottom,
	}

	box.BorderRect = Rect{
		X:      -borderLeft,
		Y:      -borderTop,
		Width:  contentWidth + paddingLeft + paddingRight + borderLeft + borderRight,
		Height: height + paddingTop + paddingBottom + borderTop + borderBottom,
	}

	box.MarginRect = Rect{
		X:      x,
		Y:      y,
		Width:  contentWidth + paddingLeft + paddingRight + borderLeft + borderRight + marginLeft + marginRight,
		Height: height + paddingTop + paddingBottom + borderTop + borderBottom + marginTop + marginBottom,
	}

	return box
}

func (le *LayoutEngine) layoutText(text *dom.Text, parentStyle style.ComputedStyle, x, y, availableWidth float64) *LayoutBox {
	content := text.Content
	if content == "" {
		return nil
	}

	// Calculate text dimensions
	fontSize := parentStyle.FontSize.PixelsOr(16)
	lineHeight := parentStyle.LineHeight.PixelsOr(fontSize * 1.2)

	// Simple text width estimation (approximate)
	charWidth := fontSize * 0.6
	textWidth := float64(len(content)) * charWidth

	// Wrap text if needed
	if textWidth > availableWidth && availableWidth > 0 {
		textWidth = availableWidth
	}

	box := &LayoutBox{
		IsText:      true,
		TextContent: content,
		Style:       parentStyle,
		LineHeight:  lineHeight,
		Baseline:    lineHeight * 0.8,
	}

	box.ContentRect = Rect{
		X:      x,
		Y:      y,
		Width:  textWidth,
		Height: lineHeight,
	}

	box.MarginRect = Rect{
		X:      x,
		Y:      y,
		Width:  textWidth,
		Height: lineHeight,
	}

	return box
}

// FindBoxAt finds the layout box at a given position
func FindBoxAt(root *LayoutBox, x, y float64) *LayoutBox {
	if root == nil {
		return nil
	}

	// Check children first (top to bottom)
	for i := len(root.Children) - 1; i >= 0; i-- {
		if box := FindBoxAt(root.Children[i], x, y); box != nil {
			return box
		}
	}

	// Check self
	if root.MarginRect.Contains(x, y) {
		return root
	}

	return nil
}

// GetTextWidth estimates the width of text in pixels
func GetTextWidth(text string, fontSize float64) float64 {
	// Rough approximation: average char width is ~0.6 * font size
	return float64(len(text)) * fontSize * 0.6
}
