// Package dom provides the Document Object Model structures
package dom

// NodeType represents the type of DOM node
type NodeType int

const (
	TextNode NodeType = iota
	ElementNode
)

// Node is a common interface for all DOM nodes
type Node interface {
	NodeType() NodeType
}

// Text represents a text node
type Text struct {
	Content string
}

// NodeType returns TextNode
func (t *Text) NodeType() NodeType { return TextNode }

// Attributes holds element attributes
type Attributes struct {
	ID       string
	Classes  []string
	Style    string
	Others   map[string]string
}

// NewAttributes creates a new Attributes struct
func NewAttributes() Attributes {
	return Attributes{
		Classes: make([]string, 0),
		Others:  make(map[string]string),
	}
}

// Get retrieves an attribute value
func (a *Attributes) Get(name string) string {
	switch name {
	case "id":
		return a.ID
	case "style":
		return a.Style
	case "class":
		return ""
	default:
		return a.Others[name]
	}
}

// HasClass checks if the element has a class
func (a *Attributes) HasClass(class string) bool {
	for _, c := range a.Classes {
		if c == class {
			return true
		}
	}
	return false
}

// Element represents an HTML element
type Element struct {
	Name       string
	Attributes Attributes
	Children   []Node
}

// NodeType returns ElementNode
func (e *Element) NodeType() NodeType { return ElementNode }

// FindFirstElementByName finds the first element with the given tag name
func (e *Element) FindFirstElementByName(name string) *Element {
	for _, child := range e.Children {
		if el, ok := child.(*Element); ok {
			if el.Name == name {
				return el
			}
			if found := el.FindFirstElementByName(name); found != nil {
				return found
			}
		}
	}
	return nil
}

// Document represents an HTML document
type Document struct {
	Root *Element
}

// RenderRoot returns the element to render (html, body, or root)
func (d *Document) RenderRoot() *Element {
	if html := d.Root.FindFirstElementByName("html"); html != nil {
		return html
	}
	if body := d.Root.FindFirstElementByName("body"); body != nil {
		return body
	}
	return d.Root
}

// FindFirstElementByName finds the first element with the given tag name
func (d *Document) FindFirstElementByName(name string) *Element {
	return d.Root.FindFirstElementByName(name)
}
