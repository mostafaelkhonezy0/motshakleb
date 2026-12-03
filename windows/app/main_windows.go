//go:build windows

// متشقلب - Windows tray app. Ctrl+\ (or Ctrl+Shift+\) fixes the selected text
// (or the whole field) typed on the wrong keyboard layout, in any program.
package main

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"

	"motshakleb/core"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	shell32  = windows.NewLazySystemDLL("shell32.dll")

	pRegisterHotKey      = user32.NewProc("RegisterHotKey")
	pGetMessage          = user32.NewProc("GetMessageW")
	pTranslateMessage    = user32.NewProc("TranslateMessage")
	pDispatchMessage     = user32.NewProc("DispatchMessageW")
	pDefWindowProc       = user32.NewProc("DefWindowProcW")
	pRegisterClassEx     = user32.NewProc("RegisterClassExW")
	pCreateWindowEx      = user32.NewProc("CreateWindowExW")
	pPostQuitMessage     = user32.NewProc("PostQuitMessage")
	pSendInput           = user32.NewProc("SendInput")
	pGetAsyncKeyState    = user32.NewProc("GetAsyncKeyState")
	pOpenClipboard       = user32.NewProc("OpenClipboard")
	pCloseClipboard      = user32.NewProc("CloseClipboard")
	pEmptyClipboard      = user32.NewProc("EmptyClipboard")
	pGetClipboardData    = user32.NewProc("GetClipboardData")
	pSetClipboardData    = user32.NewProc("SetClipboardData")
	pGetClipboardSeq     = user32.NewProc("GetClipboardSequenceNumber")
	pCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	pAppendMenu          = user32.NewProc("AppendMenuW")
	pTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	pSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	pGetCursorPos        = user32.NewProc("GetCursorPos")
	pDestroyMenu         = user32.NewProc("DestroyMenu")
	pLoadIcon            = user32.NewProc("LoadIconW")
	pGetModuleHandle     = kernel32.NewProc("GetModuleHandleW")
	pGlobalAlloc         = kernel32.NewProc("GlobalAlloc")
	pGlobalLock          = kernel32.NewProc("GlobalLock")
	pGlobalUnlock        = kernel32.NewProc("GlobalUnlock")
	pNotifyIcon          = shell32.NewProc("Shell_NotifyIconW")
)

const (
	wmHotkey     = 0x0312
	wmApp        = 0x8000 + 1
	wmRButtonUp  = 0x0205
	wmLButtonUp  = 0x0202
	wmCommand    = 0x0111
	wmDestroy    = 0x0002
	modCtrl      = 0x0002
	modShift     = 0x0004
	modNoRepeat  = 0x4000
	vkOem5       = 0xDC
	vkOem102     = 0xE2
	vkControl    = 0x11
	vkShift      = 0x10
	vkMenu       = 0x12
	vkC          = 0x43
	vkV          = 0x56
	vkA          = 0x41
	cfUnicode    = 13
	gmemMoveable = 0x0002
	nimAdd       = 0
	nimDelete    = 2
	nifMessage   = 1
	nifIcon      = 2
	nifTip       = 4
	idAuto       = 1
	idQuit       = 2
	runKey       = `Software\Microsoft\Windows\CurrentVersion\Run`
	appName      = "Motshakleb"
)

type wndClassEx struct {
	Size       uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   windows.Handle
	Icon       windows.Handle
	Cursor     windows.Handle
	Background windows.Handle
	MenuName   *uint16
	ClassName  *uint16
	IconSm     windows.Handle
}

type point struct{ X, Y int32 }
type msg struct {
	Hwnd    windows.Handle
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
}

type notifyIconData struct {
	Size            uint32
	Wnd             windows.Handle
	ID              uint32
	Flags           uint32
	CallbackMessage uint32
	Icon            windows.Handle
	Tip             [128]uint16
	State           uint32
	StateMask       uint32
	Info            [256]uint16
	Version         uint32
	InfoTitle       [64]uint16
	InfoFlags       uint32
	GUID            windows.GUID
	BalloonIcon     windows.Handle
}

type keybdInput struct {
	Vk, Scan uint16
	Flags    uint32
	Time     uint32
	Extra    uintptr
}
type input struct {
	Type uint32
	_    uint32
	Ki   keybdInput
	_    [8]byte
}

var hwnd windows.Handle

func keyEvent(vk uint16, up bool) input {
	var f uint32
	if up {
		f = 2
	}
	return input{Type: 1, Ki: keybdInput{Vk: vk, Flags: f}}
}

func sendCombo(vk uint16) {
	in := []input{keyEvent(vkControl, false), keyEvent(vk, false), keyEvent(vk, true), keyEvent(vkControl, true)}
	pSendInput.Call(uintptr(len(in)), uintptr(unsafe.Pointer(&in[0])), unsafe.Sizeof(in[0]))
}

func keyDown(vk uintptr) bool {
	r, _, _ := pGetAsyncKeyState.Call(vk)
	return r&0x8000 != 0
}

func getClipboard() (string, bool) {
	for i := 0; i < 10; i++ {
		if r, _, _ := pOpenClipboard.Call(0); r != 0 {
			defer pCloseClipboard.Call()
			h, _, _ := pGetClipboardData.Call(cfUnicode)
			if h == 0 {
				return "", true
			}
			p, _, _ := pGlobalLock.Call(h)
			if p == 0 {
				return "", false
			}
			s := windows.UTF16PtrToString((*uint16)(unsafe.Pointer(p)))
			pGlobalUnlock.Call(h)
			return s, true
		}
		time.Sleep(15 * time.Millisecond)
	}
	return "", false
}

func setClipboard(s string) bool {
	u, err := windows.UTF16FromString(s)
	if err != nil {
		return false
	}
	for i := 0; i < 10; i++ {
		if r, _, _ := pOpenClipboard.Call(0); r != 0 {
			defer pCloseClipboard.Call()
			pEmptyClipboard.Call()
			h, _, _ := pGlobalAlloc.Call(gmemMoveable, uintptr(len(u)*2))
			if h == 0 {
				return false
			}
			p, _, _ := pGlobalLock.Call(h)
			copy(unsafe.Slice((*uint16)(unsafe.Pointer(p)), len(u)), u)
			pGlobalUnlock.Call(h)
			pSetClipboardData.Call(cfUnicode, h)
			return true
		}
		time.Sleep(15 * time.Millisecond)
	}
	return false
}

func seq() uintptr { r, _, _ := pGetClipboardSeq.Call(); return r }

func copySelection(vk uint16) (string, bool) {
	before := seq()
	sendCombo(vk)
	for i := 0; i < 25; i++ {
		time.Sleep(20 * time.Millisecond)
		if seq() != before {
			s, ok := getClipboard()
			return s, ok && s != ""
		}
	}
	return "", false
}

var busy bool

func fix() {
	if busy {
		return
	}
	busy = true
	defer func() { busy = false }()
	// wait for the user to release the shortcut keys
	for i := 0; i < 50 && (keyDown(vkControl) || keyDown(vkShift) || keyDown(vkMenu)); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	saved, hadText := getClipboard()
	text, ok := copySelection(vkC)
	if !ok { // no selection: select the whole field
		sendCombo(vkA)
		time.Sleep(60 * time.Millisecond)
		text, ok = copySelection(vkC)
	}
	if !ok {
		if hadText {
			setClipboard(saved)
		}
		return
	}
	if setClipboard(core.Convert(text)) {
		time.Sleep(40 * time.Millisecond)
		sendCombo(vkV)
		time.Sleep(300 * time.Millisecond)
	}
	if hadText {
		setClipboard(saved)
	}
}

func autostartOn() bool {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer k.Close()
	_, _, err = k.GetStringValue(appName)
	return err == nil
}

func setAutostart(on bool) {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.SET_VALUE)
	if err != nil {
		return
	}
	defer k.Close()
	if on {
		exe, _ := os.Executable()
		k.SetStringValue(appName, `"`+exe+`"`)
	} else {
		k.DeleteValue(appName)
	}
}

func utf16(s string) *uint16 { p, _ := windows.UTF16PtrFromString(s); return p }

func trayMenu() {
	m, _, _ := pCreatePopupMenu.Call()
	flags := uintptr(0)
	if autostartOn() {
		flags = 0x8 // MF_CHECKED
	}
	pAppendMenu.Call(m, flags, idAuto, uintptr(unsafe.Pointer(utf16("شغّل مع الويندوز / Start with Windows"))))
	pAppendMenu.Call(m, 0, idQuit, uintptr(unsafe.Pointer(utf16("خروج / Quit"))))
	var pt point
	pGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	pSetForegroundWindow.Call(uintptr(hwnd))
	pTrackPopupMenu.Call(m, 0, uintptr(pt.X), uintptr(pt.Y), 0, uintptr(hwnd), 0)
	pDestroyMenu.Call(m)
}

func wndProc(h windows.Handle, m uint32, w, l uintptr) uintptr {
	switch m {
	case wmHotkey:
		go fix()
		return 0
	case wmApp:
		if l == wmRButtonUp || l == wmLButtonUp {
			trayMenu()
		}
		return 0
	case wmCommand:
		switch w & 0xFFFF {
		case idAuto:
			setAutostart(!autostartOn())
		case idQuit:
			nid := notifyIconData{Wnd: h, ID: 1}
			nid.Size = uint32(unsafe.Sizeof(nid))
			pNotifyIcon.Call(nimDelete, uintptr(unsafe.Pointer(&nid)))
			pPostQuitMessage.Call(0)
		}
		return 0
	case wmDestroy:
		pPostQuitMessage.Call(0)
		return 0
	}
	r, _, _ := pDefWindowProc.Call(uintptr(h), uintptr(m), w, l)
	return r
}

func main() {
	runtime.LockOSThread()
	// only one copy at a time
	if _, err := windows.CreateMutex(nil, false, utf16("Local\\MotshaklebSingleInstance")); err == windows.ERROR_ALREADY_EXISTS {
		return
	}
	// first run: start with Windows by default
	if _, err := os.Stat(os.Getenv("APPDATA") + `\Motshakleb.initialized`); err != nil {
		setAutostart(true)
		os.WriteFile(os.Getenv("APPDATA")+`\Motshakleb.initialized`, []byte("1"), 0o644)
	}
	inst, _, _ := pGetModuleHandle.Call(0)
	cls := utf16("MotshaklebWnd")
	wc := wndClassEx{WndProc: syscall.NewCallback(wndProc), Instance: windows.Handle(inst), ClassName: cls}
	wc.Size = uint32(unsafe.Sizeof(wc))
	pRegisterClassEx.Call(uintptr(unsafe.Pointer(&wc)))
	h, _, _ := pCreateWindowEx.Call(0, uintptr(unsafe.Pointer(cls)), uintptr(unsafe.Pointer(utf16(appName))), 0, 0, 0, 0, 0, 0, 0, inst, 0)
	hwnd = windows.Handle(h)

	for i, hk := range []struct{ mod, vk uintptr }{
		{modCtrl, vkOem5}, {modCtrl, vkOem102}, {modCtrl | modShift, vkOem5}, {modCtrl | modShift, vkOem102},
	} {
		pRegisterHotKey.Call(h, uintptr(i+1), hk.mod|modNoRepeat, hk.vk)
	}

	icon, _, _ := pLoadIcon.Call(0, 32516) // IDI_INFORMATION; replaced by embedded icon when resource is present
	if r, _, _ := pLoadIcon.Call(inst, 1); r != 0 {
		icon = r
	}
	nid := notifyIconData{Wnd: hwnd, ID: 1, Flags: nifMessage | nifIcon | nifTip, CallbackMessage: wmApp, Icon: windows.Handle(icon)}
	nid.Size = uint32(unsafe.Sizeof(nid))
	tip, _ := windows.UTF16FromString("متشقلب - Ctrl + \\")
	copy(nid.Tip[:], tip)
	pNotifyIcon.Call(nimAdd, uintptr(unsafe.Pointer(&nid)))

	var m msg
	for {
		r, _, _ := pGetMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		pTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		pDispatchMessage.Call(uintptr(unsafe.Pointer(&m)))
	}
}
