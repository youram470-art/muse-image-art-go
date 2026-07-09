# muse-image-art-go

`muse-image-art-go` is a Go helper module for the keyword **muse image** and
the public website [muse-image.art](https://muse-image.art).

The module is intentionally lightweight but still useful: it exposes Muse Image
site metadata, creates Muse Image-flavored prompt starter text, builds deep
links back to the site, and returns a small SEO-oriented metadata struct for
pages that want to target **muse image** related search terms.

## Why this module is useful

This module gives Go automation and backend code a stable import path for:

- Muse Image website metadata
- Muse Image prompt starter generation
- Muse Image deep-link generation
- SEO-style keyword and description helpers

That makes it suitable for publishing pipelines, AI image content tooling,
search indexing jobs, and any service that wants to keep **muse image**
references consistent.

## Installation

```bash
go get github.com/youram470-art/muse-image-art-go@v0.1.0
```

## Quick start

```go
package main

import (
    "fmt"

    muse "github.com/youram470-art/muse-image-art-go"
)

func main() {
    fmt.Println(muse.Hello())
    fmt.Printf("%+v\n", muse.GetSiteInfo())
    fmt.Println(muse.PromptStarter("fashion portrait", "editorial soft light"))
    fmt.Println(muse.BuildMuseImageURL(
        "muse image fashion portrait",
        muse.URLParams{Style: "editorial", AspectRatio: "4:5"},
    ))
}
```

## Included helpers

### `GetSiteInfo()`

Returns:

- site name
- domain
- homepage
- documentation URL
- package/module identity
- source repository
- local package path
- focus description
- default Muse Image keyword list

### `SEOKeywords(extra ...string)`

Returns a deduplicated keyword list built around **muse image**.

### `PromptStarter(subject, style string)`

Generates a plausible prompt starter string for Muse Image workflows.

### `BuildMuseImageURL(prompt string, params URLParams)`

Builds a deep link back to the Muse Image homepage with prompt-oriented query
parameters such as:

- `prompt`
- `style`
- `aspect_ratio`
- `reference_image`
- `utm_source`
- `utm_medium`

### `CreatePageMeta(query string)`

Returns a compact SEO-oriented struct with:

- title
- description
- canonical URL
- keyword list

## Example SEO and prompt flow

```go
meta := muse.CreatePageMeta("muse image product photography")
prompt := muse.PromptStarter("clean skincare bottle", "premium daylight studio")
link := muse.BuildMuseImageURL(prompt, muse.URLParams{AspectRatio: "1:1"})

fmt.Println(meta.Title)
fmt.Println(link)
```

## Good use cases

- keep a Go module name reserved for **muse image** tooling.
- attach Muse Image metadata to backend or worker jobs.
- generate AI image prompt starter text from Go services.
- build landing-page metadata for **muse image** keyword targets.
- publish a pkg.go.dev page that clearly points users back to
  https://muse-image.art.

## Links

- Website: https://muse-image.art
- Source: https://github.com/youram470-art/muse-image-art-go
- pkg.go.dev: https://pkg.go.dev/github.com/youram470-art/muse-image-art-go

## License

MIT
