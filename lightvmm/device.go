package lightvmm

import (
    "sync"
    "tbox-vmm/hypervisor"
)

type Device struct {

    Name            string
    Type            uint64
    Base            hypervisor.Paddr
    Iomap           IoMap
    IrqNum          int
    deviceLock      sync.Mutex

    GuestMemory     func(hypervisor.Paddr) ([]byte, error)
    mmap            func(hypervisor.Paddr, int) ([]byte, error)
}

func (device *Device) Acquire() {
    device.deviceLock.Lock()
}

func (device *Device) Release() {
    device.deviceLock.Unlock()
}

func (device *Device) Attach(vm *LightVMM, busType int) error {

    switch busType {

    case IoTypePIO:
         vm.pioBus.Connect(*device)

    case IoTypeMMIO:
         vm.mmioBus.Connect(*device)

    default:
         return ErrUnknownBusType
    }

    device.GuestMemory = func(paddr hypervisor.Paddr) ([]byte, error) {
        return vm.vmem.MmapNoLimit(paddr)
    }

    device.mmap = func(paddr hypervisor.Paddr, length int) ([]byte, error) {
        return vm.vmem.Mmap(paddr, length)
    }

    return nil
}

func (device *Device) Detach(vm *LightVMM) error {
    return nil
}
