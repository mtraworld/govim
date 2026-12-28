//go:build darwin

package darwin

/*
#include "screencapture.h"
*/
import "C"

// Return values of ShowScreenCapturePermissionAlert.
const (
	screenCaptureAlertGranted = 1
	screenCaptureAlertCancel  = 2
	screenCaptureAlertRestart = 3
)

// CheckScreenCapturePermissions checks if the application has screen recording permission.
func CheckScreenCapturePermissions() bool {
	return C.NeruCheckScreenCapturePermissions() != 0
}

// ShowScreenCapturePermissionAlert displays the macOS screen recording permission guidance.
// It closes by itself once Neru has the permission.
func ShowScreenCapturePermissionAlert() int {
	defer watchPermission(PermissionScreenRecording, func() { C.NeruScreenCaptureWasGranted() })()

	return int(C.NeruShowScreenCapturePermissionAlert())
}
