package capture

import (
	"encoding/binary"
	"fmt"
	"io"
	"os/exec"
	"strconv"
	"strings"

	"github.com/giovannilentini/audio-relay/internal/vsink"
)

// OpenSystem records what the computer plays. By default it creates a
// virtual output, makes it the default and records its monitor; the
// returned close function restores the previous output.
func OpenSystem(o Options) (Source, func(), error) {
	device := o.Device
	var sink *vsink.Sink
	switch {
	case device != "":
	case o.KeepOutput:
		device = "@DEFAULT_MONITOR@"
	default:
		var err error
		sink, err = vsink.Create("audio_relay", "audio-relay")
		if err != nil {
			return nil, nil, err
		}
		device = sink.Monitor()
		o.Logf(`Default output switched to "audio-relay"; it is restored on exit.`)
	}
	src, err := newPulse(device, o.SampleRate, o.Channels)
	if err != nil {
		if sink != nil {
			sink.Close()
		}
		return nil, nil, err
	}
	return src, func() {
		src.Close()
		if sink != nil {
			if err := sink.Close(); err != nil {
				o.Logf("%v", err)
			}
		}
	}, nil
}

// ListDevices returns the names of the sources parec can record.
func ListDevices() ([]string, error) {
	out, err := exec.Command("pactl", "list", "sources", "short").Output()
	if err != nil {
		return nil, fmt.Errorf("pactl list sources: %w", err)
	}
	var names []string
	for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		if f := strings.Fields(line); len(f) >= 2 {
			names = append(names, f[1])
		}
	}
	return names, nil
}

// pulse records from a PulseAudio/PipeWire source with parec.
// The sound card clock paces the reads.
type pulse struct {
	cmd *exec.Cmd
	out io.ReadCloser
	buf []byte
}

func newPulse(device string, sampleRate, channels int) (*pulse, error) {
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
	return &pulse{cmd: cmd, out: out}, nil
}

func (p *pulse) ReadFrame(pcm []int16) error {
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

func (p *pulse) Close() error {
	p.cmd.Process.Kill()
	p.cmd.Wait()
	return nil
}
