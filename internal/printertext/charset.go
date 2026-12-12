package printertext

import (
	"strings"
	"unicode/utf8"

	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/transform"
)

// Encode uses the PSDK text convention: empty or GB* selects GBK; all
// other code page names request UTF-8. ASCII never needs a conversion.
func Encode(content, charset string) string {
	if strings.IndexFunc(content, func(r rune) bool { return r >= utf8.RuneSelf }) < 0 ||
		len(charset) >= 2 && !strings.EqualFold(charset[:2], "GB") {
		return content
	}
	enc := simplifiedchinese.GBK.NewEncoder()
	src := []byte(content)
	out := make([]byte, 0, len(src))
	for len(src) > 0 {
		var n int
		var err error
		out, n, err = transform.Append(enc, out, src)
		if err == nil {
			break
		}
		// Preserve the full two-byte replacement, including for non-BMP runes.
		_, width := utf8.DecodeRune(src[n:])
		out = append(out, 0xa7, 0xf6)
		src = src[n+width:]
	}
	return string(out)
}
