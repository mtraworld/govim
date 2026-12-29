// Package compositorcli runs a Wayland compositor's CLI (`hyprctl`, `swaymsg`,
// `scrollmsg`, `niri msg`, `umbriel`) and decodes its JSON answer. Callers use
// it for the focused window's rectangle, its origin for AT-SPI offsets, and the
// pointer position. See ADR 0007.
//
// It keeps a failed query apart from a compositor that answered "nothing". No
// focused window, or a niri window with no on-screen position, is an answer
// and must not warn.
//
// Finding the focused window is shared. Each caller does its own arithmetic.
// Sway's window rectangle is `rect` while its hint origin is
// `rect` plus `window_rect`, and niri's origin is checked against the AT-SPI
// frame extents first. Umbriel has one rectangle for both.
package compositorcli
