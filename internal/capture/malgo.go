//go:build windows || darwin

package capture

import (
	"encoding/binary"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/gen2brain/malgo"
)

// device records with miniaudio (WASAPI on Windows, Core Audio on macOS).
// The audio callback appends to a buffer that ReadFrame drains.
type device struct {
	ctx *malgo.AllocatedContext
	dev *malgo.Device

	mu     sync.Mutex
	cond   *sync.Cond
	buf    []byte
	max    int
	closed bool
}

// openDevice starts recording. With loopback it records the default output
// (Windows only); otherwise the input device whose name contains name, or the
// default input if name is empty.
func openDevice(name string, loopback bool, sampleRate, channels int) (*device, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("audio init: %w", err)
	}
	d := &device{ctx: ctx, max: sampleRate * channels * 2 / 2} // keep at most 500 ms
	d.cond = sync.NewCond(&d.mu)

	cfg := malgo.DefaultDeviceConfig(malgo.Capture)
	if loopback {
		cfg = malgo.DefaultDeviceConfig(malgo.Loopback)
	}
	cfg.Capture.Format = malgo.FormatS16
	cfg.Capture.Channels = uint32(channels)
	cfg.SampleRate = uint32(sampleRate)
	cfg.PeriodSizeInMilliseconds = 10
	if name != "" {
		info, err := findInput(ctx, name)
		if err != nil {
			d.free()
			return nil, err
		}
		cfg.Capture.DeviceID = info.ID.Pointer()
	}

	d.dev, err = malgo.InitDevice(ctx.Context, cfg, malgo.DeviceCallbacks{Data: d.onData})
	if err != nil {
		d.free()
		return nil, fmt.Errorf("open audio device: %w", err)
	}
	if err := d.dev.Start(); err != nil {
		d.Close()
		return nil, fmt.Errorf("start audio device: %w", err)
	}
	return d, nil
}

func (d *device) onData(_, in []byte, _ uint32) {
	d.mu.Lock()
	d.buf = append(d.buf, in...)
	if over := len(d.buf) - d.max; over > 0 {
		// The reader fell behind: drop the oldest audio to keep delay low.
		d.buf = d.buf[over:]
	}
	d.mu.Unlock()
	d.cond.Signal()
}

func (d *device) ReadFrame(pcm []int16) error {
	n := len(pcm) * 2
	d.mu.Lock()
	for len(d.buf) < n && !d.closed {
		d.cond.Wait()
	}
	if d.closed {
		d.mu.Unlock()
		return errors.New("audio device closed")
	}
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(d.buf[2*i:]))
	}
	d.buf = d.buf[n:]
	d.mu.Unlock()
	return nil
}

func (d *device) Close() error {
	d.mu.Lock()
	d.closed = true
	d.mu.Unlock()
	d.cond.Broadcast()
	if d.dev != nil {
		d.dev.Uninit()
	}
	d.free()
	return nil
}

func (d *device) free() {
	d.ctx.Uninit()
	d.ctx.Free()
}

func findInput(ctx *malgo.AllocatedContext, name string) (malgo.DeviceInfo, error) {
	infos, err := ctx.Devices(malgo.Capture)
	if err != nil {
		return malgo.DeviceInfo{}, fmt.Errorf("list audio devices: %w", err)
	}
	want := strings.ToLower(name)
	for _, info := range infos {
		if strings.Contains(strings.ToLower(info.Name()), want) {
			return info, nil
		}
	}
	return malgo.DeviceInfo{}, fmt.Errorf("no input device named %q (see -list-devices)", name)
}

// ListDevices returns the names of the input devices.
func ListDevices() ([]string, error) {
	ctx, err := malgo.InitContext(nil, malgo.ContextConfig{}, nil)
	if err != nil {
		return nil, fmt.Errorf("audio init: %w", err)
	}
	defer func() {
		ctx.Uninit()
		ctx.Free()
	}()
	infos, err := ctx.Devices(malgo.Capture)
	if err != nil {
		return nil, fmt.Errorf("list audio devices: %w", err)
	}
	names := make([]string, len(infos))
	for i, info := range infos {
		names[i] = info.Name()
	}
	return names, nil
}
