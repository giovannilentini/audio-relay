package capture

/*
#cgo LDFLAGS: -framework CoreAudio -framework CoreFoundation
#include <CoreAudio/CoreAudio.h>
#include <stdlib.h>
#include <string.h>

static AudioObjectPropertyAddress defaultOutputAddr = {
	kAudioHardwarePropertyDefaultOutputDevice,
	kAudioObjectPropertyScopeGlobal,
	kAudioObjectPropertyElementMain,
};

static AudioObjectID getDefaultOutput(void) {
	AudioObjectID id = kAudioObjectUnknown;
	UInt32 size = sizeof(id);
	AudioObjectGetPropertyData(kAudioObjectSystemObject, &defaultOutputAddr, 0, NULL, &size, &id);
	return id;
}

static int setDefaultOutput(AudioObjectID id) {
	return AudioObjectSetPropertyData(kAudioObjectSystemObject, &defaultOutputAddr, 0, NULL, sizeof(id), &id);
}

static int hasOutput(AudioObjectID id) {
	AudioObjectPropertyAddress a = {
		kAudioDevicePropertyStreams,
		kAudioObjectPropertyScopeOutput,
		kAudioObjectPropertyElementMain,
	};
	UInt32 size = 0;
	if (AudioObjectGetPropertyDataSize(id, &a, 0, NULL, &size) != noErr) return 0;
	return size > 0;
}

// findOutput returns the first output device whose name contains substr.
static AudioObjectID findOutput(const char *substr) {
	AudioObjectPropertyAddress a = {
		kAudioHardwarePropertyDevices,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain,
	};
	UInt32 size = 0;
	if (AudioObjectGetPropertyDataSize(kAudioObjectSystemObject, &a, 0, NULL, &size) != noErr) return kAudioObjectUnknown;
	UInt32 n = size / sizeof(AudioObjectID);
	AudioObjectID ids[n > 0 ? n : 1];
	if (AudioObjectGetPropertyData(kAudioObjectSystemObject, &a, 0, NULL, &size, ids) != noErr) return kAudioObjectUnknown;
	AudioObjectPropertyAddress na = {
		kAudioObjectPropertyName,
		kAudioObjectPropertyScopeGlobal,
		kAudioObjectPropertyElementMain,
	};
	for (UInt32 i = 0; i < n; i++) {
		CFStringRef name = NULL;
		UInt32 ns = sizeof(name);
		if (AudioObjectGetPropertyData(ids[i], &na, 0, NULL, &ns, &name) != noErr || name == NULL) continue;
		char buf[256];
		Boolean ok = CFStringGetCString(name, buf, sizeof(buf), kCFStringEncodingUTF8);
		CFRelease(name);
		if (ok && strstr(buf, substr) != NULL && hasOutput(ids[i])) return ids[i];
	}
	return kAudioObjectUnknown;
}
*/
import "C"

import (
	"errors"
	"unsafe"
)

const virtualDevice = "BlackHole"

// OpenSystem records what the computer plays through the BlackHole virtual
// device. By default it makes BlackHole the default output, so the Mac stays
// silent, and the returned close function restores the previous output.
// With KeepOutput nothing is switched: the user plays into BlackHole through
// a Multi-Output Device (speakers + BlackHole).
func OpenSystem(o Options) (Source, func(), error) {
	if o.Device != "" {
		src, err := openDevice(o.Device, false, o.SampleRate, o.Channels)
		if err != nil {
			return nil, nil, err
		}
		return src, func() { src.Close() }, nil
	}

	name := C.CString(virtualDevice)
	defer C.free(unsafe.Pointer(name))
	bh := C.findOutput(name)
	if bh == C.kAudioObjectUnknown {
		return nil, nil, errors.New("BlackHole not found: install it from https://existential.audio/blackhole/ (or `brew install blackhole-2ch`), then run again")
	}

	prev := C.AudioObjectID(C.kAudioObjectUnknown)
	if !o.KeepOutput {
		prev = C.getDefaultOutput()
		if prev != bh {
			if C.setDefaultOutput(bh) != 0 {
				return nil, nil, errors.New("cannot switch the default output to BlackHole")
			}
			o.Logf(`Default output switched to "BlackHole"; it is restored on exit.`)
		}
	}
	restore := func() {
		if prev != C.kAudioObjectUnknown && prev != bh {
			if C.setDefaultOutput(prev) != 0 {
				o.Logf("could not restore the previous output; pick it in System Settings > Sound")
			}
		}
	}

	src, err := openDevice(virtualDevice, false, o.SampleRate, o.Channels)
	if err != nil {
		restore()
		return nil, nil, err
	}
	return src, func() {
		src.Close()
		restore()
	}, nil
}
