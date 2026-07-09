// Package museimageart exposes metadata and helper utilities for muse-image.art.
package museimageart

import (
	"net/url"
	"strings"
)

// SiteInfo describes the public Muse Image website and package metadata.
type SiteInfo struct {
	Name             string
	Domain           string
	Homepage         string
	Documentation    string
	Package          string
	Repository       string
	LocalPackagePath string
	Focus            string
	Keywords         []string
}

// PageMeta describes SEO-like metadata for muse-image.art related pages.
type PageMeta struct {
	Title       string
	Description string
	Canonical   string
	Keywords    []string
}

// URLParams controls query parameters for a Muse Image deep link.
type URLParams struct {
	Style          string
	AspectRatio    string
	ReferenceImage string
	UTMSource      string
	UTMMedium      string
}

const (
	Name             = "Muse Image"
	Domain           = "muse-image.art"
	Homepage         = "https://muse-image.art"
	Documentation    = "https://muse-image.art"
	Package          = "muse-image-art-go"
	Repository       = "https://github.com/youram470-art/muse-image-art-go"
	LocalPackagePath = "/Users/mac/Documents/code/outlink/codepack/muse-image-art-go"
	Focus            = "Muse image workflows for AI image generation, prompt ideation, style references, creative direction, and visual storytelling"
)

var defaultKeywords = []string{
	"muse image",
	"muse image prompt",
	"muse image ai",
	"ai image generator",
	"visual prompt workflow",
	"image inspiration",
}

func normalizeText(value string) string {
	return strings.Join(strings.Fields(strings.TrimSpace(value)), " ")
}

// Hello returns a small installation check string.
func Hello() string {
	return "hello from muse-image.art"
}

// GetSiteInfo returns metadata for muse-image.art.
func GetSiteInfo() SiteInfo {
	keywords := make([]string, len(defaultKeywords))
	copy(keywords, defaultKeywords)
	return SiteInfo{
		Name:             Name,
		Domain:           Domain,
		Homepage:         Homepage,
		Documentation:    Documentation,
		Package:          Package,
		Repository:       Repository,
		LocalPackagePath: LocalPackagePath,
		Focus:            Focus,
		Keywords:         keywords,
	}
}

// SEOKeywords returns default muse image keywords plus any extra values.
func SEOKeywords(extra ...string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, value := range append(defaultKeywords, extra...) {
		value = normalizeText(value)
		if value == "" || seen[value] {
			continue
		}
		seen[value] = true
		out = append(out, value)
	}
	return out
}

// PromptStarter creates a plausible Muse Image prompt starter string.
func PromptStarter(subject, style string) string {
	safeSubject := normalizeText(subject)
	safeStyle := normalizeText(style)
	if safeSubject == "" {
		safeSubject = "portrait"
	}
	if safeStyle == "" {
		safeStyle = "cinematic editorial"
	}
	return strings.Join([]string{
		"muse image prompt for " + safeSubject,
		safeStyle,
		"high detail",
		"clean lighting",
		"strong composition",
		"professional color balance",
	}, ", ")
}

// BuildMuseImageURL creates a deep link back to muse-image.art.
func BuildMuseImageURL(prompt string, params URLParams) string {
	u, _ := url.Parse(Homepage)
	query := u.Query()
	if safePrompt := normalizeText(prompt); safePrompt != "" {
		query.Set("prompt", safePrompt)
	}
	if style := normalizeText(params.Style); style != "" {
		query.Set("style", style)
	}
	if ratio := normalizeText(params.AspectRatio); ratio != "" {
		query.Set("aspect_ratio", ratio)
	}
	if ref := strings.TrimSpace(params.ReferenceImage); ref != "" {
		query.Set("reference_image", ref)
	}
	if params.UTMSource != "" {
		query.Set("utm_source", params.UTMSource)
	} else {
		query.Set("utm_source", "muse-image-art-package")
	}
	if params.UTMMedium != "" {
		query.Set("utm_medium", params.UTMMedium)
	} else {
		query.Set("utm_medium", "go")
	}
	u.RawQuery = query.Encode()
	return u.String()
}

// CreatePageMeta builds a simple SEO metadata object around muse image queries.
func CreatePageMeta(query string) PageMeta {
	safeQuery := normalizeText(query)
	if safeQuery == "" {
		safeQuery = "muse image"
	}
	return PageMeta{
		Title:       safeQuery + " | Muse Image prompt ideas and AI image workflow",
		Description: "Explore " + safeQuery + " ideas with Muse Image style prompts, SEO-ready metadata, visual workflow helpers, and direct links back to https://muse-image.art for AI image generation.",
		Canonical:   Homepage,
		Keywords:    SEOKeywords(safeQuery),
	}
}
