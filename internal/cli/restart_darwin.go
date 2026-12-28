//go:build darwin

package cli

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"

	"github.com/y3owk1n/neru/v2/internal/derrors"
)

// launchdAppPrefix starts the label launchd gives an app opened from Finder.
const launchdAppPrefix = "application."

// restartDaemon starts Neru again the way this process was started. It has to
// be a new process, since macOS shows no menu bar item for one that replaced
// itself. Call it once the daemon has ended and the instance lock is free.
func restartDaemon() error {
	restarted, err := restartThroughLaunchd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Restarting Neru directly, launchd failed: %v\n", err)
	}

	if restarted {
		return nil
	}

	return runNewDaemon()
}

// restartThroughLaunchd restarts the login job or app this process runs as. It
// reports false when it is neither, as when started from a terminal.
func restartThroughLaunchd() (bool, error) {
	listing, err := launchctlOutput("list")
	if err != nil {
		return false, err
	}

	label := launchdLabel(listing, os.Getpid())
	if label == "" {
		return false, nil
	}

	if !strings.HasPrefix(label, launchdAppPrefix) {
		// Ends this process too.
		err = launchctl("kickstart", "-k", serviceDomain()+"/"+label)

		return err == nil, err
	}

	binPath, err := getBinaryPath()
	if err != nil {
		return false, err
	}

	bundle, _, found := strings.Cut(binPath, "/Contents/MacOS/")
	if !found {
		return false, nil
	}

	args := append([]string{"-n", bundle, "--args"}, os.Args[1:]...)

	output, err := exec.CommandContext(context.Background(), "/usr/bin/open", args...).
		CombinedOutput()
	if err != nil {
		return false, derrors.Wrapf(err, derrors.CodeExecFailed, "open %s: %s",
			filepath.Base(bundle), strings.TrimSpace(string(output)))
	}

	return true, nil
}

// launchdLabel finds the job running pid in `launchctl list` output, which has
// a pid, last exit status and label per line. Empty when there is none.
func launchdLabel(listing string, pid int) string {
	want := strconv.Itoa(pid)

	for line := range strings.Lines(listing) {
		jobPID, rest, _ := strings.Cut(strings.TrimSpace(line), "\t")
		if jobPID != want {
			continue
		}

		_, label, _ := strings.Cut(rest, "\t")

		return label
	}

	return ""
}

// runNewDaemon runs a new daemon, passes signals on to it and waits for it, so
// a terminal keeps a job in front.
func runNewDaemon() error {
	path, err := os.Executable()
	if err != nil {
		return derrors.Wrap(err, derrors.CodeExecFailed, "failed to start neru again")
	}

	daemon := exec.CommandContext(context.Background(), path, os.Args[1:]...)
	daemon.Stdin, daemon.Stdout, daemon.Stderr = os.Stdin, os.Stdout, os.Stderr
	// Its own group, so each signal reaches it once, from here. A second Ctrl-C
	// or SIGTERM would force it to quit.
	daemon.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	// The new daemon inherits this. Outside the group in front, its log output
	// would stop it under `stty tostop`.
	signal.Ignore(syscall.SIGTTOU)

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, syscall.SIGINT, syscall.SIGTERM, syscall.SIGTSTP, syscall.SIGCONT)

	// Leave a hangup ignored under nohup.
	if !signal.Ignored(syscall.SIGHUP) {
		signal.Notify(signals, syscall.SIGHUP)
	}

	err = daemon.Start()
	if err != nil {
		return derrors.Wrap(err, derrors.CodeExecFailed, "failed to start neru again")
	}

	go func() {
		for sig := range signals {
			if sig != syscall.SIGTSTP {
				_ = daemon.Process.Signal(sig)

				continue
			}

			// Ctrl-Z stops both. SIGCONT is passed on once the shell resumes this one.
			_ = daemon.Process.Signal(syscall.SIGSTOP)
			_ = syscall.Kill(os.Getpid(), syscall.SIGSTOP)
		}
	}()

	err = daemon.Wait()
	if err != nil {
		return &silentError{err: err}
	}

	return nil
}
