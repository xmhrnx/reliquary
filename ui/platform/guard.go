package platform

import (
	"context"
	"errors"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/biometric"
)

// LockAvailable reports whether this device can lock the app: it has a
// biometric enrolled, or it's a phone, where the device passcode stands
// in for one.
func LockAvailable() bool {
	return biometric.Available() != biometric.None || giode.IsPlatform(giode.PlatformMobile)
}

// Authenticate shows the system's biometric prompt, with the device
// passcode as a fallback. It blocks: call it from a goroutine.
func Authenticate(ctx context.Context, app *giode.App, reason string) error {
	err := biometric.Authenticate(ctx, app, biometric.Options{Reason: reason, AllowPasscode: true})
	switch {
	case err == nil:
		return nil
	case errors.Is(err, biometric.ErrCanceled):
		return ErrCanceled
	case errors.Is(err, biometric.ErrNotEnrolled):
		return errors.New("set up a fingerprint, face or screen lock on this device first")
	case errors.Is(err, biometric.ErrLockout):
		return errors.New("too many tries. Unlock the device with its passcode, then try again")
	case errors.Is(err, biometric.ErrFailed):
		return errors.New("not recognised. Try again")
	case errors.Is(err, giode.ErrNotSupported):
		return errors.New("this device has no biometric lock the app can use")
	}
	return err
}

// ErrCanceled is returned when the user dismisses the prompt.
var ErrCanceled = errors.New("canceled")
