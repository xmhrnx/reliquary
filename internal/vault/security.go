package vault

// Security is how the app is locked and how hard sharing is.
type Security struct {
	// Lock asks for the device's biometrics (or its passcode) to open
	// the app. Off leaves the app open to anyone holding the phone; the
	// contents stay encrypted on disk either way.
	Lock bool `json:"lock"`
	// LockOnLeave locks again whenever the app leaves the screen.
	LockOnLeave bool `json:"lockOnLeave"`
	// ShareInViewer puts a Share button on the viewer. Off keeps sharing
	// in Settings › Send out only.
	ShareInViewer bool `json:"shareInViewer"`
	// ShareNeedsAuth asks for the lock again before anything leaves the
	// app.
	ShareNeedsAuth bool `json:"shareNeedsAuth"`
}

// DefaultSecurity is locked down: lock on, share tucked away and
// guarded.
func DefaultSecurity() Security {
	return Security{Lock: true, LockOnLeave: true, ShareInViewer: false, ShareNeedsAuth: true}
}
