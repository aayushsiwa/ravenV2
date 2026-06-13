package utils

import (
	"regexp"
	"strings"
)

var (
	reSpace = regexp.MustCompile(`\s+`)
	reClean = regexp.MustCompile(`[^a-z0-9-]`)
	reDash  = regexp.MustCompile(`-+`)
)

func Slugify(value string) string {
	base := strings.TrimSpace(strings.ToLower(value))
	base = strings.ReplaceAll(base, "_", " ")
	base = reSpace.ReplaceAllString(base, "-")
	base = reClean.ReplaceAllString(base, "")
	base = reDash.ReplaceAllString(base, "-")
	base = strings.Trim(base, "-")
	if base == "" {
		return "feed"
	}
	return base
}
