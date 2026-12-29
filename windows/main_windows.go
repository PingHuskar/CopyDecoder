// CopyDecoder for Windows: a tray app that makes copied links readable.
package main

import (
	_ "embed"
	"os"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed icon.png
var iconPNG []byte

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	shell32  = syscall.NewLazyDLL("shell32.dll")
	advapi32 = syscall.NewLazyDLL("advapi32.dll")

	addClipboardFormatListener    = user32.NewProc("AddClipboardFormatListener")
	removeClipboardFormatListener = user32.NewProc("RemoveClipboardFormatListener")
	openClipboard                 = user32.NewProc("OpenClipboard")
	closeClipboard                = user32.NewProc("CloseClipboard")
	emptyClipboard                = user32.NewProc("EmptyClipboard")
	getClipboardData              = user32.NewProc("GetClipboardData")
	setClipboardData              = user32.NewProc("SetClipboardData")
	isClipboardFormatAvailable    = user32.NewProc("IsClipboardFormatAvailable")
	registerClipboardFormat       = user32.NewProc("RegisterClipboardFormatW")
	registerWindowMessage         = user32.NewProc("RegisterWindowMessageW")
	registerClassEx               = user32.NewProc("RegisterClassExW")
	createWindowEx                = user32.NewProc("CreateWindowExW")
	destroyWindow                 = user32.NewProc("DestroyWindow")
	defWindowProc                 = user32.NewProc("DefWindowProcW")
	getMessage                    = user32.NewProc("GetMessageW")
	dispatchMessage               = user32.NewProc("DispatchMessageW")
	postMessage                   = user32.NewProc("PostMessageW")
	postQuitMessage               = user32.NewProc("PostQuitMessage")
	createPopupMenu               = user32.NewProc("CreatePopupMenu")
	appendMenu                    = user32.NewProc("AppendMenuW")
	trackPopupMenu                = user32.NewProc("TrackPopupMenu")
	destroyMenu                   = user32.NewProc("DestroyMenu")
	getCursorPos                  = user32.NewProc("GetCursorPos")
	setForegroundWindow           = user32.NewProc("SetForegroundWindow")
	setProcessDPIAware            = user32.NewProc("SetProcessDPIAware")
	createIconFromResourceEx      = user32.NewProc("CreateIconFromResourceEx")
	loadIcon                      = user32.NewProc("LoadIconW")
	messageBox                    = user32.NewProc("MessageBoxW")
	shellNotifyIcon               = shell32.NewProc("Shell_NotifyIconW")
	getModuleHandle               = kernel32.NewProc("GetModuleHandleW")
	createMutex                   = kernel32.NewProc("CreateMutexW")
	globalAlloc                   = kernel32.NewProc("GlobalAlloc")
	globalFree                    = kernel32.NewProc("GlobalFree")
	globalLock                    = kernel32.NewProc("GlobalLock")
	globalUnlock                  = kernel32.NewProc("GlobalUnlock")
	globalSize                    = kernel32.NewProc("GlobalSize")
	moveMemory                    = kernel32.NewProc("RtlMoveMemory")
	regGetValue                   = advapi32.NewProc("RegGetValueW")
	regSetKeyValue                = advapi32.NewProc("RegSetKeyValueW")
	regDeleteKeyValue             = advapi32.NewProc("RegDeleteKeyValueW")
)

const (
	wmNull            = 0x0000
	wmDestroy         = 0x0002
	wmLButtonUp       = 0x0202
	wmRButtonUp       = 0x0205
	wmClipboardUpdate = 0x031D
	wmTray            = 0x8001 // WM_APP + 1

	cfUnicodeText = 13
	cfHDrop       = 15

	nimAdd, nimDelete          = 0, 2
	nifMessageIconTip          = 1 | 2 | 4
	mfChecked, mfSeparator     = 0x8, 0x800
	tpmRightButtonReturnCmd    = 0x2 | 0x100
	idEnabled, idLogin, idQuit = 1, 2, 3

	appName = "CopyDecoder"
	runKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
)

type point struct{ x, y int32 }

type message struct {
	hwnd           uintptr
	message        uint32
	wParam, lParam uintptr
	time           uint32
	pt             point
	private        uint32
}

type windowClass struct {
	size, style                        uint32
	wndProc                            uintptr
	clsExtra, wndExtra                 int32
	instance, icon, cursor, background uintptr
	menuName, className                *uint16
	iconSm                             uintptr
}

type notifyIconData struct {
	size             uint32
	hwnd             uintptr
	id, flags        uint32
	callbackMessage  uint32
	icon             uintptr
	tip              [128]uint16
	state, stateMask uint32
	info             [256]uint16
	version          uint32
	infoTitle        [64]uint16
	infoFlags        uint32
	guid             syscall.GUID
	balloonIcon      uintptr
}

// Compile-time checks that the structs match the sizes 64-bit Windows expects.
var (
	_ [48]byte  = [unsafe.Sizeof(message{})]byte{}
	_ [80]byte  = [unsafe.Sizeof(windowClass{})]byte{}
	_ [976]byte = [unsafe.Sizeof(notifyIconData{})]byte{}
)

var (
	enabled        = true
	trayIcon       notifyIconData
	taskbarCreated uint32
	// Formats that password managers use to keep data away from clipboard tools.
	excludeFormats   [2]uintptr
	canIncludeFormat uintptr
)

func utf16Ptr(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		panic(err)
	}
	return p
}

func registerFormat(name string) uintptr {
	f, _, _ := registerClipboardFormat.Call(uintptr(unsafe.Pointer(utf16Ptr(name))))
	return f
}

func formatAvailable(format uintptr) bool {
	r, _, _ := isClipboardFormatAvailable.Call(format)
	return r != 0
}

// clipboardBytes copies a clipboard format's data. The clipboard must be open.
func clipboardBytes(format uintptr) []byte {
	handle, _, _ := getClipboardData.Call(format)
	if handle == 0 {
		return nil
	}
	size, _, _ := globalSize.Call(handle)
	src, _, _ := globalLock.Call(handle)
	if src == 0 || size == 0 {
		return nil
	}
	defer globalUnlock.Call(handle)
	data := make([]byte, size)
	moveMemory.Call(uintptr(unsafe.Pointer(&data[0])), src, size)
	return data
}

func clipboardText() string {
	data := clipboardBytes(cfUnicodeText)
	text := make([]uint16, len(data)/2)
	for i := range text {
		text[i] = uint16(data[i*2]) | uint16(data[i*2+1])<<8
	}
	return syscall.UTF16ToString(text) // stops at the terminating NUL
}

// isPrivate reports whether the clipboard owner asked tools to ignore the data.
func isPrivate() bool {
	for _, f := range excludeFormats {
		if formatAvailable(f) {
			return true
		}
	}
	if formatAvailable(canIncludeFormat) {
		for _, b := range clipboardBytes(canIncludeFormat) {
			if b != 0 {
				return false
			}
		}
		return true // a zero value means "keep out of clipboard history"
	}
	return false
}

func onClipboardChange(hwnd uintptr) {
	if !enabled || !formatAvailable(cfUnicodeText) || formatAvailable(cfHDrop) {
		return
	}
	// Another program may briefly hold the clipboard open.
	opened := false
	for i := 0; i < 20 && !opened; i++ {
		if i > 0 {
			time.Sleep(5 * time.Millisecond)
		}
		r, _, _ := openClipboard.Call(hwnd)
		opened = r != 0
	}
	if !opened {
		return
	}
	defer closeClipboard.Call()

	if isPrivate() {
		return
	}
	readable, ok := convert(clipboardText())
	if !ok {
		return
	}
	setClipboardText(readable)
}

// setClipboardText replaces the clipboard with plain text. The clipboard must be open,
// which also guarantees nothing newer is overwritten.
func setClipboardText(text string) {
	data, err := syscall.UTF16FromString(text)
	if err != nil {
		return
	}
	size := uintptr(len(data) * 2)
	handle, _, _ := globalAlloc.Call(0x2, size) // GMEM_MOVEABLE
	if handle == 0 {
		return
	}
	dst, _, _ := globalLock.Call(handle)
	if dst == 0 {
		globalFree.Call(handle)
		return
	}
	moveMemory.Call(dst, uintptr(unsafe.Pointer(&data[0])), size)
	globalUnlock.Call(handle)
	if r, _, _ := emptyClipboard.Call(); r == 0 {
		globalFree.Call(handle)
		return
	}
	// On success Windows owns the memory.
	if r, _, _ := setClipboardData.Call(cfUnicodeText, handle); r == 0 {
		globalFree.Call(handle)
	}
}

func startupCommand() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	return `"` + exe + `"`
}

func startsAtLogin() bool {
	var buf [1024]uint16
	size := uint32(len(buf) * 2)
	r, _, _ := regGetValue.Call(uintptr(syscall.HKEY_CURRENT_USER),
		uintptr(unsafe.Pointer(utf16Ptr(runKey))), uintptr(unsafe.Pointer(utf16Ptr(appName))),
		0x2, // RRF_RT_REG_SZ
		0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&size)))
	return r == 0 && strings.EqualFold(syscall.UTF16ToString(buf[:]), startupCommand())
}

func toggleLogin(hwnd uintptr) {
	key, name := utf16Ptr(runKey), utf16Ptr(appName)
	var r uintptr
	if startsAtLogin() {
		r, _, _ = regDeleteKeyValue.Call(uintptr(syscall.HKEY_CURRENT_USER),
			uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)))
	} else {
		value, err := syscall.UTF16FromString(startupCommand())
		if err != nil {
			return
		}
		r, _, _ = regSetKeyValue.Call(uintptr(syscall.HKEY_CURRENT_USER),
			uintptr(unsafe.Pointer(key)), uintptr(unsafe.Pointer(name)),
			1, // REG_SZ
			uintptr(unsafe.Pointer(&value[0])), uintptr(len(value)*2))
	}
	if r != 0 {
		showError(hwnd, "Could not change Launch at Login: "+syscall.Errno(r).Error())
	}
}

func showError(hwnd uintptr, text string) {
	messageBox.Call(hwnd, uintptr(unsafe.Pointer(utf16Ptr(text))),
		uintptr(unsafe.Pointer(utf16Ptr(appName))), 0x10) // MB_ICONERROR
}

func showMenu(hwnd uintptr) {
	menu, _, _ := createPopupMenu.Call()
	if menu == 0 {
		return
	}
	defer destroyMenu.Call(menu)
	add := func(id uintptr, title string, checked bool) {
		var flags uintptr
		if checked {
			flags = mfChecked
		}
		appendMenu.Call(menu, flags, id, uintptr(unsafe.Pointer(utf16Ptr(title))))
	}
	add(idEnabled, "Decode Copied URLs", enabled)
	add(idLogin, "Launch at Login", startsAtLogin())
	appendMenu.Call(menu, mfSeparator, 0, 0)
	add(idQuit, "Quit "+appName, false)

	var pt point
	getCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	setForegroundWindow.Call(hwnd) // so the menu closes when clicking elsewhere
	id, _, _ := trackPopupMenu.Call(menu, tpmRightButtonReturnCmd,
		uintptr(pt.x), uintptr(pt.y), 0, hwnd, 0)
	postMessage.Call(hwnd, wmNull, 0, 0)

	switch id {
	case idEnabled:
		enabled = !enabled
	case idLogin:
		toggleLogin(hwnd)
	case idQuit:
		destroyWindow.Call(hwnd)
	}
}

func windowProc(hwnd, msg, wParam, lParam uintptr) uintptr {
	switch uint32(msg) {
	case wmClipboardUpdate:
		onClipboardChange(hwnd)
		return 0
	case wmTray:
		if e := uint32(lParam); e == wmLButtonUp || e == wmRButtonUp {
			showMenu(hwnd)
		}
		return 0
	case wmDestroy:
		removeClipboardFormatListener.Call(hwnd)
		shellNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&trayIcon)))
		postQuitMessage.Call(0)
		return 0
	case taskbarCreated: // Explorer restarted, so the icon must be added again
		shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&trayIcon)))
		return 0
	}
	r, _, _ := defWindowProc.Call(hwnd, msg, wParam, lParam)
	return r
}

func loadTrayIcon() uintptr {
	icon, _, _ := createIconFromResourceEx.Call(uintptr(unsafe.Pointer(&iconPNG[0])),
		uintptr(len(iconPNG)), 1, 0x00030000, 32, 32, 0)
	if icon == 0 {
		icon, _, _ = loadIcon.Call(0, 32512) // IDI_APPLICATION
	}
	return icon
}

func main() {
	runtime.LockOSThread() // window messages belong to one thread

	// Allow one copy at a time. The mutex is released when the process exits.
	_, _, err := createMutex.Call(0, 0, uintptr(unsafe.Pointer(utf16Ptr(`Local\CopyDecoder`))))
	if err == syscall.ERROR_ALREADY_EXISTS {
		return
	}
	setProcessDPIAware.Call()

	excludeFormats[0] = registerFormat("ExcludeClipboardContentFromMonitorProcessing")
	excludeFormats[1] = registerFormat("Clipboard Viewer Ignore")
	canIncludeFormat = registerFormat("CanIncludeInClipboardHistory")
	tc, _, _ := registerWindowMessage.Call(uintptr(unsafe.Pointer(utf16Ptr("TaskbarCreated"))))
	taskbarCreated = uint32(tc)

	instance, _, _ := getModuleHandle.Call(0)
	className := utf16Ptr(appName)
	class := windowClass{wndProc: syscall.NewCallback(windowProc), instance: instance, className: className}
	class.size = uint32(unsafe.Sizeof(class))
	registerClassEx.Call(uintptr(unsafe.Pointer(&class)))
	// A hidden normal window: message-only windows do not receive TaskbarCreated.
	hwnd, _, err := createWindowEx.Call(0, uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(className)), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if hwnd == 0 {
		showError(0, "Could not start: "+err.Error())
		os.Exit(1)
	}

	trayIcon = notifyIconData{hwnd: hwnd, id: 1, flags: nifMessageIconTip, callbackMessage: wmTray, icon: loadTrayIcon()}
	trayIcon.size = uint32(unsafe.Sizeof(trayIcon))
	copy(trayIcon.tip[:], syscall.StringToUTF16(appName))
	shellNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&trayIcon)))

	if r, _, err := addClipboardFormatListener.Call(hwnd); r == 0 {
		showError(hwnd, "Could not watch the clipboard: "+err.Error())
		destroyWindow.Call(hwnd)
		os.Exit(1)
	}

	var msg message
	for {
		r, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			return
		}
		dispatchMessage.Call(uintptr(unsafe.Pointer(&msg)))
	}
}
