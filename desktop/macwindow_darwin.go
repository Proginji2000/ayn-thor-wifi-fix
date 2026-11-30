//go:build darwin

package main

/*
#cgo CFLAGS: -x objective-c -fobjc-arc
#cgo LDFLAGS: -framework Cocoa -framework WebKit
#include <stdlib.h>
int goCanQuit(void);
void runMacWindow(const char *url);
void stopMacWindow(void);
*/
import "C"

import "unsafe"

//export goCanQuit
func goCanQuit() C.int {
	if guiApp == nil {
		return 1
	}
	guiApp.mu.Lock()
	defer guiApp.mu.Unlock()
	if guiApp.busy || guiApp.depBusy || guiApp.watch != nil {
		return 0
	}
	return 1
}

func runNativeWindow(url string) {
	u := C.CString(url)
	defer C.free(unsafe.Pointer(u))
	C.runMacWindow(u)
}

func stopNativeWindow() {
	C.stopMacWindow()
}
