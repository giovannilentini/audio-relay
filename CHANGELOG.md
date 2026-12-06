# Changelog

All notable changes to audio-relay. Versions follow
[Semantic Versioning](https://semver.org/).

## [0.1.0] - 2026-12-06

First release. Stream your computer's audio over WiFi to any device with a
web browser.

### Added

- Streams what the computer plays to a browser over WebRTC (Opus), with a
  web page that has Listen and Stop buttons. Nothing to install on the
  receiving device; tested with an iPhone in Safari, including with the
  screen locked.
- Linux (PipeWire or PulseAudio): a temporary virtual output keeps the
  computer silent; the previous output is restored on exit.
- macOS 12+: records the BlackHole virtual device and makes it the default
  output while running; the previous output is restored on exit.
- Windows: records the current output with WASAPI loopback.
- QR code of the address in the terminal.
- Flags: `-addr`, `-source` (`system` or `tone`), `-keep-output`, `-device`,
  `-list-devices`, `-qr`, `-freq`, `-version`.
- Ready-to-run binaries for Linux (amd64), macOS (Intel) and Windows (amd64).
  The macOS and Windows binaries need no extra libraries.
