//go:build linux

package run

import (
	"fmt"
	"os"
	"os/exec"
	"syscall"

	"github.com/BBitQNull/mini-container/container/cgroup"
)

type Runner interface {
	Run(name string, arg ...string) error
}

type CmdRunner struct{}

func NewCmdRunner() Runner {
	return &CmdRunner{}
}

func (c *CmdRunner) Run(name string, arg ...string) error {

	rootfs := "/tmp/mini-container"
	upper := rootfs + "/upper"
	lower := rootfs + "/lower"
	work := rootfs + "/work"
	merged := rootfs + "/merged"
	cleanupDirs := []string{upper, work, merged}
	if err := func() error {
		for _, dir := range cleanupDirs {
			if err := os.MkdirAll(dir, 0755); err != nil {
				return fmt.Errorf("failed to recreate %s: %w", dir, err)
			}
		}
		return nil
	}(); err != nil {
		return err
	}
	defer func() {
		_ = syscall.Unmount("/proc", 0)
		_ = syscall.Unmount(merged, 0)
		for _, dir := range cleanupDirs {
			_ = os.RemoveAll(dir)
		}
	}()
	if err := syscall.Mount("", "/", "", syscall.MS_PRIVATE|syscall.MS_REC, ""); err != nil {
		return fmt.Errorf("set mount private failed: %w", err)
	}
	options := fmt.Sprintf("lowerdir=%s,upperdir=%s,workdir=%s", lower, upper, work)
	if err := syscall.Mount("overlay", merged, "overlay", 0, options); err != nil {
		return fmt.Errorf("mount overlay failed: %w", err)
	}
	cmd := exec.Command(name, arg...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS |
			syscall.CLONE_NEWIPC |
			syscall.CLONE_NEWPID |
			syscall.CLONE_NEWNS |
			syscall.CLONE_NEWUSER |
			syscall.CLONE_NEWNET,
		UidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      0,
				Size:        1,
			},
		},
		GidMappings: []syscall.SysProcIDMap{
			{
				ContainerID: 0,
				HostID:      0,
				Size:        1,
			},
		},
		Pdeathsig: syscall.SIGKILL,
	}
	cmd.Env = os.Environ()
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("run Start error: %w", err)
	}
	pid := cmd.Process.Pid
	m, err := cgroup.NewResourceLimit().Limit(pid)
	if err != nil {
		return fmt.Errorf("cgroup error: %w", err)
	}
	defer func() error {
		if err := m.Kill(); err != nil {
			return fmt.Errorf("cgroupManage kill error: %w", err)
		}
		if err := m.DeleteSystemd(); err != nil {
			return fmt.Errorf("cgroupManage delete error: %w", err)
		}
		return nil
	}()
	if err := cmd.Wait(); err != nil {
		return fmt.Errorf("run Wait error: %w", err)
	}
	return nil
}
