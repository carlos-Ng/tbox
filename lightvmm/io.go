package lightvmm

import (
    "tbox-vmm/hypervisor"
)

type PioEvent struct {
    *hypervisor.ExitPio
}

type MmioEvent struct {
    *hypervisor.ExitMmio
}

type IoEvent interface {
    Size() uint
    GetData() uint64
    SetData(val uint64)
    IsWrite() bool
}

type IoRequest struct {
    event  IoEvent
    offset uint64
    result chan error
}

type IoQueue chan IoRequest

type IoHandler struct {
    device      Device
    base        hypervisor.Paddr
    operations  IoOperations
    queue       IoQueue
}

func (pio PioEvent) Size() uint {
        return pio.ExitPio.Size()
}

func (pio PioEvent) GetData() uint64 {
        return *pio.ExitPio.Data()
}

func (pio PioEvent) SetData(val uint64) {
        *pio.ExitPio.Data() = val
}

func (pio PioEvent) IsWrite() bool {
        return pio.ExitPio.IsOut()
}

func (mmio MmioEvent) Size() uint {
        return mmio.ExitMmio.Length()
}

func (mmio MmioEvent) GetData() uint64 {
        return *mmio.ExitMmio.Data()
}

func (mmio MmioEvent) SetData(val uint64) {
        *mmio.ExitMmio.Data() = val
}

func (mmio MmioEvent) IsWrite() bool {
        return mmio.ExitMmio.IsWrite()
}

func NewIoHandler(
        device Device,
        base hypervisor.Paddr,
        ops IoOperations,
) *IoHandler {

    io := IoHandler {
            device:     device,
            base:       base,
            operations: ops,
            queue:      make(IoQueue),
            }

    go io.Run()

    return &io
}

func (queue IoQueue) Submit(event IoEvent, offset uint64) error {

    // Send the request to the device.
    req := IoRequest{event, offset, make(chan error)}
    queue <- req

    // Pull the result when it's done.
    return <-req.result
}

func normalize(val uint64, size uint) uint64 {
    switch size {
    case 1:
        return val & 0xff
    case 2:
        return val & 0xffff
    case 4:
        return val & 0xffffffff
    }
    return val
}

func (io *IoHandler) Run() {

    for {
        // Pull first request.
        req := <-io.queue
        size := req.event.Size()

        // Note that we are running.
        // NOTE: This is a bit awkward. Theoretically,
        // we could actually be processing an exit from
        // a vcpu that is in the middle of an operation.
        // However, I chose to handle this case in hypervisor_run,
        // as we don't consider a VCPU to be paused until
        // it's event is completely processed. From the
        // device perspective -- nothing related to this
        // event has yet touched the device, so it's okay
        // to acquire it at this point and continue. If
        // this device is paused, then the VCPU will be
        // unpausable (therefore the normal practice will
        // be to pause all VCPUs, then pause all devices).
        io.device.Acquire()

        // Perform the operation.
        if req.event.IsWrite() {
            val := normalize(req.event.GetData(), size)
            err := io.operations.Write(req.offset, size, val)

            req.result <- err

        } else {
            val, err := io.operations.Read(req.offset, size)
            val = normalize(val, size)
            if err == nil {
                req.event.SetData(val)
            }

            req.result <- err
       }

        // We've finished, we could now pause.
        io.device.Release()
    }
}

func (io *IoHandler) GetBaseAddress() hypervisor.Paddr {
    return io.base
}
