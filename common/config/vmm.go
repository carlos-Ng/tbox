package config

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"tbox-vmm/common/logger"
)

type VcpuConfig struct {
	NumsVcpu uint `json:"nums_vcpu"`
}

type VmemConfig struct {
	MemorySize uint `json:"memory_size"`
}

type VdeviceConfig struct {
	Name    string `json:"name"`
	BusType string `json:"bus_type"`
	Base    uint32 `json:"base"`
	IrqNum  int    `json:"irq_num"`
	Option  string `json:"option"`
}

type VmmConfig struct {
	ContainerID    string           `json:"container_id"`
	Hypervisor     string           `json:"hypervisor"`
	VCpu           VcpuConfig       `json:"vcpu"`
	VMem           VmemConfig       `json:"vmem"`
	VDevices       []VdeviceConfig  `json:"vdevices"`
	DaxWindow      uint             `json:"dax_window"`
	RootfsPath     string           `json:"rootfs_path"`
	KernelPath     string           `json:"kernel_path"`
	KernelParams   string           `json:"kernel_params"`
	MACAddress     string           `json:"mac_address"`
	IPAddress      string           `json:"ip_address"`
	NetAdapterName string           `json:"net_adapter_name"`
	MountPoint     string           `json:"mount_point"`
	VsockPath      string           `json:"vsock_path"`
    VsockPort      uint32           `json:"vsock_port"`
	Vlog           logger.LogConfig `json:"log"`
}

const (
	VMM_CONFIG_PATH     string = "./conf/tbox-vmm.cfg"
	VMM_CONFIG_TEMPLATE string = "./conf/tbox-vmm-template.cfg"
)

func LoadVmmConfig(path string) (*VmmConfig, error) {

	if path == "" {
		path = VMM_CONFIG_PATH
	}
	data, err := ioutil.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var config VmmConfig

	err = json.Unmarshal(data, &config)
	if err != nil {
		return nil, err
	}

	return &config, nil
}

func (config *VmmConfig) PrintVmmConfig() {

	fmt.Println("hypervisor:           ", config.Hypervisor)
	fmt.Println("the number of vcpu:   ", config.VCpu.NumsVcpu)
	fmt.Println("memory size:          ", config.VMem.MemorySize)

	for _, vdevice := range config.VDevices {
		fmt.Println("setup device:         ", vdevice.Name)
	}

	fmt.Println("dax window:           ", config.DaxWindow)
	fmt.Println("rootfs path:          ", config.RootfsPath)
	fmt.Println("kernel path:          ", config.KernelPath)
	fmt.Println("kernel params:        ", config.KernelParams)
	fmt.Println("nic address:          ", config.MACAddress)
	fmt.Println("ip address:           ", config.IPAddress)
	fmt.Println("vfs mount point:      ", config.MountPoint)
	fmt.Println("vsock path:           ", config.VsockPath)
	fmt.Println("vsock port:           ", config.VsockPort)
	fmt.Println("network adapter name: ", config.NetAdapterName)

	fmt.Println("log path:             ", config.Vlog.Path)
	fmt.Println("log max size:         ", config.Vlog.MaxSize)
	fmt.Println("log max age:          ", config.Vlog.MaxAge)
	fmt.Println("log max backups day:  ", config.Vlog.MaxBackups)
	fmt.Println("log compress:         ", config.Vlog.Compress)
	fmt.Println("log level:            ", config.Vlog.LogLevel)
	fmt.Println("log subsystem:        ", config.Vlog.SubSystem)
}

func NewVmmConfigTemplate() {

	config := VmmConfig{

		ContainerID: "de9d1e98cdbc7ebffe725b31bea59fa4",

		Hypervisor: "kvm",

		VCpu: VcpuConfig{
			NumsVcpu: 1,
		},

		VMem: VmemConfig{
			MemorySize: 128,
		},

		VDevices: []VdeviceConfig{
			VdeviceConfig{
				Name:    "debugport",
				BusType: "pio",
				Base:    0x2f8,
				IrqNum:  3,
			},

			VdeviceConfig{
				Name:    "console",
				BusType: "pio",
				Base:    0x3f8,
				IrqNum:  4,
			},

			VdeviceConfig{
				Name:    "net",
				BusType: "mmio",
				Base:    0xd0001000,
				IrqNum:  6,
			},

			VdeviceConfig{
				Name:    "vsock",
				BusType: "mmio",
				Base:    0xd0002000,
				IrqNum:  7,
			},

			VdeviceConfig{
				Name:    "fs",
				BusType: "mmio",
				Base:    0xd0003000,
				IrqNum:  8,
			},

			VdeviceConfig{
				Name:    "block",
				BusType: "mmio",
				Base:    0xd0000000,
				IrqNum:  5,
				Option:  "root=/dev/vda rw",
			},

			VdeviceConfig{
				Name:    "rtc",
				BusType: "pio",
				Base:    0x70,
			},
		},

		DaxWindow:      128,
		RootfsPath:     "./data/rootfs.ext4",
		KernelPath:     "./data/vmlinux",
		KernelParams:   "",
		MACAddress:     "",
		NetAdapterName: "tap0",
		MountPoint:     "/",
		VsockPath:      "./data/tbox-vsock",
		VsockPort:      2021,
		Vlog: logger.LogConfig{
			Path:       "./log/tbox-vmm.log",
			MaxSize:    128,
			MaxAge:     30,
			MaxBackups: 7,
			Compress:   false,
			LogLevel:   "info",
			SubSystem:  "vmm",
		},
	}

	data, err := json.MarshalIndent(config, "", "    ")
	if err != nil {
		fmt.Println("json.Marshal error:", err.Error())
		return
	}

	err = ioutil.WriteFile(VMM_CONFIG_TEMPLATE, data, 0600)
	if err != nil {
		fmt.Println("ioutil.WriteFile error:", err.Error())
		return
	}

	fmt.Println("new Tbox-VMM configure template ok.")
}
