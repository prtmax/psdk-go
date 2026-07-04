package variable

import (
	"regexp"
	"strings"
)

// ReplaceVariable replace variable
func ReplaceVariable(text string, variable map[string]string) string {
	if !(strings.Contains(text, "{{") && strings.Contains(text, "}}")) {
		return text
	}
	r := regexp.MustCompile(`[^\\]{{(?P<varx>.*?)}}`)
	for {
		match := r.FindAllString(text, -1)
		names := r.SubexpNames()

		if len(names) == 0 {
			break
		}
		for i, k := range names {
			if i == 0 || k == "" {
				continue
			}
			matchLen := len(match)
			if matchLen == 0 {
				return text
			}
			ix := i
			if i >= matchLen {
				ix = matchLen - 1
			}
			nameOrig := match[ix]
			if !strings.HasPrefix(nameOrig, "{{") {
				nameOrig = nameOrig[1:]
			}
			name := strings.ReplaceAll(nameOrig, "{{", "")
			name = strings.ReplaceAll(name, "}}", "")
			name = strings.TrimSpace(name)

			if val, ok := variable[name]; ok {
				text = strings.ReplaceAll(text, nameOrig, val)
			} else {
				text = strings.ReplaceAll(text, nameOrig, "")
			}
		}
	}
	return text

}
