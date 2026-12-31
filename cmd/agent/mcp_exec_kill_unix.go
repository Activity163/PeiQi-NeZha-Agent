//go:build unix && !aix

package main

import (
	"os/exec"
	"syscall"
)

// killProcessGroupHard SIGKILLs the whole group via a pgid captured at Start
// time; looking it up via Getpgid(leader.Pid) at kill time races cmd.Wait
// reaping the leader and would leak still-running descendants. Shared by the
// retained command task and task lifecycle helpers.
//
// This only reaches processes still in the leader's process group. A child
// that calls setsid()/setpgid() detaches into a new session/group and survives
// this kill; containing such escapes would need cgroup v2 or PID-namespace
// confinement, which the agent does not set up.
func killProcessGroupHard(cmd *exec.Cmd, pgid int) {
	if pgid > 0 {
		_ = syscall.Kill(-pgid, syscall.SIGKILL)
		return
	}
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Process.Kill()
	}
}
