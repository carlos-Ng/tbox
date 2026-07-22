package lightvmm

import (
    "tbox-vmm/hypervisor"
)

const (
    IoTypePIO       int = 0
    IoTypeMMIO      int = 1
)

type IoRegion struct {
    Base    hypervisor.Paddr
    Size    uint64
}

type IoOperations interface {
    Read(offset uint64, size uint) (uint64, error)
    Write(offset uint64, size uint, value uint64) error
}

type IoMap map[IoRegion]IoOperations

type IoBus struct {

    busType     int
    handle   map[IoRegion]*IoHandler
}

type PortIoBus struct {
    *IoBus
}

type MmIoBus struct {
    *IoBus
}

func (region *IoRegion) End() hypervisor.Paddr {
    return region.Base.After(region.Size)
}

func (region *IoRegion) Overlaps(start hypervisor.Paddr, size uint64) bool {
    return ((region.Base >= start && region.Base < start.After(size)) ||
            (region.End() > start && region.End() <= start.After(size)))
}

func (region *IoRegion) Contains(start hypervisor.Paddr, size uint64) bool {
    return region.Base <= start && region.End() >= start.After(size)
}

func NewPortIoBus() *PortIoBus {

    bus := IoBus {
                busType: IoTypePIO,
                handle: make(map[IoRegion]*IoHandler, 0),
            }
    return &PortIoBus{ &bus }
}

func NewMmIoBus() *MmIoBus {

    bus := IoBus {
                busType: IoTypeMMIO,
                handle: make(map[IoRegion]*IoHandler, 0),
            }
    return &MmIoBus { &bus }
}

func (bus *IoBus) Connect(device Device) {

    for region, ops := range device.Iomap {
        newRegion := IoRegion{region.Base + device.Base, region.Size}
        bus.handle[newRegion] = NewIoHandler(device, newRegion.Base, ops)
    }
}

func (bus *IoBus) Lookup(addr hypervisor.Paddr, size uint64) (*IoHandler, error) {

    for region, _ := range bus.handle {
        if region.Contains(addr, size) {
            return bus.handle[region], nil
        }
    }

    return &IoHandler{}, ErrNotFoundBusAddr
}

func (bus *PortIoBus) PortIo(ioevent *PioEvent) error {

    handle, err := bus.Lookup(ioevent.Port(), uint64(1))
    if err == nil {
        addr := ioevent.Port()
        offset := addr.OffsetFrom(handle.GetBaseAddress())

        return handle.queue.Submit(ioevent, offset)
    }

    return err
}

func (bus *MmIoBus) MmIo(ioevent *MmioEvent) error {
    handle, err := bus.Lookup(ioevent.Addr(), uint64(1))
    if err == nil {
        addr := ioevent.Addr()
        offset := addr.OffsetFrom(handle.GetBaseAddress())

        return handle.queue.Submit(ioevent, offset)
    }

    return err
}
