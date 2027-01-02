// Package procattr sets how Windows starts a child process Neru spawns.
//
// The daemon has no console, so each child would flash a console window, long
// enough for a tiling window manager to tile it. cmd.exe also needs its command
// line unescaped.
package procattr
