package main

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/loom-racing/loom/sdk"
)

// options are the module's [module.options]. Every field needs a default
// in newDevice; unknown keys in config are rejected by the SDK.
type options struct {
	Port string `toml:"port"` // CAN port name from loom's [[can]] config

	// Many car modules sleep until they see a wake-up or keepalive frame.
	KeepaliveID     uint32 `toml:"keepalive_id"`     // 0 = none
	KeepaliveData   string `toml:"keepalive_data"`   // hex bytes, e.g. "0102"
	KeepalivePeriod string `toml:"keepalive_period"` // e.g. "100ms"

	// A bus signal (0..1) sent as the first byte (0..255) of a command frame.
	Command   string `toml:"command"`
	CommandID uint32 `toml:"command_id"`

	// A status frame whose first byte is published as a signal.
	StatusID     uint32 `toml:"status_id"`
	StatusSignal string `toml:"status_signal"`
}

type device struct {
	opts      options
	keepalive []byte
	period    time.Duration
}

func newDevice(decode sdk.DecodeFunc) (sdk.Module, error) {
	o := options{
		Port:            "rig",
		KeepaliveID:     0x7F0,
		KeepaliveData:   "01",
		KeepalivePeriod: "100ms",
		Command:         "mydevice.command",
		CommandID:       0x7F1,
		StatusID:        0x7F2,
		StatusSignal:    "mydevice.status",
	}
	if err := decode(&o); err != nil {
		return nil, err
	}
	d := &device{opts: o}
	var err error
	if d.keepalive, err = hex.DecodeString(strings.ReplaceAll(o.KeepaliveData, " ", "")); err != nil || len(d.keepalive) > 8 {
		return nil, fmt.Errorf("keepalive_data: want up to 8 hex bytes, got %q", o.KeepaliveData)
	}
	if d.period, err = time.ParseDuration(o.KeepalivePeriod); err != nil || d.period < time.Millisecond {
		return nil, fmt.Errorf("keepalive_period: want a duration >= 1ms, got %q", o.KeepalivePeriod)
	}
	for _, id := range []uint32{o.KeepaliveID, o.CommandID, o.StatusID} {
		if id > 0x7FF {
			return nil, errors.New("frame ids must be 11-bit (max 0x7FF)")
		}
	}
	return d, nil
}

// Run is called once per plugin process and runs until ctx is cancelled.
// Returning an error makes loom restart the module with backoff.
func (d *device) Run(ctx context.Context, h sdk.Host) error {
	port := h.CAN(d.opts.Port)
	if err := h.ServePage(d.page()); err != nil {
		h.Log().Warn("no page", "err", err) // e.g. an older loom; the device still works
	}

	commands, err := h.Subscribe(d.opts.Command)
	if err != nil {
		return err
	}
	defer commands.Close()

	var status <-chan []sdk.Frame
	if d.opts.StatusID != 0 {
		sub, err := port.Subscribe(sdk.FrameOptions{Filters: []sdk.Filter{sdk.ExactID(d.opts.StatusID)}})
		if err != nil {
			return err // e.g. no such CAN port in loom's config
		}
		defer sub.Close()
		status = sub.C
	}

	keepalive := time.NewTicker(d.period)
	defer keepalive.Stop()

	h.Log().Info("device ready", "port", d.opts.Port)
	for {
		select {
		case <-ctx.Done():
			return nil

		case <-keepalive.C:
			if d.opts.KeepaliveID == 0 {
				continue
			}
			// Send errors are normal while the adapter is unplugged; keep going.
			if err := port.Send(sdk.Frame{ID: d.opts.KeepaliveID, Data: d.keepalive}); err != nil {
				h.Log().Debug("keepalive not sent", "err", err)
			}

		case batch, ok := <-commands.C:
			if !ok {
				return nil
			}
			v := batch[len(batch)-1].Value // latest value wins
			b := byte(math.Round(math.Max(0, math.Min(1, v)) * 255))
			if err := port.Send(sdk.Frame{ID: d.opts.CommandID, Data: []byte{b}}); err != nil {
				h.Log().Debug("command not sent", "err", err)
			}

		case frames := <-status:
			for _, f := range frames {
				if len(f.Data) > 0 {
					h.Set(d.opts.StatusSignal, float64(f.Data[0]))
				}
			}
		}
	}
}
