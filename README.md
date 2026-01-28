# GoBrowser - A Browser from Scratch in Go

A simple browser engine written from scratch in Go, inspired by the [one-agent-one-browser](https://github.com/embedding-shapes/one-agent-one-browser) Rust project. This browser can parse HTML and CSS, compute layouts, render pages, and capture screenshots.

## Features

- **HTML Parser**: Custom HTML5-compliant parser with support for:
  - Standard and void elements
  - Attributes (id, class, style, custom attributes)
  - Comments and DOCTYPE declarations
  - Raw text elements (script, style)

- **CSS Parser**: Full CSS parser with support for:
  - Selectors (tag, id, class, attribute, pseudo-class)
  - Specificity calculation
  - Media queries
  - All common CSS properties

- **Style Engine**: Cascading style computation with:
  - Inheritance
  - Specificity-based rule matching
  - Inline style support
  - Default browser styles

- **Layout Engine**: Box model implementation with:
  - Block and inline layout
  - Margin, padding, borders
  - Width/height calculations (auto, pixels, percentages)
  - Basic text wrapping

- **Renderer**: Software rendering with:
  - Rectangle fills with colors
  - Bitmap font text rendering
  - Border drawing
  - PNG output

- **Network Layer**: HTTP client for fetching:
  - HTML pages
  - External stylesheets
  - Images

## Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Browser                              │
├─────────────────────────────────────────────────────────────┤
│  HTML Parser → DOM → Style Computer → Layout → Renderer    │
├─────────────────────────────────────────────────────────────┤
│  Network Layer  │  CSS Parser  │  Image Loader             │
└─────────────────────────────────────────────────────────────┘
```

## Installation

```bash
go get github.com/yourusername/gobrowser
```

Or clone and build:

```bash
git clone https://github.com/yourusername/gobrowser
cd gobrowser/cmd/gobrowser
go build -o gobrowser .
```

## Usage

### Command Line

```bash
# Render a URL and save screenshot
gobrowser https://news.ycombinator.com

# Specify output file
gobrowser -output hn.png https://news.ycombinator.com

# Set viewport size
gobrowser -width 1920 -height 1080 https://example.com

# Render a local HTML file
gobrowser page.html

# Render inline HTML
gobrowser "<h1>Hello World</h1>"
```

### Options

- `-width`: Viewport width in pixels (default: 1280)
- `-height`: Viewport height in pixels (default: 720)
- `-output`: Output PNG file path (default: screenshot.png)
- `-scroll`: Vertical scroll position in pixels (default: 0)
- `-headless`: Run in headless mode (default: true)

### Library Usage

```go
package main

import (
    "gobrowser"
)

func main() {
    // Create browser with options
    options := gobrowser.BrowserOptions{
        Width:   1280,
        Height:  720,
        ScrollY: 0,
    }
    browser := gobrowser.New(options)

    // Load content
    browser.LoadURL("https://example.com")
    // or browser.LoadFile("page.html")
    // or browser.LoadHTML("<h1>Hello</h1>")

    // Take screenshot
    browser.Screenshot("output.png")
}
```

## Project Structure

```
gobrowser/
├── cmd/gobrowser/     # CLI application
│   └── main.go
├── html/              # HTML parser
│   └── html.go
├── css/               # CSS parser
│   └── css.go
├── dom/               # DOM structures
│   └── dom.go
├── style/             # Style computation
│   └── style.go
├── layout/            # Layout engine
│   └── layout.go
├── render/            # Rendering
│   ├── render.go
│   └── text.go
├── net/               # Network layer
│   └── net.go
├── image/             # Image handling
│   └── image.go
├── pngutil/           # PNG utilities
│   └── pngutil.go
├── browser.go         # Main browser API
└── go.mod
```

## Implementation Details

### HTML Parsing

The HTML parser uses a recursive descent approach with a tokenization phase:

1. Tokenize input into fragments (text, start tags, end tags, comments)
2. Build DOM tree using a stack-based approach
3. Handle auto-closing and foster parenting for malformed HTML

### CSS Parsing

The CSS parser follows the CSS specification:

1. Tokenize and parse selectors
2. Calculate specificity for each selector
3. Parse declarations into property-value pairs
4. Handle @media rules and other at-rules

### Layout Engine

The layout engine implements the CSS box model:

1. Compute styles for each element
2. Calculate box dimensions (content, padding, border, margin)
3. Position elements according to display type
4. Handle text layout and wrapping

### Rendering

The renderer uses software rasterization:

1. Create display command list from layout tree
2. Execute commands in order (backgrounds, borders, text)
3. Output to PNG file

## Limitations

This is a learning project and has several limitations:

- **No JavaScript**: JavaScript execution is not supported
- **Limited CSS**: Many advanced CSS features are not implemented (flexbox, grid, transforms, animations)
- **Simplified Text**: Text rendering uses a basic bitmap font
- **No Interactive Features**: Forms, buttons, and links are not interactive
- **Basic Image Support**: Limited image format support
- **No HTTPS Certificate Validation**: Network requests may fail with certificate errors

## Comparison with Reference Project

This Go implementation follows the architecture of the Rust [one-agent-one-browser](https://github.com/embedding-shapes/one-agent-one-browser) project:

| Component | Rust | Go |
|-----------|------|-----|
| HTML Parser | Custom | Custom |
| CSS Parser | Custom | Custom |
| Layout | Block/Inline | Block/Inline |
| Rendering | Skia/software | Software |
| Text | System fonts | Bitmap font |
| Network | reqwest | net/http |

## Future Improvements

- [ ] Add JavaScript support with a JS engine
- [ ] Implement more CSS features (flexbox, grid, transforms)
- [ ] Add proper font rendering with TrueType support
- [ ] Implement GPU acceleration
- [ ] Add interactive elements (forms, links)
- [ ] Improve image format support
- [ ] Add cookie and session management

## License

MIT License - See LICENSE file for details

## Acknowledgments

Inspired by [one-agent-one-browser](https://github.com/embedding-shapes/one-agent-one-browser) - A browser built from scratch in Rust.
