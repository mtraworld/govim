//
//  alert_run_darwin.m
//  Neru
//
//  Copyright © 2026 Neru. All rights reserved.
//

#import "alert_run.h"

#import <QuartzCore/QuartzCore.h>

#pragma mark - Closing Alerts

/// Run block on the main run loop in the modal mode too, since the main queue
/// is blocked during an alert.
static void performDuringAlert(void (^block)(void)) {
	CFRunLoopRef mainLoop = CFRunLoopGetMain();
	CFRunLoopPerformBlock(mainLoop, (__bridge CFArrayRef) @[ NSModalPanelRunLoopMode, NSDefaultRunLoopMode ], block);
	CFRunLoopWakeUp(mainLoop);
}

/// Close the open modal alert, if any. Main thread only.
static void abortAlert(void) {
	if (![NSApp modalWindow])
		return;

	[NSApp abortModal];

	// The modal loop acts on the abort after its next event.
	NSEvent *event = [NSEvent otherEventWithType:NSEventTypeApplicationDefined
	                                    location:NSZeroPoint
	                               modifierFlags:0
	                                   timestamp:0
	                                windowNumber:0
	                                     context:nil
	                                     subtype:0
	                                       data1:0
	                                       data2:0];
	if (event)
		[NSApp postEvent:event atStart:YES];
}

#pragma mark - Refusing Alerts

// Set once quitting has begun. Read on the main thread, written from any thread.
static atomic_bool gAlertsRefused = false;

NSModalResponse NeruRunAlert(NSAlert *alert) {
	if (atomic_load(&gAlertsRefused)) {
		[[alert window] orderOut:nil];
		return NSModalResponseAbort;
	}

	return [alert runModal];
}

void NeruRefuseAlerts(void) {
	atomic_store(&gAlertsRefused, true);
	performDuringAlert(^{
		abortAlert();
	});
}

#pragma mark - Permission Alerts

// How long a modal takes to raise its window above other apps.
static const NSTimeInterval kModalRaiseDelay = 0.3;

// The flag the open permission alert waits for, or NULL. Main thread only.
static atomic_bool *gAwaitedGrant = NULL;

NSModalResponse NeruRunPermissionAlert(NSAlert *alert, BOOL inFront, atomic_bool *granted) {
	NSWindow *window = [alert window];

	[NSApp setActivationPolicy:NSApplicationActivationPolicyRegular];
	[window center];

	if (inFront) {
		[window setLevel:NSFloatingWindowLevel];
		[window makeKeyAndOrderFront:nil];
		[NSApp activateIgnoringOtherApps:YES];
	} else {
		// The modal raises the window, so lower it after that.
		NSTimer *lower = [NSTimer timerWithTimeInterval:kModalRaiseDelay
		                                        repeats:NO
		                                          block:^(NSTimer *timer) {
			                                          [window setLevel:NSNormalWindowLevel];
		                                          }];
		[[NSRunLoop currentRunLoop] addTimer:lower forMode:NSModalPanelRunLoopMode];
	}

	id resigned = [[NSNotificationCenter defaultCenter] addObserverForName:NSApplicationDidResignActiveNotification
	                                                                object:nil
	                                                                 queue:nil
	                                                            usingBlock:^(NSNotification *note) {
		                                                            [window setLevel:NSNormalWindowLevel];
	                                                            }];

	gAwaitedGrant = granted;
	NSModalResponse response = NeruRunAlert(alert);
	gAwaitedGrant = NULL;

	[[NSNotificationCenter defaultCenter] removeObserver:resigned];
	[window orderOut:nil];
	// The caller may block this thread next, which would leave it on screen.
	[CATransaction flush];
	[NSApp setActivationPolicy:NSApplicationActivationPolicyAccessory];

	return response;
}

void NeruPermissionGranted(atomic_bool *granted) {
	atomic_store(granted, true);
	performDuringAlert(^{
		if (gAwaitedGrant == granted)
			abortAlert();
	});
}
