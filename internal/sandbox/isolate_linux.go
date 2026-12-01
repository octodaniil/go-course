//go:build linux

package sandbox

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

func (e *Executor) uid(slot int) int { return uidBase + slot }

// prepareIsolation отдаёт рабочий каталог запуска uid слота и закрывает его от остальных.
func (e *Executor) prepareIsolation(ws string, slot int) error {
	if !e.Isolate {
		return nil
	}
	uid := e.uid(slot)
	if err := filepath.Walk(ws, func(p string, _ os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		return os.Lchown(p, uid, uid)
	}); err != nil {
		return err
	}
	return os.Chmod(ws, 0o700)
}

func (e *Executor) applyIsolation(cmd *exec.Cmd, slot int) {
	attr := &syscall.SysProcAttr{Setpgid: true, Pdeathsig: syscall.SIGKILL}
	if e.Isolate {
		uid := uint32(e.uid(slot))
		attr.Credential = &syscall.Credential{Uid: uid, Gid: uid, Groups: []uint32{}, NoSetGroups: false}
	}
	cmd.SysProcAttr = attr
	cmd.Cancel = func() error {
		if cmd.Process != nil {
			_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		}
		return nil
	}
}

// killAll убивает все процессы uid слота (в том числе сбежавшие из группы через setsid).
func (e *Executor) killAll(slot int) {
	if !e.Isolate {
		return
	}
	want := strconv.Itoa(e.uid(slot))
	entries, _ := os.ReadDir("/proc")
	for _, ent := range entries {
		pid, err := strconv.Atoi(ent.Name())
		if err != nil {
			continue
		}
		b, err := os.ReadFile("/proc/" + ent.Name() + "/status")
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(b), "\n") {
			if strings.HasPrefix(line, "Uid:") {
				f := strings.Fields(line)
				if len(f) > 1 && f[1] == want {
					_ = syscall.Kill(pid, syscall.SIGKILL)
				}
				break
			}
		}
	}
}
