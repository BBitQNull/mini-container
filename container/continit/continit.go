//go:build linux

package continit

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"
)

type Initer interface {
	Init(hostname string, args ...string) error
}

type ContainerInit struct{}

func NewContainerInit() Initer {
	return &ContainerInit{}
}

func (i *ContainerInit) Init(hostname string, args ...string) error {
	merged := "/tmp/mini-container/merged"
	if err := syscall.Chroot(merged); err != nil {
		return fmt.Errorf("chroot failed: %w", err)
	}
	if err := os.Chdir("/"); err != nil {
		return fmt.Errorf("chdir failed: %w", err)
	}
	os.MkdirAll("/proc", 0755)
	if err := syscall.Mount("proc", "/proc", "proc", syscall.MS_NOEXEC|syscall.MS_NOSUID|syscall.MS_NODEV, ""); err != nil {
		return fmt.Errorf("mount /proc failed: %w", err)
	}

	if err := syscall.Sethostname([]byte(hostname)); err != nil {
		return fmt.Errorf("Sethostname: %w", err)
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("init Run error: %w", err)
	}
	return nil
}
