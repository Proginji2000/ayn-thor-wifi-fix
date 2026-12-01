package main

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net"
	"net/http"
	"os/exec"
	"syscall"
	"time"
	"unsafe"
)

func hide(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func startupError(e error) {
	msg, _ := syscall.UTF16PtrFromString("Impossible de créer les journaux dans le dossier du logiciel. Extrayez le programme dans un dossier accessible en écriture. Aucun autre emplacement ne sera utilisé.\n\n" + e.Error())
	title, _ := syscall.UTF16PtrFromString("AYN Thor Wi-Fi Fix")
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
}
func main() {
	var b [32]byte
	if _, e := rand.Read(b[:]); e != nil {
		return
	}
	a, e := newApp(hex.EncodeToString(b[:]))
	if e != nil {
		startupError(e)
		return
	}
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return
	}
	a.host = l.Addr().String()
	u := fmt.Sprintf("http://%s/?key=%s", l.Addr(), a.token)
	s := &http.Server{Handler: http.HandlerFunc(a.handler), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 15 * time.Second, MaxHeaderBytes: 16384}
	go s.Serve(l)
	c := exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", u)
	hide(c)
	if e = c.Run(); e != nil {
		return
	}
	<-a.quit
	time.Sleep(300 * time.Millisecond)
	s.Close()
}
