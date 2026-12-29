package main

import "testing"

func TestConvert(t *testing.T) {
	cases := []struct{ in, want string }{ // empty want: must be left alone
		{"https://musicstation.kapook.com/%E0%B8%A3%E0%B8%B3%E0%B8%A7%E0%B8%87%E0%B8%9B%E0%B8%B5%E0%B9%83%E0%B8%AB%E0%B8%A1%E0%B9%88.html",
			"https://musicstation.kapook.com/รำวงปีใหม่.html"},
		{"https://musicstation.kapook.com/รำวงปีใหม่.html", ""},
		{"https://a.com/%e0%b8%a3?q=a%20b%26c%2Fd%25", "https://a.com/ร?q=a%20b%26c%2Fd%25"},
		{"https://a.com/%F0%9F%8E%89", "https://a.com/🎉"},
		{" HTTPS://a.com/%E0%B8%A3\r\n", "HTTPS://a.com/ร"},
		{"https://a.com/x%20y", ""},
		{"https://a.com/%E0%B8", ""},           // truncated
		{"https://a.com/%FF%E0%41%41%", ""},    // invalid
		{"https://a.com/%ED%A0%80", ""},        // surrogate
		{"https://a.com/%E2%80%AEx%C2%A0", ""}, // direction override, no-break space
		{"https://a.com/%25E0%25B8%25A3", ""},  // double-encoded
		{"see https://a.com/%E0%B8%A3", ""},    // not only a URL
		{"%E0%B8%A3", ""},
		{"", ""},
	}
	for _, c := range cases {
		got, ok := convert(c.in)
		if ok != (c.want != "") || (ok && got != c.want) {
			t.Errorf("convert(%q) = %q, %v; want %q", c.in, got, ok, c.want)
		}
	}
}
