// Package gobrowser provides a simple browser implementation
package gobrowser

import (
	"fmt"
	"image"
	"os"

	"gobrowser/css"
	"gobrowser/dom"
	"gobrowser/html"
	"gobrowser/layout"
	"gobrowser/net"
	"gobrowser/pngutil"
	"gobrowser/render"
	"gobrowser/style"
)

// Browser represents a browser instance
type Browser struct {
	document      *dom.Document
	styleComputer *style.StyleComputer
	layoutEngine  *layout.LayoutEngine
	netClient     *net.Client
	viewport      layout.Viewport
	scrollY       float64
	title         string
	baseURL       string
}

// BrowserOptions contains options for creating a browser
type BrowserOptions struct {
	Width   int
	Height  int
	ScrollY float64
}

// DefaultOptions returns default browser options
func DefaultOptions() BrowserOptions {
	return BrowserOptions{
		Width:   1280,
		Height:  720,
		ScrollY: 0,
	}
}

// New creates a new browser instance
func New(options BrowserOptions) *Browser {
	viewport := layout.Viewport{
		Width:  float64(options.Width),
		Height: float64(options.Height),
	}

	return &Browser{
		styleComputer: style.NewStyleComputer(),
		netClient:     net.NewClient(),
		viewport:      viewport,
		scrollY:       options.ScrollY,
		title:         "Browser",
	}
}

// LoadHTML loads HTML content into the browser
func (b *Browser) LoadHTML(htmlSource string) error {
	b.document = html.ParseDocument(htmlSource)
	b.applyDefaultStyles()
	return nil
}

// LoadFile loads an HTML file into the browser
func (b *Browser) LoadFile(path string) error {
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	b.title = path
	return b.LoadHTML(string(content))
}

// LoadURL loads a URL into the browser
func (b *Browser) LoadURL(url string) error {
	b.baseURL = url
	b.title = url

	htmlSource, err := b.netClient.FetchHTML(url)
	if err != nil {
		return fmt.Errorf("failed to fetch URL: %w", err)
	}

	b.document = html.ParseDocument(htmlSource)

	// Extract and load stylesheets
	stylesheetURLs := net.ExtractStylesheetURLs(htmlSource)
	for _, cssURL := range stylesheetURLs {
		if err := b.loadStylesheet(cssURL); err != nil {
			// Log but continue
			fmt.Fprintf(os.Stderr, "Warning: failed to load stylesheet %s: %v\n", cssURL, err)
		}
	}

	b.applyDefaultStyles()
	return nil
}

func (b *Browser) loadStylesheet(url string) error {
	// Resolve relative URLs
	if !net.IsAbsoluteURL(url) && b.baseURL != "" {
		resolved, err := net.ResolveURL(b.baseURL, url)
		if err != nil {
			return err
		}
		url = resolved
	}

	cssSource, err := b.netClient.FetchHTML(url)
	if err != nil {
		return err
	}

	stylesheet := css.Parse(cssSource)
	b.styleComputer.AddStylesheet(stylesheet)
	return nil
}

func (b *Browser) applyDefaultStyles() {
	// Add default browser stylesheet
	defaultCSS := `
		html, body {
			display: block;
			margin: 0;
			padding: 0;
		}
		p, div, section, article, header, footer, nav, aside, main {
			display: block;
			margin: 0;
		}
		span, a, em, strong, b, i, code {
			display: inline;
		}
		h1, h2, h3, h4, h5, h6 {
			display: block;
			font-weight: bold;
			margin: 0.5em 0;
		}
		h1 { font-size: 2em; }
		h2 { font-size: 1.5em; }
		h3 { font-size: 1.17em; }
		h4 { font-size: 1em; }
		h5 { font-size: 0.83em; }
		h6 { font-size: 0.67em; }
		ul, ol {
			display: block;
			list-style-type: disc;
			padding-left: 40px;
			margin: 1em 0;
		}
		ol { list-style-type: decimal; }
		li {
			display: list-item;
		}
		table {
			display: table;
			border-spacing: 2px;
		}
		tr {
			display: table-row;
		}
		td, th {
			display: table-cell;
			padding: 1px;
		}
		th {
			font-weight: bold;
			text-align: center;
		}
		img {
			display: inline-block;
		}
		a {
			color: blue;
			text-decoration: underline;
		}
		pre, code {
			font-family: monospace;
		}
		pre {
			white-space: pre;
		}
		style, script {
			display: none;
		}
	`
	stylesheet := css.Parse(defaultCSS)
	b.styleComputer.AddStylesheet(stylesheet)
}

// SetViewport sets the viewport size
func (b *Browser) SetViewport(width, height int) {
	b.viewport.Width = float64(width)
	b.viewport.Height = float64(height)
}

// SetScrollY sets the vertical scroll position
func (b *Browser) SetScrollY(y float64) {
	b.scrollY = y
}

// GetTitle returns the page title
func (b *Browser) GetTitle() string {
	return b.title
}

// Render renders the page to an image
func (b *Browser) Render() (*image.RGBA, error) {
	return b.RenderToImage()
}

// Screenshot renders the page and saves it to a file
func (b *Browser) Screenshot(outputPath string) error {
	if b.document == nil {
		return fmt.Errorf("no document loaded")
	}

	// Create layout engine
	b.layoutEngine = layout.NewLayoutEngine(b.viewport, b.styleComputer)

	// Compute layout
	layoutTree := b.layoutEngine.Layout(b.document)
	layoutTree.ScrollY = b.scrollY

	// Render to image
	img := render.RenderToImage(layoutTree, int(b.viewport.Width), int(b.viewport.Height))

	// Save to file
	return pngutil.SaveImage(img, outputPath)
}

// RenderToImage renders the page and returns the image
func (b *Browser) RenderToImage() (*image.RGBA, error) {
	if b.document == nil {
		return nil, fmt.Errorf("no document loaded")
	}

	// Create layout engine
	b.layoutEngine = layout.NewLayoutEngine(b.viewport, b.styleComputer)

	// Compute layout
	layoutTree := b.layoutEngine.Layout(b.document)
	layoutTree.ScrollY = b.scrollY

	// Render to image
	return render.RenderToImage(layoutTree, int(b.viewport.Width), int(b.viewport.Height)), nil
}


