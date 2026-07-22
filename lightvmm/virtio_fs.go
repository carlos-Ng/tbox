package lightvmm

import (
    "syscall"
    "tbox-vmm/hypervisor"
    "tbox-vmm/tboxfs"
    "tbox-vmm/common/config"
)

const (
    VQUEUE_HIPRIO = 0
    VQUEUE_REQUEST = 1
)

const (
    VFS_LABEL string = "tboxfs"
)

const (
    NUMS_IO_QUEUE = 4
    VIRTIO_FS_SHMCAP_ID_CACHE = 0
)

type VirtIoFsDevice struct {

	*VirtIoDevice

    VirtioQueueTotal   uint32
    VirtioFsLabel      string
    DaxWindowStart     uint64
    DaxWindowSize      uint64
    DaxWindowAddr      []byte

    FsServer           *tboxfs.VirtiofsServer
}

func (device *VirtIoFsDevice) processHiPrio(vchannel *VirtioChannel) error {

    for buf := range vchannel.incoming {

        header := &Ram{buf.Map(0, 32)}
        length := int(header.Get32(0))

        data := make([]byte, length)

        device.Vm.log.Info("[processHiPrio] call FsServer, length: %x", length)
        buf.CopyOut(0, data)
        device.FsServer.ProcessFsHiprioRequest(data)
        device.Vm.log.Info("[processHiPrio] call FsServer complete")

        vchannel.outgoing <- buf
    }

    return nil
}

func (device *VirtIoFsDevice) processFsRequest(vchannel *VirtioChannel) error {

    for buf := range vchannel.incoming {

        header := &Ram{buf.Map(0, 56)}
        length := int(header.Get32(0))    // header offset 0 = in_header

        data := make([]byte, length)     // new buffer

        buf.CopyOut(0, data)
        response := device.FsServer.ProcessFsRequest(data)
        buf.CopyIn(length, response)
        device.FsServer.ResponseDone()

        vchannel.outgoing <- buf
    }

    return nil
}

func (device *VirtIoFsDevice) NewDaxWindow(vm *LightVMM) error {

    if vm.vmConfig.DaxWindow == 0 {

        device.DaxWindowStart = 0
        device.DaxWindowSize  = 0
        device.DaxWindowAddr  = []byte{}
        return nil
    }

    device.DaxWindowStart = DAX_WINDOW_BASE
    device.DaxWindowSize  = uint64(vm.vmConfig.DaxWindow << 20)

    shm := new(VirtIoShareMemoryRegion)
    shm.Base.Write(0, 8, device.DaxWindowStart)
    shm.Length.Write(0, 8, device.DaxWindowSize)

    var err error
    vm.log.Info("dax window size = (%x)\n", device.DaxWindowSize)

    memBlock, err := vm.vmem.Lookup(
                        hypervisor.Paddr(DAX_WINDOW_BASE),
                        int(vm.vmConfig.DaxWindow << 20))
    if err != nil {
        vm.log.Error("not found dax window map, error:", err.Error())
        return err
    }

    err = syscall.Mprotect(memBlock.Addr, syscall.PROT_NONE)
    if err != nil {
        vm.log.Error("syscall.Mprotect error:", err.Error())
        return err
    }

    device.DaxWindowAddr = memBlock.Addr

    vm.log.Info(
            "virtiofs install dax window: base: (0x%x) size: (%d) addr: (0x%x)\n",
            device.DaxWindowStart,
            device.DaxWindowSize,
            &device.DaxWindowAddr[0],
            )
    device.ShareMemoryRegions[VIRTIO_FS_SHMCAP_ID_CACHE] = shm

    return nil
}

func (device *VirtIoFsDevice) Attach(vm *LightVMM, busType int) error {

    err := device.NewDaxWindow(vm)
    if err != nil {
        vm.log.Error(
                "new dax window, size = (%d) failed, error: %s\n",
                vm.vmConfig.DaxWindow,
                err.Error(),
            )
        return err
    }

    device.FsServer = tboxfs.NewVirtiofsServer(
                                vm.vmConfig.MountPoint,
                                NUMS_IO_QUEUE,
                                device.DaxWindowAddr,
                            )

    device.Config.GrowTo(40)

    label := make([]byte, 36)
    copy(label, []byte(device.VirtioFsLabel))

    for i := 0; i < 36; i++ {
        device.Config.Set8(i, label[i])
    }

    device.Config.Set32(36, device.VirtioQueueTotal)

    vm.log.Info("mount point: %s ok", vm.vmConfig.MountPoint)

    go device.FsServer.Run()
    go device.processHiPrio(device.Channels[VQUEUE_HIPRIO])

    for i := uint(VQUEUE_REQUEST); i <= NUMS_IO_QUEUE; i++ {
        go device.processFsRequest(device.Channels[i])
    }

    return device.VirtIoDevice.Attach(vm, busType)
}


func (vm *LightVMM) NewVirtIoFsDevice(conf *config.VdeviceConfig) (VirtualDeviceIface, error) {

    virtioDevice, err := vm.NewVirtIoDevice(
                            conf.Name,
                            VirtioTypeFs,
                            hypervisor.Paddr(conf.Base),
                            conf.IrqNum,
                            256,
                            )
    if err != nil {
        return nil, err
    }

    virtioDevice.Channels[VQUEUE_HIPRIO] = virtioDevice.NewVirtioChannel(0, 256)

    for i := uint(VQUEUE_REQUEST); i <= NUMS_IO_QUEUE; i++ {
        virtioDevice.Channels[i] = virtioDevice.NewVirtioChannel(i, 1024)
    }

    virtioDevice.SetFeatures(VirtioFInOrder)

    return &VirtIoFsDevice{
                VirtIoDevice: virtioDevice,
                VirtioQueueTotal: NUMS_IO_QUEUE,
                VirtioFsLabel: VFS_LABEL,
        }, nil
}

