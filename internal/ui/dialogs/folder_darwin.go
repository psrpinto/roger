package dialogs

/*
#cgo CFLAGS: -x objective-c
#cgo LDFLAGS: -framework AppKit
#include <stdlib.h>
#include "folder_darwin.h"
*/
import "C"

import (
	"runtime/cgo"
	"unsafe"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver"
)

// chooseNative shows the system's folder panel as a sheet on w, and reports
// whether it could: Fyne's test windows have no native window.
func chooseNative(w fyne.Window, start, confirm string, chosen func(string)) bool {
	native, ok := w.(driver.NativeWindow)
	if !ok {
		return false
	}
	shown := false
	native.RunNative(func(ctx any) {
		mac, ok := ctx.(driver.MacWindowContext)
		if !ok || mac.NSWindow == 0 {
			return
		}
		cStart, cConfirm := C.CString(start), C.CString(confirm)
		defer C.free(unsafe.Pointer(cStart))
		defer C.free(unsafe.Pointer(cConfirm))
		h := cgo.NewHandle(chosen)
		// The window handle is the NSWindow's address, from Fyne.
		C.chooseFolder(*(*unsafe.Pointer)(unsafe.Pointer(&mac.NSWindow)), cStart, cConfirm, C.uintptr_t(h))
		shown = true
	})
	return shown
}

//export folderChosen
func folderChosen(handle C.uintptr_t, path *C.char) {
	h := cgo.Handle(handle)
	chosen := h.Value().(func(string))
	h.Delete()
	if path == nil {
		return
	}
	dir := C.GoString(path)
	// The panel calls back on the main thread, from the system's run loop:
	// fyne.Do runs it as the app's other updates are.
	fyne.Do(func() { chosen(dir) })
}
