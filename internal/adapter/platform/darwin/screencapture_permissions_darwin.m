//
//  screencapture_permissions_darwin.m
//  Neru
//
//  Copyright © 2026 Neru. All rights reserved.
//

#import "alert_run.h"
#import "nativelog.h"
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

static BOOL screenCaptureGranted(void) {
	return atomic_load(&gScreenCaptureGranted) || NeruCheckScreenCapturePermissions();
}

static void openScreenCaptureSettings(void) {
	NSURL *url = [NSURL URLWithString:@"x-apple.systempreferences:com.apple.preference.security?Privacy_ScreenCapture"];
	if (url == nil || ![[NSWorkspace sharedWorkspace] openURL:url])
		NeruLog(NeruLogLevelWarn, @"Failed to open the Screen Recording settings pane", nil);
}

static int showScreenCapturePermissionAlertOnMainThread(void) {
	// Reset a stale entry only once per process. Even after Cancel, a retry
	// could erase a new grant before the permission watcher sees it.
	static BOOL requested = NO;
	BOOL inFront = YES;

	while (!screenCaptureGranted()) {
		NSAlert *alert = [[NSAlert alloc] init];
		alert.messageText = @"Screen Recording Permission Needed";
		alert.informativeText =
		    @"Neru needs Screen Recording permission to capture the screen for text recognition.\n\n"
		     "Turn on Neru under Privacy & Security > Screen & System Audio Recording in System Settings. "
		     "Neru restarts by itself once you allow it.";
		alert.alertStyle = NSAlertStyleWarning;

		[alert addButtonWithTitle:requested ? @"Open System Settings" : @"Request Permission"];
		[alert addButtonWithTitle:@"Cancel"];

		NSModalResponse response = NeruRunPermissionAlert(alert, inFront, &gScreenCaptureGranted);

		if (response == NSAlertFirstButtonReturn) {
			if (!requested && !screenCaptureGranted()) {
				requested = YES;
				if (NeruRequestScreenCapturePermissions())
					break;
			}
			// macOS can leave the request pending without showing a prompt.
			if (!screenCaptureGranted())
				openScreenCaptureSettings();
			inFront = NO;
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
