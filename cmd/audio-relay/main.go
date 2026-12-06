// Command audio-relay streams audio to any browser on the local network.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/mdp/qrterminal/v3"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"gopkg.in/hraban/opus.v2"

	"github.com/giovannilentini/audio-relay/internal/capture"
	"github.com/giovannilentini/audio-relay/internal/lan"
	"github.com/giovannilentini/audio-relay/internal/web"
)

const (
	sampleRate = 48000
	channels   = 2
	frameDur   = 20 * time.Millisecond
	frameSize  = sampleRate * int(frameDur/time.Millisecond) / 1000
)

// version is set at build time with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	source := flag.String("source", "system", `audio to stream: "system" (what the computer plays) or "tone" (test beep)`)
	keepOutput := flag.Bool("keep-output", false, "keep playing on the current output too, instead of a silent virtual output")
	freq := flag.Float64("freq", 660, "test tone frequency in Hz")
	showQR := flag.Bool("qr", true, "print a QR code of the address to scan with a phone")
	device := flag.String("device", "", "record this input device instead (names from -list-devices)")
	listDevices := flag.Bool("list-devices", false, "list input devices and exit")
	showVersion := flag.Bool("version", false, "print the version and exit")
	name := flag.String("name", "audio-relay", `announce the address as <name>.local on the network ("" to disable)`)
	bufferMs := flag.Int("buffer", 250, "playback buffer in ms that browsers keep, steadier but later sound when larger (0: browser default)")
	flag.Parse()

	if *bufferMs < 0 || *bufferMs > 4000 {
		return fmt.Errorf("-buffer must be between 0 and 4000 ms")
	}

	if *showVersion {
		fmt.Println("audio-relay", version)
		return nil
	}

	if *listDevices {
		names, err := capture.ListDevices()
		if err != nil {
			return err
		}
		for _, n := range names {
			fmt.Println(n)
		}
		return nil
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	src, cleanup, err := openSource(*source, capture.Options{
		SampleRate: sampleRate,
		Channels:   channels,
		KeepOutput: *keepOutput,
		Device:     *device,
		Logf:       func(f string, a ...any) { fmt.Printf(f+"\n", a...) },
	}, *freq)
	if err != nil {
		return err
	}
	defer cleanup()

	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: sampleRate, Channels: channels},
		"audio", "audio-relay",
	)
	if err != nil {
		return err
	}
	srv, err := web.NewServer(track, *bufferMs)
	if err != nil {
		return err
	}
	httpSrv := &http.Server{Addr: *addr, Handler: srv.Handler()}

	errc := make(chan error, 2)
	go func() { errc <- stream(src, track) }()
	go func() { errc <- httpSrv.ListenAndServe() }()

	port := portOf(*addr)
	ips := lan.IPv4s()
	var urls []string
	for _, ip := range ips {
		urls = append(urls, fmt.Sprintf("http://%s:%s", ip, port))
	}
	fmt.Println("Open on the receiving device:")
	if *name != "" && len(ips) > 0 {
		mdnsConn, err := lan.Announce(*name, ips[0])
		if err != nil {
			fmt.Printf("  (cannot announce %s.local: %v)\n", *name, err)
		} else {
			defer mdnsConn.Close()
			fmt.Printf("  http://%s.local:%s\n", *name, port)
		}
	}
	for _, u := range urls {
		fmt.Println("  " + u)
	}
	if *showQR && len(urls) > 0 {
		qrterminal.GenerateHalfBlock(urls[0], qrterminal.L, os.Stdout)
	}
	fmt.Printf("Firewall: allow TCP %s and UDP %d-%d\n", portOf(*addr), web.UDPPortMin, web.UDPPortMax)
	fmt.Println("Press Ctrl+C to stop.")

	select {
	case <-ctx.Done():
		fmt.Println("\nStopping.")
	case err = <-errc:
	}
	shutCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	httpSrv.Shutdown(shutCtx)
	if errors.Is(err, http.ErrServerClosed) {
		err = nil
	}
	return err
}

// openSource returns the chosen audio source and a function that undoes its setup.
func openSource(name string, opts capture.Options, freq float64) (capture.Source, func(), error) {
	switch name {
	case "tone":
		src := capture.NewTone(sampleRate, channels, freq, frameDur)
		return src, func() { src.Close() }, nil
	case "system":
		return capture.OpenSystem(opts)
	}
	return nil, nil, fmt.Errorf("unknown -source %q (want system or tone)", name)
}

// stream encodes frames from src with Opus and writes them to track.
func stream(src capture.Source, track *webrtc.TrackLocalStaticSample) error {
	enc, err := opus.NewEncoder(sampleRate, channels, opus.AppAudio)
	if err != nil {
		return fmt.Errorf("opus encoder: %w", err)
	}
	pcm := make([]int16, frameSize*channels)
	buf := make([]byte, 4000)
	for {
		if err := src.ReadFrame(pcm); err != nil {
			return err
		}
		n, err := enc.Encode(pcm, buf)
		if err != nil {
			return fmt.Errorf("opus encode: %w", err)
		}
		if err := track.WriteSample(media.Sample{Data: buf[:n], Duration: frameDur}); err != nil {
			return fmt.Errorf("write sample: %w", err)
		}
	}
}

func portOf(addr string) string {
	if _, port, err := net.SplitHostPort(addr); err == nil {
		return port
	}
	return "8080"
}
