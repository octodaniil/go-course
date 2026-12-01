//go:build !linux

package sandbox

import "os/exec"

// На не-Linux системах (локальный режим на Windows/macOS) изоляции по uid нет:
// код выполняется от имени текущего пользователя на его же компьютере.

func (e *Executor) prepareIsolation(ws string, slot int) error { return nil }

func (e *Executor) applyIsolation(cmd *exec.Cmd, slot int) {}

func (e *Executor) killAll(slot int) {}
