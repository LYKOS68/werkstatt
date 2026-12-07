// Unit window
//
//	Task:         show
//	Input:        cockpit URL, data dir, icon bytes (.ico)
//	State:        WebView2 profile in data/webview
//	Effect:       own program window "LYKOS-OS" with wolf icon and dark title bar;
//	              blocks until the window is closed
//	Dependencies: WebView2 runtime (part of Windows 11), user32, dwmapi
//	Check:        double click opens a window without a browser; a second start focuses it
//
// Own file because it holds only Windows plumbing, nothing of the kernel.
package main

import (
	"encoding/binary"
	"errors"
	"log"
	"path/filepath"
	"syscall"
	"unsafe"

	webview2 "github.com/jchv/go-webview2"
	"golang.org/x/sys/windows"
)

const (
	windowTitle     = "LYKOS-OS"
	windowWidth     = 1440
	windowHeight    = 920
	webviewDirName  = "webview"
	swRestore       = 9
	dwmDarkMode     = 20
	wmSetIcon       = 0x0080
	iconSmall       = 0
	iconBig         = 1
	icoHeaderBytes  = 6
	icoEntryBytes   = 16
	icoVersion      = 0x00030000
	icoFullEdge     = 256
	createAsIcon    = 1
	noFlags         = 0
	defaultIconSize = 0
)

var (
	user32                    = windows.NewLazySystemDLL("user32.dll")
	procFindWindow            = user32.NewProc("FindWindowW")
	procShowWindow            = user32.NewProc("ShowWindow")
	procSetForegroundWindow   = user32.NewProc("SetForegroundWindow")
	procSendMessage           = user32.NewProc("SendMessageW")
	procCreateIconFromBytes   = user32.NewProc("CreateIconFromResourceEx")
	procDwmSetWindowAttribute = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmSetWindowAttribute")
	errNoWebView2             = errors.New("webview2 not available")
	errNoWindow               = errors.New("no LYKOS-OS window found")
)

func showWindow(url, dataDir string, icon []byte) error {
	view := webview2.NewWithOptions(webview2.WebViewOptions{
		DataPath:  filepath.Join(dataDir, webviewDirName),
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title: windowTitle, Width: windowWidth, Height: windowHeight, Center: true,
		},
	})
	if view == nil {
		return errNoWebView2
	}
	defer view.Destroy()
	handle := uintptr(view.Window())
	setWindowIcon(handle, icon)
	useDarkTitleBar(handle)
	view.Navigate(url)
	view.Run()
	return nil
}

func focusExistingWindow() error {
	title, err := syscall.UTF16PtrFromString(windowTitle)
	if err != nil {
		return err
	}
	handle, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(title)))
	if handle == 0 {
		return errNoWindow
	}
	procShowWindow.Call(handle, swRestore)
	procSetForegroundWindow.Call(handle)
	return nil
}

func useDarkTitleBar(handle uintptr) {
	enabled := int32(1)
	procDwmSetWindowAttribute.Call(handle, dwmDarkMode, uintptr(unsafe.Pointer(&enabled)), unsafe.Sizeof(enabled))
}

func setWindowIcon(handle uintptr, ico []byte) {
	image := largestIconImage(ico)
	if handle == 0 || len(image) == 0 {
		log.Printf("icon: no image")
		return
	}
	icon, _, _ := procCreateIconFromBytes.Call(uintptr(unsafe.Pointer(&image[0])), uintptr(len(image)), createAsIcon, icoVersion, defaultIconSize, defaultIconSize, noFlags)
	if icon == 0 {
		log.Printf("icon: not loadable")
		return
	}
	procSendMessage.Call(handle, wmSetIcon, iconSmall, icon)
	procSendMessage.Call(handle, wmSetIcon, iconBig, icon)
}

// largestIconImage returns the image with the largest area from an .ico file.
func largestIconImage(ico []byte) []byte {
	if len(ico) < icoHeaderBytes {
		return nil
	}
	count := int(binary.LittleEndian.Uint16(ico[4:6]))
	var best []byte
	bestArea := -1
	for i := range count {
		entry := icoHeaderBytes + i*icoEntryBytes
		if entry+icoEntryBytes > len(ico) {
			break
		}
		area := iconEdge(ico[entry]) * iconEdge(ico[entry+1])
		size := int(binary.LittleEndian.Uint32(ico[entry+8:]))
		offset := int(binary.LittleEndian.Uint32(ico[entry+12:]))
		if offset+size > len(ico) || area <= bestArea {
			continue
		}
		best, bestArea = ico[offset:offset+size], area
	}
	return best
}

// iconEdge reads an edge length; in .ico files 0 means 256 pixels.
func iconEdge(value byte) int {
	if value == 0 {
		return icoFullEdge
	}
	return int(value)
}
