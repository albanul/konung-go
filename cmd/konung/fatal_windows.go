//go:build windows

package main

import (
	"log"
	"os"
	"syscall"
	"unsafe"
)

// fatal shows err in a message box and ends the program: the game is built
// without a console window, so a log line would never be seen.
func fatal(err error) {
	log.Print(err)
	text, _ := syscall.UTF16PtrFromString(err.Error())
	title, _ := syscall.UTF16PtrFromString("Князь: Легенды лесной страны")
	// MB_OK | MB_ICONERROR
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0,
		uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(title)), 0x10)
	os.Exit(1)
}
