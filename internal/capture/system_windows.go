package capture

// OpenSystem records what the computer plays with WASAPI loopback.
// Windows has no built-in virtual output, so the speakers keep playing;
// to keep the computer silent, install a virtual cable, make it the default
// output and pass its recording side as Device.
func OpenSystem(o Options) (Source, func(), error) {
	var src *device
	var err error
	if o.Device != "" {
		src, err = openDevice(o.Device, false, o.SampleRate, o.Channels)
	} else {
		if !o.KeepOutput {
			o.Logf("Windows: the computer keeps playing on its own output too (see README to keep it silent).")
		}
		src, err = openDevice("", true, o.SampleRate, o.Channels)
	}
	if err != nil {
		return nil, nil, err
	}
	return src, func() { src.Close() }, nil
}
