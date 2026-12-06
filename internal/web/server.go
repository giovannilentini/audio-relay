// Package web serves the receiver page and handles WebRTC signaling.
package web

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"

	"github.com/pion/webrtc/v4"

	"github.com/giovannilentini/audio-relay/internal/lan"
)

//go:embed index.html
var indexHTML []byte

// Server answers browser offers with a peer connection carrying one shared audio track.
type Server struct {
	api      *webrtc.API
	track    webrtc.TrackLocal
	bufferMs int
}

// UDP port range used for media, so a firewall needs only these ports open.
const (
	UDPPortMin = 50000
	UDPPortMax = 50100
)

// NewServer returns a server that sends track to every connected browser.
// bufferMs is the playback buffer browsers are asked to keep (0: their default).
func NewServer(track webrtc.TrackLocal, bufferMs int) (*Server, error) {
	var se webrtc.SettingEngine
	if err := se.SetEphemeralUDPPortRange(UDPPortMin, UDPPortMax); err != nil {
		return nil, fmt.Errorf("udp port range: %w", err)
	}
	// Virtual interfaces (docker, libvirt) add candidates a phone can never reach.
	se.SetInterfaceFilter(lan.Reachable)
	return &Server{
		api:      webrtc.NewAPI(webrtc.WithSettingEngine(se)),
		track:    track,
		bufferMs: bufferMs,
	}, nil
}

// Handler returns the HTTP routes.
func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Write(indexHTML)
	})
	mux.HandleFunc("GET /config", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]int{"bufferMs": s.bufferMs})
	})
	mux.HandleFunc("POST /offer", s.handleOffer)
	return mux
}

func (s *Server) handleOffer(w http.ResponseWriter, r *http.Request) {
	var offer webrtc.SessionDescription
	if err := json.NewDecoder(r.Body).Decode(&offer); err != nil {
		http.Error(w, "bad offer", http.StatusBadRequest)
		return
	}
	answer, err := s.answer(offer, r.RemoteAddr)
	if err != nil {
		log.Printf("offer from %s: %v", r.RemoteAddr, err)
		http.Error(w, "cannot connect", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(answer)
}

func (s *Server) answer(offer webrtc.SessionDescription, peer string) (*webrtc.SessionDescription, error) {
	pc, err := s.api.NewPeerConnection(webrtc.Configuration{})
	if err != nil {
		return nil, fmt.Errorf("new peer connection: %w", err)
	}
	ok := false
	defer func() {
		if !ok {
			pc.Close()
		}
	}()

	sender, err := pc.AddTrack(s.track)
	if err != nil {
		return nil, fmt.Errorf("add track: %w", err)
	}
	// RTCP must be read for the interceptors to work.
	go func() {
		buf := make([]byte, 1500)
		for {
			if _, _, err := sender.Read(buf); err != nil {
				return
			}
		}
	}()

	pc.OnConnectionStateChange(func(st webrtc.PeerConnectionState) {
		log.Printf("%s: %s", peer, st)
		if st == webrtc.PeerConnectionStateFailed || st == webrtc.PeerConnectionStateClosed {
			pc.Close()
		}
	})

	if err := pc.SetRemoteDescription(offer); err != nil {
		return nil, fmt.Errorf("set remote description: %w", err)
	}
	ans, err := pc.CreateAnswer(nil)
	if err != nil {
		return nil, fmt.Errorf("create answer: %w", err)
	}
	gathered := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(ans); err != nil {
		return nil, fmt.Errorf("set local description: %w", err)
	}
	<-gathered
	ok = true
	return pc.LocalDescription(), nil
}
