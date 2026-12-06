# audio-relay

Stream your computer's audio over the local network to any device with a web
browser: a phone, a tablet, another computer. Whatever headphones or speakers
are connected to that device play the sound.

Useful when Bluetooth headphones lose the connection to a computer that is too
far away: the audio travels over WiFi to a device near you, and that device
sends it to the headphones over Bluetooth.

**Status:** early design, no working code yet.

## How it works

```
computer ──(capture audio)──► audio-relay ──(WebRTC over WiFi)──► browser on any device ──► headphones / speakers
```

- Captures the audio the computer is playing (PipeWire on Linux).
- Serves a web page on the local network; open it on the receiving device.
- Sends the audio with WebRTC (Opus codec), built for low delay.
- Nothing to install on the receiving device.

Written in Go.
