#ifndef SCREENCAPTURE_H
#define SCREENCAPTURE_H

int NeruCheckScreenCapturePermissions(void);
int NeruRequestScreenCapturePermissions(void);
int NeruShowScreenCapturePermissionAlert(void);

/// Close the permission alert because Neru has the permission. Any thread.
void NeruScreenCaptureWasGranted(void);

#endif /* SCREENCAPTURE_H */
