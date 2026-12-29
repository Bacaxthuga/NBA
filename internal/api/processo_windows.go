package api

import (
	"os/exec"
	"syscall"
)

// ocultar impede que o console do Python apareça.
func ocultar(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
