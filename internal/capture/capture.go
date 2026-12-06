// Package capture provides audio sources that deliver fixed-size PCM frames.
package capture

import (
	"encoding/binary"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"time"

	"github.com/giovannilentini/audio-relay/internal/tone"
)

// Source fills interleaved 16-bit PCM frames at real-time pace.
type Source interface {
	ReadFrame(pcm []int16) error
	Close() error
}

// Tone is a test source: a beep every second.
type Tone struct {
	gen    *tone.Generator
	ticker *time.Ticker
}

// NewTone returns a beep source paced by a ticker of one frame duration.
func NewTone(sampleRate, channels int, freq float64, frameDur time.Duration) *Tone {
	return &Tone{
		gen:    tone.New(sampleRate, channels, freq, 0.2, 1.0),
		ticker: time.NewTicker(frameDur),
	}
}

func (t *Tone) ReadFrame(pcm []int16) error {
	<-t.ticker.C
	t.gen.Fill(pcm)
	return nil
}

func (t *Tone) Close() error {
	t.ticker.Stop()
	return nil
}

// Pulse records from a PulseAudio/PipeWire source with parec.
// The sound card clock paces the reads.
type Pulse struct {
	cmd *exec.Cmd
	out io.ReadCloser
	buf []byte
}

// NewPulse starts recording device (for example "mysink.monitor").
func NewPulse(device string, sampleRate, channels int) (*Pulse, error) {
	cmd := exec.Command("parec",
		"--device="+device,
		"--raw",
		"--format=s16le",
		"--rate="+strconv.Itoa(sampleRate),
		"--channels="+strconv.Itoa(channels),
		"--latency-msec=10",
	)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, fmt.Errorf("parec stdout: %w", err)
	}
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("start parec: %w", err)
	}
	return &Pulse{cmd: cmd, out: out}, nil
}

func (p *Pulse) ReadFrame(pcm []int16) error {
	n := len(pcm) * 2
	if cap(p.buf) < n {
		p.buf = make([]byte, n)
	}
	b := p.buf[:n]
	if _, err := io.ReadFull(p.out, b); err != nil {
		return fmt.Errorf("read parec: %w", err)
	}
	for i := range pcm {
		pcm[i] = int16(binary.LittleEndian.Uint16(b[2*i:]))
	}
	return nil
}

func (p *Pulse) Close() error {
	p.cmd.Process.Kill()
	p.cmd.Wait()
	return nil
}
