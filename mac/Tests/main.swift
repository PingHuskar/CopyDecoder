import Foundation

let cases: [(String, String?)] = [
    ("https://musicstation.kapook.com/%E0%B8%A3%E0%B8%B3%E0%B8%A7%E0%B8%87%E0%B8%9B%E0%B8%B5%E0%B9%83%E0%B8%AB%E0%B8%A1%E0%B9%88.html",
     "https://musicstation.kapook.com/รำวงปีใหม่.html"),
    ("https://musicstation.kapook.com/รำวงปีใหม่.html", nil),
    ("https://a.com/%e0%b8%a3?q=a%20b%26c%2Fd%25", "https://a.com/ร?q=a%20b%26c%2Fd%25"),
    ("https://a.com/%F0%9F%8E%89", "https://a.com/🎉"),
    ("https://a.com/x%20y", nil),
    ("https://a.com/%E0%B8", nil),                // truncated
    ("https://a.com/%FF%E0%41%41%", nil),         // invalid
    ("https://a.com/%E2%80%AEx%C2%A0", nil),      // direction override, no-break space
    ("https://a.com/%25E0%25B8%25A3", nil),       // double-encoded
    ("see https://a.com/%E0%B8%A3", nil),         // not only a URL
    ("%E0%B8%A3", nil),
    ("", nil),
]
var failed = 0
for (input, expected) in cases {
    let got = ReadableURL.convert(input)
    if got != expected { failed += 1; print("FAIL \(input)\n  got \(got ?? "nil")\n  expected \(expected ?? "nil")") }
}
print("\(cases.count - failed)/\(cases.count) passed")
exit(failed == 0 ? 0 : 1)
