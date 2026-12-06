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
	"strings"
	"syscall"
	"time"

	"github.com/mdp/qrterminal/v3"
	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"gopkg.in/hraban/opus.v2"

	"github.com/giovannilentini/audio-relay/internal/capture"
	"github.com/giovannilentini/audio-relay/internal/vsink"
	"github.com/giovannilentini/audio-relay/internal/web"
)

const (
	sampleRate = 48000
	channels   = 2
	frameDur   = 20 * time.Millisecond
	frameSize  = sampleRate * int(frameDur/time.Millisecond) / 1000
)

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
	flag.Parse()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	src, cleanup, err := openSource(*source, *keepOutput, *freq)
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
	srv, err := web.NewServer(track)
	if err != nil {
		return err
	}
	httpSrv := &http.Server{Addr: *addr, Handler: srv.Handler()}

	errc := make(chan error, 2)
	go func() { errc <- stream(src, track) }()
	go func() { errc <- httpSrv.ListenAndServe() }()

	urls := lanURLs(*addr)
	fmt.Println("Open on the receiving device:")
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
func openSource(name string, keepOutput bool, freq float64) (capture.Source, func(), error) {
	switch name {
	case "tone":
		src := capture.NewTone(sampleRate, channels, freq, frameDur)
		return src, func() { src.Close() }, nil
	case "system":
		device := "@DEFAULT_MONITOR@"
		var sink *vsink.Sink
		if !keepOutput {
			var err error
			sink, err = vsink.Create("audio_relay", "audio-relay")
			if err != nil {
				return nil, nil, err
			}
			device = sink.Monitor()
			fmt.Println(`Default output switched to "audio-relay"; it is restored on exit.`)
		}
		src, err := capture.NewPulse(device, sampleRate, channels)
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
					log.Print(err)
				}
			}
		}, nil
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

// lanURLs returns the addresses other devices on the LAN can open.
func lanURLs(addr string) []string {
	port := portOf(addr)
	var urls []string
	ifaces, _ := net.Interfaces()
	for _, ifc := range ifaces {
		if ifc.Flags&net.FlagUp == 0 || ifc.Flags&net.FlagLoopback != 0 {
			continue
		}
		if strings.HasPrefix(ifc.Name, "docker") || strings.HasPrefix(ifc.Name, "virbr") ||
			strings.HasPrefix(ifc.Name, "veth") || strings.HasPrefix(ifc.Name, "br-") {
			continue
		}
		addrs, _ := ifc.Addrs()
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok && ipn.IP.To4() != nil {
				urls = append(urls, fmt.Sprintf("http://%s:%s", ipn.IP, port))
			}
		}
	}
	return urls
}
