package main

import (
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const oldBoot = "11111111-1111-1111-1111-111111111111"
const newBoot = "22222222-2222-2222-2222-222222222222"
const thirdBoot = "33333333-3333-3333-3333-333333333333"

func TestRebootCountdown(t *testing.T) {
	now := time.Now()
	w := newWatch(result{bootBefore: oldBoot, serial: "TEST", State: "patch_reboot"}, now)
	cases := []struct {
		sec   int
		boot  string
		done  bool
		err   error
		phase string
		left  int
	}{{1, oldBoot, true, nil, "await_reboot", 0}, {2, "", false, errors.New("offline"), "await_usb", 0}, {10, newBoot, false, nil, "booting", 0}, {20, newBoot, true, nil, "settling", 120}, {21, newBoot, true, nil, "settling", 119}, {139, newBoot, true, nil, "settling", 1}, {140, newBoot, true, nil, "verifying", 0}}
	for _, c := range cases {
		at := now.Add(time.Duration(c.sec) * time.Second)
		if got := w.observe(at, c.boot, c.done, c.err); got != c.phase || w.view(at).Seconds != c.left {
			t.Fatalf("%d: %s %+v", c.sec, got, w.view(at))
		}
	}
}
func TestRepeatedRebootResetsCountdown(t *testing.T) {
	now := time.Now()
	w := newWatch(result{bootBefore: oldBoot}, now)
	w.observe(now, newBoot, true, nil)
	w.observe(now.Add(100*time.Second), thirdBoot, false, nil)
	at := now.Add(105 * time.Second)
	if w.observe(at, thirdBoot, true, nil) != "settling" || w.view(at).Seconds != 120 {
		t.Fatal("timer must reset for new boot")
	}
}
func TestRebootTimeout(t *testing.T) {
	now := time.Now()
	w := newWatch(result{bootBefore: oldBoot}, now)
	if w.observe(now.Add(rebootLimit), oldBoot, true, nil) != "timeout" {
		t.Fatal("missing timeout")
	}
}
func TestWatcherBlocksActionsAndExposesStatus(t *testing.T) {
	a := &app{host: "127.0.0.1:1234", token: "secret", watch: newWatch(result{bootBefore: oldBoot}, time.Now())}
	a.addEvent("checking", "")
	for _, action := range []string{"check", "patch", "remove"} {
		r := httptest.NewRequest("POST", "http://"+a.host+"/action", strings.NewReader(`{"Action":"`+action+`","Confirmed":true}`))
		r.Header.Set("X-Thor-Token", a.token)
		w := httptest.NewRecorder()
		a.handler(w, r)
		if w.Code != 409 {
			t.Fatal("action accepted during wait", action)
		}
	}
	r := httptest.NewRequest("GET", "http://"+a.host+"/status", nil)
	r.Header.Set("X-Thor-Token", a.token)
	w := httptest.NewRecorder()
	a.handler(w, r)
	var v struct {
		Watch  watchView
		Events []liveEvent
	}
	if json.Unmarshal(w.Body.Bytes(), &v) != nil || v.Watch.Phase != "await_reboot" || len(v.Events) != 1 {
		t.Fatal(w.Body.String())
	}
	if strings.Contains(w.Body.String(), oldBoot) {
		t.Fatal("boot id leaked")
	}
}
func TestEventBound(t *testing.T) {
	a := &app{}
	for i := 0; i < 510; i++ {
		a.addEvent("checking", "")
	}
	if len(a.events) != 500 {
		t.Fatal("unbounded log")
	}
}
