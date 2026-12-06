# audio-relay

Stream your computer's audio over the local network to any device with a web
browser: a phone, a tablet, another computer. Whatever headphones or speakers
are connected to that device play the sound.

Useful when Bluetooth headphones lose the connection to a computer that is too
far away: the audio travels over WiFi to a device near you, and that device
sends it to the headphones over Bluetooth.

**Status:** works on Linux (PipeWire or PulseAudio). Tested with an iPhone
in Safari, including with the screen locked.

## How it works

```
computer ──(capture audio)──► audio-relay ──(WebRTC over WiFi)──► browser on any device ──► headphones / speakers
```

- Creates a temporary virtual output and makes it the default, so the
  computer itself stays silent; captures what is played into it.
- Serves a web page on the local network; open it on the receiving device.
- Sends the audio with WebRTC (Opus codec), built for low delay.
- Nothing to install on the receiving device.

Written in Go.

## Requirements

- Linux with PipeWire (with `pipewire-pulse`) or PulseAudio, and `pactl` /
  `parec` (package `pulseaudio-utils`).
- Go 1.27+, a C compiler and the Opus library headers (`opus-devel` on
  Fedora, `libopus-dev` on Debian/Ubuntu).

## Build

```
go build -tags nolibopusfile -o bin/audio-relay ./cmd/audio-relay
```

## Use

```
./bin/audio-relay
```

It prints the address to open on the receiving device, for example
`http://192.168.1.66:8080`, and a QR code of it: scan it with the phone's
camera, or type the address in a browser. Then tap **Listen**, and the
computer's audio plays there. **Stop** ends the stream. Press Ctrl+C on the
computer to quit: the previous audio output is restored.

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `:8080` | HTTP listen address |
| `-source` | `system` | `system` streams what the computer plays; `tone` sends a test beep |
| `-keep-output` | off | keep playing on the current output too, instead of a silent virtual output |
| `-freq` | `660` | test beep frequency in Hz |
| `-qr` | `true` | print a QR code of the address; `-qr=false` to hide it |

### Firewall

The receiving device must reach TCP port 8080 (the page) and UDP ports
50000–50100 (the audio). On Fedora:

```
sudo firewall-cmd --add-port=8080/tcp --add-port=50000-50100/udp
```

Add `--permanent` and run `sudo firewall-cmd --reload` to keep it after a
reboot.

### Notes

- Delay is a few hundred milliseconds at most: fine for music and podcasts,
  not for lip-synced video.
- The audio is encrypted by WebRTC, but there is no login: anyone on the
  same network can open the page and listen. Use it on networks you trust.

## License

MIT, see [LICENSE](LICENSE).
