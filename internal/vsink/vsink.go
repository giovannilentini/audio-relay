//go:build linux

// Package vsink creates a temporary virtual audio output with pactl and
// makes it the default, so applications play into it instead of the speakers.
package vsink

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"syscall"
)

// Sink is a virtual output that is the system default while it exists.
type Sink struct {
	Name        string
	module      string
	prevDefault string
}

// Create loads a null sink named prefix_<pid>, makes it the default output
// and returns it. Close restores the previous default. The pid keeps
// instances apart and lets a later run find sinks left by a crashed one.
func Create(prefix, description string) (*Sink, error) {
	if err := unloadStale(prefix); err != nil {
		return nil, err
	}
	name := fmt.Sprintf("%s_%d", prefix, os.Getpid())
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

// Close restores the previous default output, if this sink is still the
// default, and removes the sink.
func (s *Sink) Close() error {
	var errs []string
	cur, _ := pactl("get-default-sink")
	// If the previous default is gone (another instance that exited), the
	// sound server picks a fallback by itself once this sink is removed.
	if cur == s.Name && s.prevDefault != "" && s.prevDefault != s.Name && sinkExists(s.prevDefault) {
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

// unloadStale removes sinks named prefix_<pid> whose process has exited.
func unloadStale(prefix string) error {
	out, err := pactl("list", "modules", "short")
	if err != nil {
		return err
	}
	for _, line := range strings.Split(out, "\n") {
		f := strings.Fields(line)
		if len(f) < 3 || f[1] != "module-null-sink" {
			continue
		}
		for _, arg := range f[2:] {
			rest, ok := strings.CutPrefix(arg, "sink_name="+prefix+"_")
			if !ok {
				continue
			}
			pid, err := strconv.Atoi(rest)
			if err != nil || alive(pid) {
				continue
			}
			if _, err := pactl("unload-module", f[0]); err != nil {
				return err
			}
		}
	}
	return nil
}

func sinkExists(name string) bool {
	out, err := pactl("list", "sinks", "short")
	if err != nil {
		return false
	}
	for _, line := range strings.Split(out, "\n") {
		if f := strings.Fields(line); len(f) >= 2 && f[1] == name {
			return true
		}
	}
	return false
}

func alive(pid int) bool {
	err := syscall.Kill(pid, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

func pactl(args ...string) (string, error) {
	out, err := exec.Command("pactl", args...).CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("pactl %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(out)))
	}
	return strings.TrimSpace(string(out)), nil
}
