package main

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

// convert returns the readable form of text if it is a single web URL containing
// percent-encoded non-ASCII characters. ok is false if nothing should change.
// Keep the rules in step with mac/Sources/URLDecoder.swift.
func convert(text string) (readable string, ok bool) {
	url := strings.TrimSpace(text)
	lower := strings.ToLower(url)
	if !strings.HasPrefix(lower, "http://") && !strings.HasPrefix(lower, "https://") {
		return "", false
	}
	if strings.IndexFunc(url, unicode.IsSpace) >= 0 {
		return "", false
	}
	decoded := decodeNonASCII(url)
	return decoded, decoded != url
}

// decodeNonASCII decodes only valid multi-byte UTF-8 escapes. ASCII escapes such as
// %20, %2F, %26 and %25 stay encoded, because decoding them can change the URL's meaning.
func decodeNonASCII(s string) string {
	var out strings.Builder
	for i := 0; i < len(s); {
		var buf [utf8.UTFMax]byte
		n := 0
		for n < len(buf) {
			b, ok := escapedByte(s, i+n*3)
			if !ok {
				break
			}
			buf[n] = b
			n++
		}
		// Invisible characters (spaces, zero-width, direction overrides) are not
		// printable, so they stay encoded.
		r, size := utf8.DecodeRune(buf[:n])
		if size > 1 && unicode.IsPrint(r) {
			out.WriteRune(r)
			i += size * 3
			continue
		}
		out.WriteByte(s[i])
		i++
	}
	return out.String()
}

func escapedByte(s string, i int) (byte, bool) {
	if i+2 >= len(s) || s[i] != '%' {
		return 0, false
	}
	high, ok1 := hexValue(s[i+1])
	low, ok2 := hexValue(s[i+2])
	return high<<4 | low, ok1 && ok2
}

func hexValue(c byte) (byte, bool) {
	switch {
	case c >= '0' && c <= '9':
		return c - '0', true
	case c >= 'A' && c <= 'F':
		return c - 'A' + 10, true
	case c >= 'a' && c <= 'f':
		return c - 'a' + 10, true
	}
	return 0, false
}
