//
//  alert_run.h
//  Neru
//
//  Copyright © 2026 Neru. All rights reserved.
//

#ifndef ALERT_RUN_H
#define ALERT_RUN_H

#import <Cocoa/Cocoa.h>
#import <stdatomic.h>

/// Run alert modally, or return NSModalResponseAbort without showing it once
/// quitting has started. Every modal alert goes through here so quitting can
/// dismiss or refuse it. Main thread only.
NSModalResponse NeruRunAlert(NSAlert *alert);

/// Run an alert that asks for a permission, until the user clicks a button or
/// NeruPermissionGranted closes it. Main thread only.
/// @param inFront Float the alert until the user goes to another app. NO keeps
///        it behind System Settings.
/// @param granted The flag NeruPermissionGranted sets
NSModalResponse NeruRunPermissionAlert(NSAlert *alert, BOOL inFront, atomic_bool *granted);

/// Set granted and close the alert waiting for it, if one is open. Any thread.
void NeruPermissionGranted(atomic_bool *granted);

/// Dismiss an open modal alert and refuse later ones. Any thread. Runs on the
/// main run loop in the modal mode, since the main queue is blocked during an
/// alert.
void NeruRefuseAlerts(void);

#endif /* ALERT_RUN_H */
