// Package render provides rendering functionality
package render

import (
	"image"
	"image/color"
	"image/draw"

	"gobrowser/layout"
	"gobrowser/style"
)

// DisplayCommand represents a drawing command
type DisplayCommand interface {
	Execute(painter Painter)
}

// RectCommand draws a rectangle
type RectCommand struct {
	X, Y, Width, Height float64
	Color               style.Color
}

// Execute draws the rectangle
func (c *RectCommand) Execute(p Painter) {
	p.FillRect(int(c.X), int(c.Y), int(c.Width), int(c.Height), c.Color)
}

// TextCommand draws text
type TextCommand struct {
	X, Y    float64
	Text    string
	Color   style.Color
	FontSize float64
	Bold    bool
}

// Execute draws the text
func (c *TextCommand) Execute(p Painter) {
	p.DrawText(int(c.X), int(c.Y), c.Text, c.Color, int(c.FontSize), c.Bold)
}

// ImageCommand draws an image
type ImageCommand struct {
	X, Y, Width, Height float64
	Image               image.Image
}

// Execute draws the image
func (c *ImageCommand) Execute(p Painter) {
	p.DrawImage(int(c.X), int(c.Y), int(c.Width), int(c.Height), c.Image)
}

// BorderCommand draws a border
type BorderCommand struct {
	X, Y, Width, Height float64
	BorderWidth         float64
	Color               style.Color
}

// Execute draws the border
func (c *BorderCommand) Execute(p Painter) {
	if c.BorderWidth <= 0 {
		return
	}
	bw := int(c.BorderWidth)
	// Top
	p.FillRect(int(c.X), int(c.Y), int(c.Width), bw, c.Color)
	// Bottom
	p.FillRect(int(c.X), int(c.Y)+int(c.Height)-bw, int(c.Width), bw, c.Color)
	// Left
	p.FillRect(int(c.X), int(c.Y), bw, int(c.Height), c.Color)
	// Right
	p.FillRect(int(c.X)+int(c.Width)-bw, int(c.Y), bw, int(c.Height), c.Color)
}

// Painter interface for rendering
type Painter interface {
	FillRect(x, y, width, height int, c style.Color)
	DrawText(x, y int, text string, c style.Color, fontSize int, bold bool)
	DrawImage(x, y, width, height int, img image.Image)
	Clear(c style.Color)
	GetWidth() int
	GetHeight() int
}

// ImagePainter implements Painter using an image.RGBA
type ImagePainter struct {
	img *image.RGBA
}

// NewImagePainter creates a new image painter
func NewImagePainter(width, height int) *ImagePainter {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	return &ImagePainter{img: img}
}

// FillRect draws a filled rectangle
func (p *ImagePainter) FillRect(x, y, width, height int, c style.Color) {
	if width <= 0 || height <= 0 {
		return
	}

	// Clip to image bounds
	bounds := p.img.Bounds()
	if x < bounds.Min.X {
		width += x - bounds.Min.X
		x = bounds.Min.X
	}
	if y < bounds.Min.Y {
		height += y - bounds.Min.Y
		y = bounds.Min.Y
	}
	if x+width > bounds.Max.X {
		width = bounds.Max.X - x
	}
	if y+height > bounds.Max.Y {
		height = bounds.Max.Y - y
	}
	if width <= 0 || height <= 0 {
		return
	}

	col := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
	draw.Draw(p.img, image.Rect(x, y, x+width, y+height), &image.Uniform{col}, image.Point{}, draw.Src)
}

// DrawText draws text using the bitmap font
func (p *ImagePainter) DrawText(x, y int, text string, c style.Color, fontSize int, bold bool) {
	if text == "" {
		return
	}
	DrawTextOnImage(p.img, x, y, text, c, fontSize)
}

// DrawImage draws an image
func (p *ImagePainter) DrawImage(x, y, width, height int, img image.Image) {
	if img == nil || width <= 0 || height <= 0 {
		return
	}

	bounds := p.img.Bounds()
	if x < bounds.Min.X || y < bounds.Min.Y || x >= bounds.Max.X || y >= bounds.Max.Y {
		return
	}

	// Scale and draw the image
	srcBounds := img.Bounds()

	// Simple nearest-neighbor scaling
	for dy := 0; dy < height; dy++ {
		for dx := 0; dx < width; dx++ {
			sx := dx * srcBounds.Dx() / width
			sy := dy * srcBounds.Dy() / height
			if sx < srcBounds.Dx() && sy < srcBounds.Dy() {
				c := img.At(srcBounds.Min.X+sx, srcBounds.Min.Y+sy)
				px := x + dx
				py := y + dy
				if px >= bounds.Min.X && px < bounds.Max.X && py >= bounds.Min.Y && py < bounds.Max.Y {
					p.img.Set(px, py, c)
				}
			}
		}
	}
}

// Clear fills the entire image with a color
func (p *ImagePainter) Clear(c style.Color) {
	col := color.RGBA{R: c.R, G: c.G, B: c.B, A: c.A}
	draw.Draw(p.img, p.img.Bounds(), &image.Uniform{col}, image.Point{}, draw.Src)
}

// GetWidth returns the image width
func (p *ImagePainter) GetWidth() int {
	return p.img.Bounds().Dx()
}

// GetHeight returns the image height
func (p *ImagePainter) GetHeight() int {
	return p.img.Bounds().Dy()
}

// GetImage returns the underlying image
func (p *ImagePainter) GetImage() *image.RGBA {
	return p.img
}

// Renderer renders a layout tree to display commands
type Renderer struct {
	commands []DisplayCommand
	scrollY  float64
}

// NewRenderer creates a new renderer
func NewRenderer() *Renderer {
	return &Renderer{
		commands: make([]DisplayCommand, 0),
	}
}

// Render renders a layout tree
func (r *Renderer) Render(tree *layout.LayoutTree) []DisplayCommand {
	r.commands = make([]DisplayCommand, 0)
	r.scrollY = tree.ScrollY

	if tree.Root != nil {
		r.renderBox(tree.Root, 0, 0)
	}

	return r.commands
}

func (r *Renderer) renderBox(box *layout.LayoutBox, offsetX, offsetY float64) {
	if box == nil {
		return
	}

	// Apply scroll offset
	viewportY := offsetY - r.scrollY

	// Skip if completely off-screen (simple culling)
	if viewportY+box.MarginRect.Height < 0 || viewportY > 10000 {
		return
	}

	// Draw background
	if !box.Style.BackgroundColor.IsZero() && box.Style.BackgroundColor.A > 0 {
		r.commands = append(r.commands, &RectCommand{
			X:      offsetX + box.MarginRect.X + box.BorderRect.X,
			Y:      viewportY + box.MarginRect.Y + box.BorderRect.Y,
			Width:  box.BorderRect.Width,
			Height: box.BorderRect.Height,
			Color:  box.Style.BackgroundColor,
		})
	}

	// Draw borders
	if box.Style.BorderTopWidth.Pixels > 0 {
		r.commands = append(r.commands, &BorderCommand{
			X:           offsetX + box.MarginRect.X + box.BorderRect.X,
			Y:           viewportY + box.MarginRect.Y + box.BorderRect.Y,
			Width:       box.BorderRect.Width,
			Height:      box.BorderRect.Height,
			BorderWidth: box.Style.BorderTopWidth.Pixels,
			Color:       box.Style.BorderTopColor,
		})
	}

	// Draw text
	if box.IsText && box.TextContent != "" {
		r.commands = append(r.commands, &TextCommand{
			X:        offsetX + box.MarginRect.X + box.ContentRect.X,
			Y:        viewportY + box.MarginRect.Y + box.ContentRect.Y + box.Baseline,
			Text:     box.TextContent,
			Color:    box.Style.Color,
			FontSize: box.Style.FontSize.PixelsOr(16),
			Bold:     box.Style.FontWeight >= 700,
		})
	}

	// Render children
	childOffsetX := offsetX + box.MarginRect.X + box.PaddingRect.X
	childOffsetY := offsetY + box.MarginRect.Y + box.PaddingRect.Y
	for _, child := range box.Children {
		r.renderBox(child, childOffsetX, childOffsetY)
	}
}

// RenderToImage renders a layout tree directly to an image
func RenderToImage(tree *layout.LayoutTree, width, height int) *image.RGBA {
	painter := NewImagePainter(width, height)

	// Clear with white background
	painter.Clear(style.Color{R: 255, G: 255, B: 255, A: 255})

	renderer := NewRenderer()
	commands := renderer.Render(tree)

	for _, cmd := range commands {
		cmd.Execute(painter)
	}

	return painter.GetImage()
}
