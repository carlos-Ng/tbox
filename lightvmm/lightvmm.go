package lightvmm

import (
    "fmt"
    "tbox-vmm/hypervisor"
    "tbox-vmm/hypervisor/kvm"
    "tbox-vmm/common/config"
    "tbox-vmm/common/logger"
)

const (
    VMEMORY_TAG_RAM  = "ram"
    VMEMORY_TAG_PMEM = "pmem"
)

type VirtualDeviceIface interface {
    Attach(*LightVMM, int) error
    Detach(*LightVMM) error
}

type VirtualDeviceEntries struct {
    deviceIface     VirtualDeviceIface
    deviceEntry     func(conf *config.VdeviceConfig) (VirtualDeviceIface, error)
}

type VirtualDeviceMap map[string]VirtualDeviceEntries

type LightVMM struct {

    vmConfig            *config.VmmConfig
    osEntryPoint        hypervisor.Paddr

    hyperVm             hypervisor.VmInterface
    vcpus               []*Vcpu
    vmem                MemoryMap
    pioBus              *PortIoBus
    mmioBus             *MmIoBus

    log                 logger.Logger

    virtualDeviceTable  map[string]VirtualDeviceEntries
}

func NewHypervisor(name string) (hypervisor.VmInterface, error) {

    switch name {
    case "kvm":
        return kvm.NewVm()
    default:
        break
    }

    return kvm.NewVm()
}

func NewLightVMM(conf *config.VmmConfig) (*LightVMM, error) {

    vmem := make(MemoryMap)

    vm, err := NewHypervisor(conf.Hypervisor)
    if err != nil {
        return &LightVMM{}, err
    }

    ramStart := hypervisor.Paddr(0)

    err = vmem.Allocate(
            ramStart,
            int(conf.VMem.MemorySize),
            MemoryTypeRam)
    if err != nil {
        fmt.Println("vmem.Allocate error:", err.Error())
        vm.Dispose()
        return &LightVMM{}, err
    }

    pioBus := NewPortIoBus()
    mmioBus := NewMmIoBus()

    err = SetupInterruptController(vm)
    if err != nil {
        fmt.Println("setup interrupt controller error:", err.Error())
        vmem.Dispose()
        vm.Dispose()
        return &LightVMM{}, err
    }

    vcpus := make([]*Vcpu, 0)

    for i := uint(0); i < conf.VCpu.NumsVcpu; i++ {
        vcpu, err := NewVcpu(vm, i)
        if err != nil {
            fmt.Println("new vcpu error:", err.Error())
            vmem.Dispose()
            FreeVcpus(vcpus)
            vm.Dispose()
            return &LightVMM{}, err
        }
        vcpus = append(vcpus, vcpu)
    }

    err = vm.SetTSSAddress(hypervisor.Paddr(KVM_TSS_ADDRESS))
    if err != nil {
        fmt.Println("set kvm TSS error:", err.Error())
        vmem.Dispose()
        FreeVcpus(vcpus)
        vm.Dispose()
        return &LightVMM{}, err
    }

    if conf.DaxWindow != 0 {
        pmemStart := hypervisor.Paddr(DAX_WINDOW_BASE)
        err = vmem.Allocate(
                    pmemStart,
                    int(conf.DaxWindow),
                    MemoryTypePmem)
        if err != nil {
            fmt.Println("allocate pmem error:", err.Error())
            vmem.Dispose()
            FreeVcpus(vcpus)
            vm.Dispose()
            return &LightVMM{}, err
        }
    }

    err = vmem.Attach(vm)
    if err != nil {
        fmt.Println("vmem.Attach error:", err.Error())
        vmem.Dispose()
        FreeVcpus(vcpus)
        vm.Dispose()
        return &LightVMM{}, err
    }

    return &LightVMM {
            vmConfig: conf,
            hyperVm:  vm,
            vcpus:    vcpus,
            vmem:     vmem,
            pioBus:   pioBus,
            mmioBus:  mmioBus,
            }, nil
}

func FreeVcpus(vcpus []*Vcpu) {

    for _, vcpu := range vcpus {
        vcpu.Dispose()
    }
}

func SetupInterruptController(vm hypervisor.VmInterface) error {

    err := vm.CreateIrqChip()
    if err != nil {
        return err
    }

    return vm.CreatePit()
}

func (vm *LightVMM) LoadOSKernel() error {

    var err error

    // ignore segment and setup page table
    vm.vmem.FlatMemory()

    // load uncompress vmlinux to guest memory
    vm.osEntryPoint, err = LoadLinuxKernel(
                            vm.vmConfig.KernelPath,
                            &vm.vmem,
                            hypervisor.Paddr(HIMEM_START),
                            )
    if err != nil {
        vm.log.Error("load vmlinux error: %s", err.Error())
        return err
    }
    // setup kernel cmdline
    cmdline := vm.GetKernelCmdline()
    vm.log.Info("kernel cmdline: %s", cmdline)
    vm.vmem.Write(hypervisor.Paddr(CMDLINE_START), []byte(cmdline))

    // setup linux kernel boot parameter
    bootParams := vm.SetupBootParams()
    vm.vmem.Write(hypervisor.Paddr(ZERO_PAGE_START), bootParams)

    // setup mptable for SMP
    mptable := SetupMPTable(int(vm.vmConfig.VCpu.NumsVcpu))
    vm.vmem.Write(hypervisor.Paddr(MPTABLE_START), mptable)

    return nil
}

func (vm *LightVMM) Configure() {

    for _, vcpu := range vm.vcpus {
        vcpu.Config()
        vcpu.SetupBootRegister(vm.osEntryPoint)
        vcpu.Attach(vm)
    }

    //
    // set BSP entry
    //
    // vm.vcpus[0].SetupBootRegister(vm.osEntryPoint)
}

//
// per go runtine = vcpu
//

func (vm *LightVMM) Start() {

    vcpuError := make(chan error)

    for _, v := range vm.vcpus {
        go func(vcpu *Vcpu) {
            err := vcpu.VcpuRun()
            vcpuError <- err
        } (v)
    }

    for {
        select {
        case err := <-vcpuError:
            vm.log.Error("vcpu exit, error:", err.Error())
            return
        }
    }
}

func (vm *LightVMM) Dispose() {
    FreeVcpus(vm.vcpus)
    vm.vmem.Dispose()
    vm.hyperVm.Dispose()
}

func (vm *LightVMM) MapGpaRange(
        base hypervisor.Paddr,
        size uint64,
        addr []byte,
        log bool,
) error {

    return vm.hyperVm.MapUserMemory(
            base,
            size,
            addr,
            log,
            )
}

func (vm *LightVMM) SetupLogger(log logger.Logger) {
    vm.log = log
}

func (vm *LightVMM) VirtualDeviceTableInit() {

    vm.virtualDeviceTable = VirtualDeviceMap {
            "block": VirtualDeviceEntries{
                        deviceEntry: vm.NewVirtIoBlockDevice,
                     },
          "console": VirtualDeviceEntries {
                        deviceEntry: vm.NewSerial,
                     },
        "debugport": VirtualDeviceEntries {
                        deviceEntry: vm.NewSerial,
                     },
            "vsock": VirtualDeviceEntries {
                        deviceEntry: vm.NewVirtIoVsockDevice,
                     },
              "net": VirtualDeviceEntries {
                        deviceEntry: vm.NewVirtIoNetDevice,
                     },
               "fs": VirtualDeviceEntries {
                        deviceEntry: vm.NewVirtIoFsDevice,
                     },
              "rtc": VirtualDeviceEntries {
                        deviceEntry: vm.NewRtc,
                       },
               }
}

func (vm *LightVMM) GetBusType(busType string) int {

    switch busType {
    case "pio":
        return IoTypePIO
    case "mmio":
        return IoTypeMMIO
    }

    vm.log.Error("unknown bus type, use default value IoTypeMMIO")

    return IoTypeMMIO
}

func (vm *LightVMM) SetupVirtualDevice() error {

    for _, vdeviceConfig := range vm.vmConfig.VDevices {

        vdevice, ok := vm.virtualDeviceTable[vdeviceConfig.Name]
        if ok {
            iface, err := vdevice.deviceEntry(&vdeviceConfig)
            if err == nil {
                err = iface.Attach(vm, vm.GetBusType(vdeviceConfig.BusType))
                if err != nil {
                    vm.log.Error("attach virtual device error: %s", err.Error())
                    return err
                }
                vdevice.deviceIface = iface
                vm.virtualDeviceTable[vdeviceConfig.Name] = vdevice
            } else {
                vm.log.Error("setup virtual device error: %s", err.Error())
                return err
            }
        } else {
            vm.log.Error("not found device: %s", vdeviceConfig.Name)
        }
    }

    return nil
}

func (vm *LightVMM) DisposeVirtualDevice() {

    for _, vdevice := range vm.virtualDeviceTable {

        if vdevice.deviceIface == nil {
            continue
        }

        if vdevice.deviceIface.Detach != nil {
            err := vdevice.deviceIface.Detach(vm)
            if err != nil {
                vm.log.Error("detach virtual device error: %s", err.Error())
            }
        }
    }
}

