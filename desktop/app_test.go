package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestUSBStates(t *testing.T) {
	for _, x := range []struct{ in, want string }{{"List of devices attached\n", "usb_missing"}, {"List of devices attached\nabc device\n", "connected"}, {"abc unauthorized\n", "unauthorized"}, {"abc offline\n", "offline"}, {"abc device\ndef device\n", "multiple"}} {
		if got := usbState(x.in); got != x.want {
			t.Fatalf("%q: %s != %s", x.in, got, x.want)
		}
	}
}
func TestUSBSelectionIgnoresEmulators(t *testing.T) {
	state, serial := usbSelection("List of devices attached\nemulator-5554 offline\nR58M1234 device\n")
	if state != "connected" || serial != "R58M1234" {
		t.Fatalf("got %q %q", state, serial)
	}
	if state, serial = usbSelection("List of devices attached\nemulator-5554 device\n"); state != "usb_missing" || serial != "" {
		t.Fatalf("emulator counted: %q %q", state, serial)
	}
	if state, _ = usbSelection("List of devices attached\nemulator-5554 device\nR58M1234 device\nR58M5678 device\n"); state != "multiple" {
		t.Fatalf("multiple physical: %q", state)
	}
}
func TestLocalAccess(t *testing.T) {
	a := &app{host: "127.0.0.1:12345", token: "testsecret", quit: make(chan struct{}), last: result{State: "initial"}}
	for _, x := range []struct {
		method, path, host, token, body string
		want                            int
	}{{"GET", "/?key=testsecret", a.host, "", "", 200}, {"GET", "/status", a.host, "", "", 403}, {"GET", "/status", "evil.example", "testsecret", "", 403}, {"GET", "/status", a.host, "testsecret", "", 200}, {"POST", "/action", a.host, "testsecret", `{"Action":"patch","Confirmed":false}`, 400}, {"POST", "/action", a.host, "testsecret", `{"Action":"arbitrary","Confirmed":true}`, 400}, {"POST", "/exit", a.host, "testsecret", `{}`, 200}} {
		r := httptest.NewRequest(x.method, "http://"+x.host+x.path, strings.NewReader(x.body))
		r.Header.Set("X-Thor-Token", x.token)
		w := httptest.NewRecorder()
		a.handler(w, r)
		if w.Code != x.want {
			t.Fatalf("%s %s: %d expected %d", x.method, x.path, w.Code, x.want)
		}
		if x.path == "/?key=testsecret" && (!strings.Contains(w.Body.String(), "testsecret") || strings.Contains(w.Body.String(), "__TOKEN__")) {
			t.Fatal("token substitution")
		}
	}
	select {
	case <-a.quit:
	default:
		t.Fatal("exit not signalled")
	}
}
func TestBusyAndHalted(t *testing.T) {
	a := &app{host: "127.0.0.1:12345", token: "testsecret", busy: true, quit: make(chan struct{})}
	for _, p := range []string{"/action", "/exit"} {
		r := httptest.NewRequest(http.MethodPost, "http://"+a.host+p, strings.NewReader(`{"Action":"check"}`))
		r.Header.Set("X-Thor-Token", a.token)
		w := httptest.NewRecorder()
		a.handler(w, r)
		if w.Code != 409 {
			t.Fatalf("busy: %d", w.Code)
		}
	}
	a.busy = false
	a.halted = true
	r := httptest.NewRequest(http.MethodPost, "http://"+a.host+"/action", strings.NewReader(`{"Action":"check"}`))
	r.Header.Set("X-Thor-Token", a.token)
	w := httptest.NewRecorder()
	a.handler(w, r)
	if w.Code != 409 {
		t.Fatal("halted action accepted")
	}
}
