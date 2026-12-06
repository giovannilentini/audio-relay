# audio-relay

Stream your computer's audio over the local network to any device with a web
browser: a phone, a tablet, another computer. Whatever headphones or speakers
are connected to that device play the sound.

Useful when Bluetooth headphones lose the connection to a computer that is too
far away: the audio travels over WiFi to a device near you, and that device
sends it to the headphones over Bluetooth.

**Status:** v0.1.0. Tested on Linux (Fedora, PipeWire), Windows 11 and
macOS 15 (Intel), with an iPhone in Safari as the receiver, including with the
screen locked.

## How it works

```
computer ──(capture audio)──► audio-relay ──(WebRTC over WiFi)──► browser on any device ──► headphones / speakers
```

- Captures what the computer plays. On Linux and macOS it routes the audio
  to a virtual output first, so the computer itself stays silent.
- Serves a web page on the local network; open it on the receiving device.
- Sends the audio with WebRTC (Opus codec), built for low delay.
- Nothing to install on the receiving device.

Written in Go.

## Platforms

| | How audio is captured | Computer stays silent? |
|---|---|---|
| **Linux** | Creates a temporary virtual output with `pactl` and records it | Yes |
| **macOS** | Records the free [BlackHole](https://existential.audio/blackhole/) virtual device, which audio-relay makes the default output while it runs | Yes |
| **Windows** | WASAPI loopback of the current output | No, unless you use a virtual cable (see below) |

On every system the previous output is restored when audio-relay exits.

## Download

Ready-to-run binaries for Linux, macOS (Intel) and Windows are on the
[Releases page](https://github.com/giovannilentini/audio-relay/releases).
Unpack the archive and run `audio-relay` (`audio-relay.exe` on Windows) from
a terminal. Check the download against `SHA256SUMS.txt` if you like.

## Requirements

**Linux:** PipeWire (with `pipewire-pulse`) or PulseAudio, with `pactl` and
`parec` (package `pulseaudio-utils`).

**macOS:** 12 or newer, and BlackHole: the installer from
[existential.audio/blackhole](https://existential.audio/blackhole/) (or
`brew install blackhole-2ch`). The binary from GitHub Actions needs nothing
else.

**Windows:** nothing extra.

## Build

Needs Go 1.27+, a C compiler and the Opus library headers:

- Fedora: `sudo dnf install golang gcc opus-devel`
- Debian/Ubuntu: `sudo apt install golang gcc libopus-dev pkg-config`
- macOS: Xcode command line tools, Go, pkg-config and Opus (from Homebrew or
  MacPorts, or built from source as in `.github/workflows/ci.yml`)
- Windows: [MSYS2](https://www.msys2.org/) MINGW64 shell,
  `pacman -S mingw-w64-x86_64-go mingw-w64-x86_64-gcc mingw-w64-x86_64-opus mingw-w64-x86_64-pkgconf`

```
go build -tags nolibopusfile -o bin/audio-relay ./cmd/audio-relay
```

On Windows, add `-ldflags '-extldflags "-static"'` to get an `.exe` that runs
without MSYS2. Each push also builds Linux, macOS and Windows binaries in
GitHub Actions (see the workflow run's artifacts).

## Use

```
./bin/audio-relay
```

It prints the addresses to open on the receiving device, for example
`http://audio-relay.local:8080` and `http://192.168.1.66:8080`, and a QR
code of the second: scan it with the phone's
camera, or type the address in a browser. Then tap **Listen**, and the
computer's audio plays there. **Stop** ends the stream. Press Ctrl+C on the
computer to quit: the previous audio output is restored.

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `:8080` | HTTP listen address |
| `-source` | `system` | `system` streams what the computer plays; `tone` sends a test beep |
| `-keep-output` | off | keep playing on the current output too, instead of a silent virtual output (macOS: play into BlackHole yourself through a Multi-Output Device) |
| `-freq` | `660` | test beep frequency in Hz |
| `-qr` | `true` | print a QR code of the address; `-qr=false` to hide it |
| `-device` | | record this input device as it is, changing nothing else |
| `-list-devices` | | list input device names for `-device`, then exit |
| `-name` | `audio-relay` | announce the computer as `<name>.local` on the network; `""` to disable |
| `-buffer` | `250` | playback buffer in ms that browsers keep; larger is steadier but later (`0`: browser default) |
| `-version` | | print the version, then exit |

### Firewall

The receiving device must reach TCP port 8080 (the page), UDP ports
50000–50100 (the audio) and, for the `.local` name, UDP port 5353 (mDNS).

- **Fedora:** `sudo firewall-cmd --add-port=8080/tcp --add-port=50000-50100/udp --add-service=mdns`
  (add `--permanent` and run `sudo firewall-cmd --reload` to keep it after a
  reboot).
- **macOS / Windows:** allow audio-relay when the system asks on first run
  (on Windows, allow it on private networks).

### Silent computer on Windows

Install a virtual audio cable (for example VB-CABLE), make "CABLE Input" the
default output, then run:

```
audio-relay -device "CABLE Output"
```

### First run on macOS

A binary downloaded from GitHub is blocked by Gatekeeper. Remove the
quarantine flag once: `xattr -d com.apple.quarantine audio-relay`.

### Fixed address

audio-relay answers mDNS questions for `audio-relay.local` (change it with
`-name`), so the receiving device can bookmark `http://audio-relay.local:8080`
even when the computer's IP address changes. iPhone, iPad, macOS, Linux with
Avahi and Windows 10+ resolve `.local` names; some Android versions don't, so
the IP address is printed too. Run one audio-relay per name on a network.

### Playback buffer

Browsers keep a small buffer of audio to smooth out WiFi hiccups. Left to
themselves they resize it after every hiccup, by playing slightly faster or
slower, which you can hear. audio-relay asks every browser for a fixed
minimum buffer (`-buffer`, 250 ms by default). While the buffer fills, in
the first seconds after **Listen**, playback can still be slightly slower.
Browsers that don't support a buffer target play with their own default; the
page log says which applies.

Add these to the address on the receiving device to experiment:

- `?buffer=250` overrides the buffer for that device only.
- `?debug` shows live playback statistics: how much audio was stretched,
  squeezed or filled in, packets lost, jitter.

### Notes

- Delay is a few hundred milliseconds at most: fine for music and podcasts,
  not for lip-synced video.
- The audio is encrypted by WebRTC, but there is no login: anyone on the
  same network can open the page and listen. Use it on networks you trust.

## License

MIT, see [LICENSE](LICENSE).
