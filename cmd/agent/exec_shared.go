package main

import (
	"bytes"
	"os/exec"
)

// killAndReapAfterStart SIGKILLs the task's process group and reaps the
// leader. It is shared by the retained command task and other task runners.
func killAndReapAfterStart(cmd *exec.Cmd, pgid int) {
	killProcessGroupHard(cmd, pgid)
	if cmd != nil && cmd.Process != nil {
		_ = cmd.Wait()
	}
}

// truncatingBuffer keeps at most max bytes of command output while still
// accepting (and discarding) the remainder so the child never blocks on a
// full pipe. It is shared by the retained command task.
type truncatingBuffer struct {
	buf  bytes.Buffer
	max  int
	full bool
}

func (buffer *truncatingBuffer) Write(data []byte) (int, error) {
	if buffer.full {
		return len(data), nil
	}
	remaining := buffer.max - buffer.buf.Len()
	if remaining <= 0 {
		buffer.full = true
		return len(data), nil
	}
	if len(data) <= remaining {
		return buffer.buf.Write(data)
	}
	_, _ = buffer.buf.Write(data[:remaining])
	buffer.full = true
	return len(data), nil
}
