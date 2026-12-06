// Package vsink creates a temporary virtual audio output with pactl and
// makes it the default, so applications play into it instead of the speakers.
package vsink

import (
	"fmt"
	"os/exec"
	"strings"
)

// Sink is a virtual output that is the system default while it exists.
type Sink struct {
	Name        string
	module      string
	prevDefault string
}

// Create loads a null sink called name, makes it the default output and
// returns it. Close restores the previous default.
func Create(name, description string) (*Sink, error) {
	// A crashed earlier run may have left its sink loaded.
	if err := unloadByName(name); err != nil {
		return nil, err
	}
	prev, err := pactl("get-default-sink")
	if err != nil {
		return nil, err
	}
	module, err := pactl("load-module", "module-null-sink",
		"sink_name="+name,
		"sink_properties=device.description="+description,
	)
	if err != nil {
		return nil, err
	}
	s := &Sink{Name: name, module: module, prevDefault: prev}
	if _, err := pactl("set-default-sink", name); err != nil {
		s.Close()
		return nil, err
	}
	return s, nil
}

// Monitor is the capture device that carries what is played into the sink.
func (s *Sink) Monitor() string { return s.Name + ".monitor" }

// Close restores the previous default output and removes the sink.
func (s *Sink) Close() error {
	var errs []string
	if s.prevDefault != "" && s.prevDefault != s.Name {
		if _, err := pactl("set-default-sink", s.prevDefault); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if _, err := pactl("unload-module", s.module); err != nil {
		errs = append(errs, err.Error())
	}
	if len(errs) > 0 {
		return fmt.Errorf("remove virtual output: %s", strings.Join(errs, "; "))
	}
	return nil
}

func unloadByName(name string) error {
	out, err := pactl("list", "modules", "short")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) >= 3 && f[1] == "module-null-sink" && strings.Contains(line, "sink_name="+name) {
			if _, err := pactl("unload-module", f[0]); err != nil {
				return err
			}
		}
	}
	return nil
}

func pactl(args ...string) (string, error) {
	out, err := exec.Command("pactl", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("pactl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
