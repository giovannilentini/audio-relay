// Package tone generates a repeating test beep as interleaved 16-bit PCM.
package tone

import "math"

// Generator produces a short beep once per period, silence in between.
type Generator struct {
	sampleRate int
	channels   int
	freq       float64
	beepLen    int
	periodLen  int
	pos        int
}

// New returns a generator of a freq Hz beep lasting beepSec, repeated every periodSec.
func New(sampleRate, channels int, freq, beepSec, periodSec float64) *Generator {
	return &Generator{
		sampleRate: sampleRate,
		channels:   channels,
		freq:       freq,
		beepLen:    int(beepSec * float64(sampleRate)),
		periodLen:  int(periodSec * float64(sampleRate)),
	}
}

// Fill writes len(pcm)/channels frames of audio into pcm.
func (g *Generator) Fill(pcm []int16) {
	const amplitude = 0.3 * math.MaxInt16
	fade := g.sampleRate / 100 // 10 ms ramps avoid clicks
	for i := 0; i < len(pcm)/g.channels; i++ {
		var v float64
		if g.pos < g.beepLen {
			env := 1.0
			if g.pos < fade {
				env = float64(g.pos) / float64(fade)
			} else if g.pos > g.beepLen-fade {
				env = float64(g.beepLen-g.pos) / float64(fade)
			}
			v = amplitude * env * math.Sin(2*math.Pi*g.freq*float64(g.pos)/float64(g.sampleRate))
		}
		for c := 0; c < g.channels; c++ {
			pcm[i*g.channels+c] = int16(v)
		}
		g.pos = (g.pos + 1) % g.periodLen
	}
}
