package remux

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/guowanghushifu/mkv-maker/internal/media/bdinfo"
)

func BuildFilename(d Draft) string {
	audioLabel := "UnknownAudio"
	if track, ok := d.DefaultSelectedAudio(); ok && strings.TrimSpace(track.CodecLabel) != "" {
		audioLabel = track.CodecLabel
	}

	raw := strings.ReplaceAll(stripReleaseGroupSuffix(d.Title), "_", ".")
	name, year := splitNameYear(raw)
	region := ""
	if regionVersionPattern.MatchString(raw) {
		region = "UHD"
		name = strings.Trim(regionVersionPattern.ReplaceAllString(name, ""), " .-_")
	}
	hdr := bdinfo.DynamicRangeLabel(d.Video.HDRType, d.EnableDV)

	segments := []string{name, year, region, "BluRay", "Remux", hdr, d.Video.Resolution, d.Video.Codec, audioLabel}
	joined := strings.Join(compact(segments), ".")
	joined = strings.ReplaceAll(joined, " ", ".")
	return sanitizeFilename(joined) + ".mkv"
}

var titleYearPattern = regexp.MustCompile(`(?:[ .])((?:18|19|20)\d{2})(?:[ .]|$)`)

func splitNameYear(title string) (string, string) {
	m := titleYearPattern.FindStringSubmatchIndex(title)
	if m == nil {
		return title, ""
	}
	name := strings.Trim(title[:m[2]], " .-_")
	year := title[m[2]:m[3]]
	if name == "" {
		return title, ""
	}
	return name, year
}

var regionVersionPattern = regexp.MustCompile(`(?i)\b(ULTRAHD|UHD)\b`)

func stripReleaseGroupSuffix(title string) string {
	index := strings.LastIndex(title, "-")
	if index <= 0 || !containsFilenameTag(title, "BluRay") {
		return title
	}

	group := title[index+1:]
	if len(group) < 3 {
		return title
	}
	for _, r := range group {
		if r != '@' && !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			return title
		}
	}
	return strings.TrimRight(title[:index], " ._")
}

func filenameTagPattern(tag string) *regexp.Regexp {
	parts := strings.FieldsFunc(tag, func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	})
	if len(parts) == 0 {
		return nil
	}

	pattern := `(?i)(^|[^[:alnum:]])(` + strings.Join(parts, `[^[:alnum:]]*`) + `)([^[:alnum:]]|$)`
	return regexp.MustCompile(pattern)
}

func containsFilenameTag(filename, tag string) bool {
	pattern := filenameTagPattern(tag)
	return pattern != nil && pattern.MatchString(filename)
}

func compact(in []string) []string {
	out := make([]string, 0, len(in))
	for _, item := range in {
		if strings.TrimSpace(item) != "" {
			out = append(out, item)
		}
	}
	return out
}

func sanitizeFilename(value string) string {
	builder := strings.Builder{}
	lastDot := false
	lastSpace := false

	for _, r := range value {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r) || r == '(' || r == ')':
			builder.WriteRune(r)
			lastDot = false
			lastSpace = false
		case r == '.' || r == '+' || r == '-' || r == '_':
			out := r
			if r == '_' {
				out = '.'
			}
			if !lastDot && builder.Len() > 0 {
				builder.WriteRune(out)
				lastDot = out == '.'
				lastSpace = false
			}
		case unicode.IsSpace(r):
			if !lastSpace && builder.Len() > 0 {
				builder.WriteRune(' ')
				lastSpace = true
				lastDot = false
			}
		}
	}

	return strings.Trim(builder.String(), " .")
}
