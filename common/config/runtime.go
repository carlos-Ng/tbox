package config

import (
	"tbox-vmm/common/utils"
)

type RuntimeConfig struct {
	VmmPath string `json:"vmm_path"` // tbox-vmm的程序目录
}

const (
	RuntimeConfigPath = "/etc/tbox/runtime.json"
	RuncRootDir       = "/run/tbox/runc"
	HostVmDir         = "/run/tbox/vmm"
)

var (
	Runtime RuntimeConfig
)

func LoadRuntimeConfig() error {
	if e := utils.ReadJsonFile(RuntimeConfigPath, &Runtime); e != nil {
		return e
	}
	return nil
}
