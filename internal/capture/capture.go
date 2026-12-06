// Package capture provides audio sources that deliver fixed-size PCM frames.
//
// OpenSystem and ListDevices have one implementation per operating system.
package capture

import (
	"time"

	"github.com/giovannilentini/audio-relay/internal/tone"
)

// Source fills interleaved 16-bit PCM frames at real-time pace.
type Source interface {
	ReadFrame(pcm []int16) error
	Close() error
}

// Options configure OpenSystem.
type Options struct {
	SampleRate int
	Channels   int
	// KeepOutput leaves the system output as it is, so the computer keeps
	// playing too, instead of routing audio to a silent virtual output.
	KeepOutput bool
	// Device, if set, records this input device as it is and changes nothing
	// else. Names come from ListDevices.
	Device string
	// Logf receives messages for the user.
	Logf func(format string, args ...any)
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
