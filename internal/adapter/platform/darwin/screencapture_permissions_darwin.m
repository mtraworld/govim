//
//  screencapture_permissions_darwin.m
//  Neru
//
//  Copyright © 2026 Neru. All rights reserved.
//

#import "alert_run.h"
#import "permission_reset.h"
#import "screencapture.h"

#import <Cocoa/Cocoa.h>
#import <CoreGraphics/CoreGraphics.h>

#pragma mark - Permission Functions

/// Whether screen capture is granted.
/// @return 1 if permissions are granted, 0 otherwise
int NeruCheckScreenCapturePermissions(void) {
	@autoreleasepool {
		if (@available(macOS 10.15, *)) {
			return CGPreflightScreenCaptureAccess() ? 1 : 0;
		}
		return 1;
	}
}

/// Reset the TCC decision and ask again.
/// @return 1 if permissions are granted after the request, 0 otherwise
int NeruRequestScreenCapturePermissions(void) {
	@autoreleasepool {
		NeruResetPermissionDecision(@"ScreenCapture");

		if (@available(macOS 10.15, *)) {
			return CGRequestScreenCaptureAccess() ? 1 : 0;
		}
		return 1;
	}
}

#pragma mark - Alert Functions

// Set once a check finds the Screen Recording permission.
static atomic_bool gScreenCaptureGranted = false;

void NeruScreenCaptureWasGranted(void) { NeruPermissionGranted(&gScreenCaptureGranted); }

static int showScreenCapturePermissionAlertOnMainThread(void) {
	BOOL requested = NO;

	while (!atomic_load(&gScreenCaptureGranted) && NeruCheckScreenCapturePermissions() != 1) {
		NSAlert *alert = [[NSAlert alloc] init];
		alert.messageText = @"Screen Recording Permission Needed";
		alert.informativeText =
		    @"Neru needs Screen Recording permission to capture the screen for text recognition.\n\n"
		     "Click Request Permission, then turn on Neru in System Settings. Neru then restarts by itself, since "
		     "macOS applies this permission only to a new process.";
		alert.alertStyle = NSAlertStyleWarning;

		[alert addButtonWithTitle:@"Request Permission"];
		[alert addButtonWithTitle:@"Cancel"];

		NSModalResponse response = NeruRunPermissionAlert(alert, !requested, &gScreenCaptureGranted);

		if (response == NSAlertFirstButtonReturn) {
			NeruRequestScreenCapturePermissions();
			requested = YES;
		} else if (response == NSAlertSecondButtonReturn) {
			return 2;
		} else if (!atomic_load(&gScreenCaptureGranted)) {
			// Quitting aborts the alert, and showing it again would block the quit.
			return 2;
		}
	}

	return NeruCheckScreenCapturePermissions() == 1 ? 1 : 3;
}

/// Show the permission alert until permission is granted or the user cancels.
/// @return 1 if permission is granted, 2 if the user cancelled (exit mode), 3
///         if it's granted but only a new process has it.
int NeruShowScreenCapturePermissionAlert(void) {
	@autoreleasepool {
		__block int result = 0;

		if ([NSThread isMainThread]) {
			result = showScreenCapturePermissionAlertOnMainThread();
		} else {
			dispatch_sync(dispatch_get_main_queue(), ^{
				result = showScreenCapturePermissionAlertOnMainThread();
			});
		}

		return result;
	}
}
