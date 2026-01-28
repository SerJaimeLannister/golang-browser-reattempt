// Package image provides image loading and processing
package image

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/gif"
	"image/jpeg"
	"image/png"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// Cache represents an image cache
type Cache struct {
	images map[string]image.Image
}

// NewCache creates a new image cache
func NewCache() *Cache {
	return &Cache{
		images: make(map[string]image.Image),
	}
}

// Get retrieves an image from the cache
func (c *Cache) Get(url string) (image.Image, bool) {
	img, ok := c.images[url]
	return img, ok
}

// Set stores an image in the cache
func (c *Cache) Set(url string, img image.Image) {
	c.images[url] = img
}

// Loader handles image loading
type Loader struct {
	cache      *Cache
	httpClient *http.Client
}

// NewLoader creates a new image loader
func NewLoader() *Loader {
	return &Loader{
		cache:      NewCache(),
		httpClient: &http.Client{},
	}
}

// LoadFromFile loads an image from a file
func (l *Loader) LoadFromFile(path string) (image.Image, error) {
	// Check cache first
	if img, ok := l.cache.Get(path); ok {
		return img, nil
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("failed to open image file: %w", err)
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	l.cache.Set(path, img)
	return img, nil
}

// LoadFromURL loads an image from a URL
func (l *Loader) LoadFromURL(url string) (image.Image, error) {
	// Check cache first
	if img, ok := l.cache.Get(url); ok {
		return img, nil
	}

	resp, err := l.httpClient.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch image: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	img, _, err := image.Decode(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to decode image: %w", err)
	}

	l.cache.Set(url, img)
	return img, nil
}

// Load attempts to load an image from a path or URL
func (l *Loader) Load(source string) (image.Image, error) {
	if strings.HasPrefix(source, "http://") || strings.HasPrefix(source, "https://") {
		return l.LoadFromURL(source)
	}
	return l.LoadFromFile(source)
}

// DecodeImage decodes image data
func DecodeImage(data []byte) (image.Image, string, error) {
	return image.Decode(bytes.NewReader(data))
}

// EncodePNG encodes an image to PNG format
func EncodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// EncodeJPEG encodes an image to JPEG format
func EncodeJPEG(img image.Image, quality int) ([]byte, error) {
	var buf bytes.Buffer
	options := &jpeg.Options{Quality: quality}
	if err := jpeg.Encode(&buf, img, options); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GetImageFormat returns the format of image data
func GetImageFormat(data []byte) string {
	if len(data) < 4 {
		return ""
	}

	// Check magic bytes
	if bytes.HasPrefix(data, []byte{0x89, 0x50, 0x4E, 0x47}) {
		return "png"
	}
	if bytes.HasPrefix(data, []byte{0xFF, 0xD8, 0xFF}) {
		return "jpeg"
	}
	if bytes.HasPrefix(data, []byte("GIF87a")) || bytes.HasPrefix(data, []byte("GIF89a")) {
		return "gif"
	}
	if bytes.HasPrefix(data, []byte{0x52, 0x49, 0x46, 0x46}) {
		return "webp"
	}

	return ""
}

// GetContentType returns the content type for an image format
func GetContentType(format string) string {
	switch strings.ToLower(format) {
	case "png":
		return "image/png"
	case "jpeg", "jpg":
		return "image/jpeg"
	case "gif":
		return "image/gif"
	case "webp":
		return "image/webp"
	default:
		return "application/octet-stream"
	}
}

// GuessFormatFromPath guesses image format from file path
func GuessFormatFromPath(path string) string {
	ext := strings.ToLower(filepath.Ext(path))
	switch ext {
	case ".png":
		return "png"
	case ".jpg", ".jpeg":
		return "jpeg"
	case ".gif":
		return "gif"
	case ".webp":
		return "webp"
	default:
		return ""
	}
}

// Argb32Image represents an image in ARGB32 format
type Argb32Image struct {
	Width  int
	Height int
	Pixels []uint32 // ARGB format
}

// NewArgb32Image creates a new ARGB32 image
func NewArgb32Image(width, height int) *Argb32Image {
	return &Argb32Image{
		Width:  width,
		Height: height,
		Pixels: make([]uint32, width*height),
	}
}

// FromImage converts a standard image to ARGB32
func FromImage(img image.Image) *Argb32Image {
	bounds := img.Bounds()
	width := bounds.Dx()
	height := bounds.Dy()

	argb := NewArgb32Image(width, height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			r, g, b, a := img.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			// Convert from 16-bit to 8-bit
			argb.Pixels[y*width+x] = uint32((a>>8)<<24 | (r>>8)<<16 | (g>>8)<<8 | (b >> 8))
		}
	}

	return argb
}

// ToImage converts ARGB32 to an image.RGBA
func (a *Argb32Image) ToImage() *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, a.Width, a.Height))

	for y := 0; y < a.Height; y++ {
		for x := 0; x < a.Width; x++ {
			pixel := a.Pixels[y*a.Width+x]
			r := uint8((pixel >> 16) & 0xFF)
			g := uint8((pixel >> 8) & 0xFF)
			b := uint8(pixel & 0xFF)
			alpha := uint8((pixel >> 24) & 0xFF)
			img.SetRGBA(x, y, color.RGBA{R: r, G: g, B: b, A: alpha})
		}
	}

	return img
}


