//go:build linux

package cgroup

import (
	"fmt"

	cgroup2 "github.com/containerd/cgroups/v3/cgroup2"
)

type Limiter interface {
	Limit(pid int) (*cgroup2.Manager, error)
}

type ResourceLimit struct{}

func NewResourceLimit() Limiter {
	return &ResourceLimit{}
}

func (r *ResourceLimit) Limit(pid int) (*cgroup2.Manager, error) {
	cpuWeight := uint64(200)
	memLimit := int64(1 << 26)
	cpuQuota := int64(10000)
	cpuPeriod := uint64(100000)
	maxPids := int64(20)
	memSwap := int64(0)
	memHigh := int64(1 << 25)
	resources := &cgroup2.Resources{
		CPU: &cgroup2.CPU{
			Weight: &cpuWeight,
			Max:    cgroup2.NewCPUMax(&cpuQuota, &cpuPeriod),
			Cpus:   "2",
		},
		Memory: &cgroup2.Memory{
			Max:  &memLimit,
			Swap: &memSwap,
			High: &memHigh,
		},
		Pids: &cgroup2.Pids{
			Max: maxPids,
		},
	}
	cgroupPath := "my-container.scope"
	m, err := cgroup2.NewSystemd("", cgroupPath, pid, resources)
	if err != nil {
		return nil, fmt.Errorf("cgroupsv2.NewSystemd error: %w", err)
	}
	return m, nil
}
