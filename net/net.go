// Package net provides HTTP networking functionality
package net

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"strings"
	"time"
)

// Client represents an HTTP client
type Client struct {
	httpClient *http.Client
}

// NewClient creates a new HTTP client
func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// Fetch retrieves content from a URL
func (c *Client) Fetch(urlStr string) ([]byte, error) {
	resp, err := c.httpClient.Get(urlStr)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch %s: %w", urlStr, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d: %s", resp.StatusCode, resp.Status)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read body: %w", err)
	}

	return body, nil
}

// FetchHTML retrieves HTML content from a URL
func (c *Client) FetchHTML(urlStr string) (string, error) {
	body, err := c.Fetch(urlStr)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// ResolveURL resolves a relative URL against a base URL
func ResolveURL(base, ref string) (string, error) {
	baseURL, err := url.Parse(base)
	if err != nil {
		return "", fmt.Errorf("invalid base URL: %w", err)
	}

	refURL, err := url.Parse(ref)
	if err != nil {
		return "", fmt.Errorf("invalid ref URL: %w", err)
	}

	resolved := baseURL.ResolveReference(refURL)
	return resolved.String(), nil
}

// GetBaseURL returns the base URL (scheme + host + path dir)
func GetBaseURL(urlStr string) (string, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return "", err
	}
	u.Path = path.Dir(u.Path)
	u.RawQuery = ""
	u.Fragment = ""
	return u.String(), nil
}

// IsAbsoluteURL checks if a URL is absolute
func IsAbsoluteURL(urlStr string) bool {
	u, err := url.Parse(urlStr)
	if err != nil {
		return false
	}
	return u.IsAbs()
}

// URL represents a parsed URL
type URL struct {
	Scheme   string
	Host     string
	Path     string
	RawQuery string
}

// ParseURL parses a URL string
func ParseURL(urlStr string) (*URL, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return nil, err
	}
	return &URL{
		Scheme:   u.Scheme,
		Host:     u.Host,
		Path:     u.Path,
		RawQuery: u.RawQuery,
	}, nil
}

// String returns the URL as a string
func (u *URL) String() string {
	result := u.Scheme + "://" + u.Host + u.Path
	if u.RawQuery != "" {
		result += "?" + u.RawQuery
	}
	return result
}

// JoinPath joins a path to the URL
func (u *URL) JoinPath(p string) string {
	base := u.Scheme + "://" + u.Host + path.Dir(u.Path)
	if !strings.HasSuffix(base, "/") {
		base += "/"
	}
	return base + p
}

// ExtractStylesheetURLs extracts stylesheet URLs from HTML
func ExtractStylesheetURLs(html string) []string {
	var urls []string

	// Simple regex-like extraction for link tags
	for {
		idx := strings.Index(html, "<link")
		if idx == -1 {
			break
		}
		endIdx := strings.Index(html[idx:], ">")
		if endIdx == -1 {
			break
		}
		tag := html[idx : idx+endIdx+1]
		html = html[idx+endIdx+1:]

		// Check if it's a stylesheet
		if strings.Contains(tag, "stylesheet") || strings.Contains(tag, `rel="style"`) {
			// Extract href
			hrefStart := strings.Index(tag, `href=`)
			if hrefStart != -1 {
				hrefVal := tag[hrefStart+5:]
				hrefVal = strings.TrimLeft(hrefVal, ` "'`)
				hrefEnd := strings.IndexAny(hrefVal, ` "'>`)
				if hrefEnd != -1 {
					urls = append(urls, hrefVal[:hrefEnd])
				}
			}
		}
	}

	return urls
}

// ExtractImageURLs extracts image URLs from HTML
func ExtractImageURLs(html string) []string {
	var urls []string

	for {
		idx := strings.Index(html, "<img")
		if idx == -1 {
			break
		}
		endIdx := strings.Index(html[idx:], ">")
		if endIdx == -1 {
			break
		}
		tag := html[idx : idx+endIdx+1]
		html = html[idx+endIdx+1:]

		// Extract src
		srcStart := strings.Index(tag, `src=`)
		if srcStart != -1 {
			srcVal := tag[srcStart+4:]
			srcVal = strings.TrimLeft(srcVal, ` "'`)
			srcEnd := strings.IndexAny(srcVal, ` "'>`)
			if srcEnd != -1 {
				urls = append(urls, srcVal[:srcEnd])
			}
		}
	}

	return urls
}
