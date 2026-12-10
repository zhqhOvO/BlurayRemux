package remux

import (
	"regexp"
	"strings"
	"unicode"
)

func BuildFilename(d Draft) string {
	audioLabel := "UnknownAudio"
	if track, ok := d.DefaultSelectedAudio(); ok && strings.TrimSpace(track.CodecLabel) != "" {
		audioLabel = track.CodecLabel
	}

	hdrLabel := d.Video.HDRType
	if d.EnableDV && !strings.Contains(strings.ToUpper(hdrLabel), "DV") {
		hdrLabel = "DV.HDR"
	}
	if strings.EqualFold(strings.TrimSpace(hdrLabel), "HDR.DV") {
		hdrLabel = "DV.HDR"
	}

	title := stripReleaseGroupSuffix(d.Title)
	if containsFilenameTag(title, "BluRay") && !containsFilenameTag(title, "Remux") {
		title = insertFilenameTagAfter(title, "BluRay", "Remux")
	}

	tags := []string{d.Video.Resolution, "BluRay", "Remux", hdrLabel, d.Video.Codec, audioLabel}
	missingTags := make([]string, 0, len(tags))
	for _, tag := range tags {
		if strings.TrimSpace(tag) != "" && !containsFilenameTag(title, tag) {
			missingTags = append(missingTags, tag)
		}
	}

	parts := []string{title}
	if len(missingTags) > 0 {
		if strings.TrimSpace(title) != "" {
			parts[0] += " - " + missingTags[0]
		} else {
			parts[0] = missingTags[0]
		}
		parts = append(parts, missingTags[1:]...)
	}
	return sanitizeFilename(strings.Join(compact(parts), ".")) + ".mkv"
}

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

func insertFilenameTagAfter(filename, anchor, tag string) string {
	matches := filenameTagPattern(anchor).FindStringSubmatchIndex(filename)
	if len(matches) < 6 {
		return filename
	}
	index := matches[5]
	return filename[:index] + "." + tag + filename[index:]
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
