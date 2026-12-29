import Foundation

enum ReadableURL {
    /// Returns the readable form of `text` if it is a single web URL containing
    /// percent-encoded non-ASCII characters; nil if nothing should change.
    static func convert(_ text: String) -> String? {
        let url = text.trimmingCharacters(in: .whitespacesAndNewlines)
        let lower = url.lowercased()
        guard lower.hasPrefix("http://") || lower.hasPrefix("https://"),
              url.rangeOfCharacter(from: .whitespacesAndNewlines) == nil
        else { return nil }
        let decoded = decodeNonASCII(url)
        return decoded == url ? nil : decoded
    }

    /// Decodes only valid multi-byte UTF-8 escapes. ASCII escapes such as %20, %2F,
    /// %26 and %25 stay encoded, because decoding them can change what the URL means.
    private static func decodeNonASCII(_ text: String) -> String {
        let input = Array(text.utf8)
        var output: [UInt8] = []
        var i = 0
        while i < input.count {
            if let first = escapedByte(input, at: i), let length = sequenceLength(first) {
                let bytes = (0..<length).compactMap { escapedByte(input, at: i + $0 * 3) }
                let char = String(decoding: bytes, as: UTF8.self)
                if bytes.count == length, Array(char.utf8) == bytes,
                   let scalar = char.unicodeScalars.first, isVisible(scalar) {
                    output += bytes
                    i += length * 3
                    continue
                }
            }
            output.append(input[i])
            i += 1
        }
        return String(decoding: output, as: UTF8.self)
    }

    private static func escapedByte(_ bytes: [UInt8], at i: Int) -> UInt8? {
        guard i + 2 < bytes.count, bytes[i] == UInt8(ascii: "%"),
              let high = hexValue(bytes[i + 1]), let low = hexValue(bytes[i + 2])
        else { return nil }
        return high << 4 | low
    }

    private static func hexValue(_ byte: UInt8) -> UInt8? {
        switch byte {
        case 0x30...0x39: return byte - 0x30
        case 0x41...0x46: return byte - 0x41 + 10
        case 0x61...0x66: return byte - 0x61 + 10
        default: return nil
        }
    }

    private static func sequenceLength(_ byte: UInt8) -> Int? {
        switch byte {
        case 0xC2...0xDF: return 2
        case 0xE0...0xEF: return 3
        case 0xF0...0xF4: return 4
        default: return nil
        }
    }

    /// Invisible characters (spaces, zero-width, text-direction overrides) stay encoded.
    private static func isVisible(_ scalar: Unicode.Scalar) -> Bool {
        switch scalar.properties.generalCategory {
        case .control, .format, .spaceSeparator, .lineSeparator, .paragraphSeparator,
             .privateUse, .surrogate, .unassigned: return false
        default: return true
        }
    }
}
