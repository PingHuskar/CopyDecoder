# CopyDecoder

A small macOS menu bar and Windows tray app that makes copied links readable.

When you copy a link full of codes like `%E0%B8`, it replaces them with the actual
characters. It works for any non-English script, and for emoji.

## Install on macOS

Requires macOS 14 or later, on Apple silicon or Intel.

1. Download the `.dmg` from [Releases](https://github.com/PingHuskar/CopyDecoder/releases/latest).
2. Open it and drag **CopyDecoder** to **Applications**.
3. Open CopyDecoder. A link icon appears in the menu bar.

The app is not notarized by Apple, so macOS blocks it the first time. To allow it,
try to open it once, then go to **System Settings > Privacy & Security** and click
**Open Anyway**. If macOS asks whether CopyDecoder may read the clipboard, allow it.

## Install on Windows

Requires 64-bit Windows 10 or later.

1. Download [CopyDecoder.exe](windows/CopyDecoder.exe) and put it somewhere permanent.
2. Open it. An icon appears in the system tray, possibly behind the **^** arrow.
3. Click the icon to open the menu.

The app is not signed, so SmartScreen may block it the first time. To allow it, click
**More info**, then **Run anyway**. If you move the file later, turn on
**Launch at Login** again.

## Menu

- **Decode Copied URLs**: turn decoding on or off.
- **Launch at Login**: start the app when you log in.
- **Quit CopyDecoder**

## What it changes

- It acts only when the whole copied text is a single `http` or `https` link.
- ASCII codes such as `%20`, `%2F` and `%26` stay encoded, because decoding them can
  break a link. Invisible characters stay encoded too.
- Converted links become plain text.
- Items that password managers mark as private are ignored.
- Everything happens on your computer. The app makes no network requests.

The app can change the text only just after it is copied, so a clipboard manager or
Windows clipboard history (Win+V) may also record the original link.

## Build

**macOS** (Swift, in [mac](mac)) requires the Xcode Command Line Tools
(`xcode-select --install`):

```bash
mac/build.sh      # run the tests and build mac/build/CopyDecoder.app
mac/make-dmg.sh   # also package mac/build/CopyDecoder-<version>.dmg
```

**Windows** (Go, in [windows](windows)) requires Go 1.22 or later. From macOS or Linux:

```bash
windows/build.sh  # run the tests and build windows/CopyDecoder.exe
```

On Windows, inside the `windows` folder:

```
go test
go build -trimpath -ldflags "-H=windowsgui -s -w" -o CopyDecoder.exe .
```

## License

[MIT](LICENSE)
