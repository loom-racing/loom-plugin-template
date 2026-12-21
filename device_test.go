package main

import (
	"bytes"
	"testing"

	"github.com/loom-racing/loom/sdk"
	"github.com/loom-racing/loom/sdk/sdktest"
)

func start(t *testing.T, opts string) *sdktest.Host {
	t.Helper()
	m, err := newDevice(sdk.Decoder(opts))
	if err != nil {
		t.Fatal(err)
	}
	h := sdktest.NewHost("device")
	h.Start(t, m)
	return h
}

func sentWith(h *sdktest.Host, id uint32, data []byte) func() bool {
	return func() bool {
		for _, f := range h.Port("rig").Sent() {
			if f.ID == id && bytes.Equal(f.Data, data) {
				return true
			}
		}
		return false
	}
}

func TestKeepalive(t *testing.T) {
	h := start(t, `keepalive_period = "5ms"
keepalive_data = "AA 55"`)
	h.WaitFor(t, func() bool { return len(h.Port("rig").Sent()) >= 3 })
	h.WaitFor(t, sentWith(h, 0x7F0, []byte{0xAA, 0x55}))
}

func TestCommandToFrame(t *testing.T) {
	h := start(t, "")
	h.Inject(sdk.Signal{Name: "mydevice.command", Value: 0.5})
	h.WaitFor(t, sentWith(h, 0x7F1, []byte{128}))
	h.Inject(sdk.Signal{Name: "mydevice.command", Value: 7}) // clamped
	h.WaitFor(t, sentWith(h, 0x7F1, []byte{255}))
}

func TestStatusToSignal(t *testing.T) {
	h := start(t, "")
	h.WaitFor(t, h.Port("rig").Subscribed) // the module subscribes asynchronously
	h.Port("rig").Receive(sdk.Frame{ID: 0x123, Data: []byte{9}}, sdk.Frame{ID: 0x7F2, Data: []byte{42}})
	h.WaitFor(t, func() bool { v, ok := h.Value("mydevice.status"); return ok && v == 42 })
}

func TestOptionErrors(t *testing.T) {
	for _, opts := range []string{
		`keepalive_data = "zz"`,
		`keepalive_data = "010203040506070809"`,
		`keepalive_period = "fast"`,
		`command_id = 0x800`,
		`prot = "rig"`, // typo: unknown option
	} {
		if _, err := newDevice(sdk.Decoder(opts)); err == nil {
			t.Errorf("%q accepted", opts)
		}
	}
}
