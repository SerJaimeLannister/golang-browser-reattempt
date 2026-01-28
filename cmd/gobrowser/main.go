// gobrowser - A simple browser in Go that can render HTML and capture screenshots
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"gobrowser"
)

func main() {
	var (
		width      = flag.Int("width", 1280, "Viewport width in pixels")
		height     = flag.Int("height", 720, "Viewport height in pixels")
		output     = flag.String("output", "screenshot.png", "Output PNG file path")
		scrollY    = flag.Float64("scroll", 0, "Vertical scroll position in pixels")
		headless   = flag.Bool("headless", true, "Run in headless mode (default: true)")
	)

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [options] <url|file|html>\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "A simple browser that can render HTML and capture screenshots.\n\n")
		fmt.Fprintf(os.Stderr, "Examples:\n")
		fmt.Fprintf(os.Stderr, "  %s https://news.ycombinator.com\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -output hn.png https://news.ycombinator.com\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s -width 1920 -height 1080 page.html\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "  %s '<h1>Hello World</h1>'\n\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}

	flag.Parse()

	if *headless {
		// Headless mode - just capture screenshot
		runHeadless(*width, *height, *output, *scrollY, flag.Args())
	} else {
		// Interactive mode would require a GUI library
		fmt.Fprintf(os.Stderr, "Interactive mode not implemented. Use -headless=true (default)\n")
		os.Exit(1)
	}
}

func runHeadless(width, height int, output string, scrollY float64, args []string) {
	if len(args) == 0 {
		fmt.Fprintf(os.Stderr, "Error: No URL, file, or HTML provided\n\n")
		flag.Usage()
		os.Exit(1)
	}

	input := strings.Join(args, " ")

	// Create browser
	options := gobrowser.BrowserOptions{
		Width:   width,
		Height:  height,
		ScrollY: scrollY,
	}
	browser := gobrowser.New(options)

	// Determine input type and load
	var err error
	if strings.HasPrefix(input, "http://") || strings.HasPrefix(input, "https://") {
		fmt.Printf("Loading URL: %s\n", input)
		err = browser.LoadURL(input)
	} else if strings.HasPrefix(input, "<") || strings.Contains(input, "<") {
		// Assume it's HTML
		fmt.Println("Loading HTML content...")
		err = browser.LoadHTML(input)
	} else if fileExists(input) {
		fmt.Printf("Loading file: %s\n", input)
		err = browser.LoadFile(input)
	} else {
		// Try as URL anyway
		fmt.Printf("Loading URL: %s\n", input)
		err = browser.LoadURL("https://" + input)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading content: %v\n", err)
		os.Exit(1)
	}

	// Take screenshot
	fmt.Printf("Rendering to: %s\n", output)
	if err := browser.Screenshot(output); err != nil {
		fmt.Fprintf(os.Stderr, "Error saving screenshot: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("Screenshot saved to %s\n", output)
}

func fileExists(path string) bool {
	_, err := os.Stat(path)
	return !os.IsNotExist(err)
}
