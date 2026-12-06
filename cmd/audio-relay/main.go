// Command audio-relay streams audio to any browser on the local network.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/pion/webrtc/v4"
	"github.com/pion/webrtc/v4/pkg/media"
	"gopkg.in/hraban/opus.v2"

	"github.com/giovannilentini/audio-relay/internal/tone"
	"github.com/giovannilentini/audio-relay/internal/web"
)

const (
	sampleRate = 48000
	channels   = 2
	frameDur   = 20 * time.Millisecond
	frameSize  = sampleRate * int(frameDur/time.Millisecond) / 1000
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP listen address")
	freq := flag.Float64("freq", 660, "test tone frequency in Hz")
	flag.Parse()

	track, err := webrtc.NewTrackLocalStaticSample(
		webrtc.RTPCodecCapability{MimeType: webrtc.MimeTypeOpus, ClockRate: sampleRate, Channels: channels},
		"audio", "audio-relay",
	)
	if err != nil {
		log.Fatal(err)
	}

	go func() {
		if err := streamTone(track, *freq); err != nil {
			log.Fatal(err)
		}
	}()

	srv, err := web.NewServer(track)
	if err != nil {
		log.Fatal(err)
	}
	printURLs(*addr)
	fmt.Printf("Firewall: allow TCP %s and UDP %d-%d\n", portOf(*addr), web.UDPPortMin, web.UDPPortMax)
	log.Fatal(http.ListenAndServe(*addr, srv.Handler()))
}

// streamTone encodes a beep every second and writes it to track in real time.
func streamTone(track *webrtc.TrackLocalStaticSample, freq float64) error {
	enc, err := opus.NewEncoder(sampleRate, channels, opus.AppAudio)
	if err != nil {
		return fmt.Errorf("opus encoder: %w", err)
	}
	gen := tone.New(sampleRate, channels, freq, 0.2, 1.0)
	pcm := make([]int16, frameSize*channels)
	buf := make([]byte, 4000)

	ticker := time.NewTicker(frameDur)
	defer ticker.Stop()
	for range ticker.C {
		gen.Fill(pcm)
		n, err := enc.Encode(pcm, buf)
		if err != nil {
			return fmt.Errorf("opus encode: %w", err)
		}
		if err := track.WriteSample(media.Sample{Data: buf[:n], Duration: frameDur}); err != nil {
			return fmt.Errorf("write sample: %w", err)
		}
	}
	return nil
}

func portOf(addr string) string {
	if _, port, err := net.SplitHostPort(addr); err == nil {
		return port
	}
	return "8080"
}

// printURLs lists the addresses other devices on the LAN can open.
func printURLs(addr string) {
	port := portOf(addr)
	ifaces, _ := net.Interfaces()
	fmt.Println("Open on the receiving device:")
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
				fmt.Printf("  http://%s:%s\n", ipn.IP, port)
			}
		}
	}
}
