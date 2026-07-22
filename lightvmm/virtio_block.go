package lightvmm

import (
    "syscall"
    "tbox-vmm/hypervisor"
    "tbox-vmm/common/config"
)

const (
    VirtioBlkFlush    = 1 << 9
    VirtioBlkReadOnly = 1 << 5
)

//
// Commands.
//
const (
    VirtioBlockTIn       = 0
    VirtioBlockTOut      = 1
    VirtioBlockTFlush    = 4
    VirtioBlockTFlushOut = 5
    VirtioBlockTBarrier  = 0x80000000
)

//
// Status values.
const (
    VirtioBlockSOk          = 0
    VirtioBlockSIoErr       = 1
    VirtioBlockSUnsupported = 2
)


type VirtIoBlockDevice struct {

    *VirtIoDevice
    Fd          int
}

func (device *VirtIoBlockDevice) processRequests(
    vchannel *VirtioChannel) error {

    for buf := range vchannel.incoming {

        header := &Ram{buf.Map(0, 16)}

        // Legit?
        if header.Size() < 16 {
            vchannel.outgoing <- buf
            continue
        }

        // Request offset.
        sector := header.Get64(8)
        offset := int64(512 * sector)

        // What are we doing?
        cmd_type := header.Get32(0)
        // Our status byte.
        status := &Ram{buf.Map(buf.Length()-1, 1)}

        switch int(cmd_type) {
        case VirtioBlockTIn:
            _, err := buf.PRead(device.Fd, offset, 16, buf.Length()-17)
            if err != nil {
                device.Vm.log.Error(
                            "read err [%x,%x] -> %s\n",
                            offset,
                            int(offset)+buf.Length()-18,
                            err.Error())
                status.Set8(0, VirtioBlockSIoErr)
            } else {
/*                device.Vm.log.Info(
                    "read ok [%x,%x]\n",
                    offset,
                    int(offset)+buf.Length()-18)*/
                status.Set8(0, VirtioBlockSOk)
            }
            break

        case VirtioBlockTOut:
            _, err := buf.PWrite(device.Fd, offset, 16, buf.Length()-17)
            if err != nil {
                device.Vm.log.Error(
                    "write err [%x,%x] -> %s\n",
                    offset,
                    int(offset)+buf.Length()-18,
                    err.Error())
                status.Set8(0, VirtioBlockSIoErr)
            } else {
/*                device.Vm.log.Info(
                        "write ok [%x,%x]\n",
                        offset,
                        int(offset)+buf.Length()-18)*/
                status.Set8(0, VirtioBlockSOk)
            }
            break
        case VirtioBlockTFlush:
            err :=syscall.Fsync(device.Fd)
            if err != nil {
                status.Set8(0, VirtioBlockSIoErr)
            } else {
                status.Set8(0, VirtioBlockSOk)
            }
        default:
            device.Vm.log.Error("unknown command '%d'?", cmd_type)
            status.Set8(0, VirtioBlockSUnsupported)
            break
        }

        // Done.
        vchannel.outgoing <- buf
    }

    return nil
}


func (vm *LightVMM) NewVirtIoBlockDevice(conf *config.VdeviceConfig) (VirtualDeviceIface, error) {

    virtioDevice, err := vm.NewVirtIoDevice(
                            conf.Name,
                            VirtioTypeBlock,
                            hypervisor.Paddr(conf.Base),
                            conf.IrqNum,
                            256,
                            )
    if err != nil {
        return nil, err
    }
    virtioDevice.Channels[0] = virtioDevice.NewVirtioChannel(0, 256)
    virtioDevice.SetFeatures(VirtioBlkFlush)

    return &VirtIoBlockDevice{
                VirtIoDevice: virtioDevice,
        }, nil
}

func (block *VirtIoBlockDevice) Attach(vm *LightVMM, busType int) error {

    var err error

    block.Fd, err = syscall.Open(vm.vmConfig.RootfsPath, syscall.O_RDWR, 0666)
    if err != nil {
        return err
    }

    var stat syscall.Stat_t
    err = syscall.Fstat(block.Fd, &stat)
    if err != nil {
        return err
    }

    block.Config.GrowTo(24)
    block.Config.Set64(0, uint64(stat.Size)/512) // Total # of blocks.
    block.Config.Set32(8, 512)                   // Max segment size.
    block.Config.Set32(12, 1024)                 // Max # of segments per req.
    block.Config.Set16(20, uint16(stat.Blksize))

    vm.log.Info("virtio_block block size: %d", uint64(stat.Size)/512)

    go block.processRequests(block.Channels[0])

    return block.VirtIoDevice.Attach(vm, busType)
}

