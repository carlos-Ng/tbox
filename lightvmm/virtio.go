package lightvmm

/*
#include <linux/virtio_types.h>
#include <linux/virtio_ids.h>
#include <linux/virtio_config.h>
#include <linux/virtio_mmio.h>
#include "virtio.h"

const __u16 VirtioDescFNext = VRING_DESC_F_NEXT;
const __u16 VirtioDescFWrite = VRING_DESC_F_WRITE;
const __u16 VirtioDescFIndirect = VRING_DESC_F_INDIRECT;
*/
import "C"

import (
    "fmt"
    "unsafe"
    "sync/atomic"
    "tbox-vmm/hypervisor"
)

const (
    MMIO_MAGIC_VALUE    uint64 = 0x74726976
    MMIO_VERSION        uint64 = 2
    VENDOR_ID           uint64 = 0
)

//
// Virtio status.
//
const (
	VirtioStatusInit      = 0x0
	VirtioStatusAck       = 0x1
	VirtioStatusDriver    = 0x2
	VirtioStatusDriverOk  = 0x4
    VirtioStatusFeatureOk = 0x8
	VirtioStatusFailed    = 0x80
)

//
// Virtio device types.
//
const (
	VirtioTypeNet      = 1
	VirtioTypeBlock    = 2
	VirtioTypeConsole  = 3
	VirtioTypeEntropy  = 4
	VirtioTypeBalloon  = 5
	VirtioTypeIoMemory = 6
	VirtioTypeRpMsg    = 7
	VirtioTypeScsi     = 8
	VirtioType9p       = 9

    VirtioTypeVsock    = 19
    VirtioTypeFs       = 26
)

//
// from linux 5.10.47
//

const (
/* Shared memory region id */
    VIRTIO_MMIO_SHM_SEL             = 0x0ac
/* Shared memory region length, 64 bits in two halves */
    VIRTIO_MMIO_SHM_LEN_LOW         = 0x0b0
    VIRTIO_MMIO_SHM_LEN_HIGH        = 0x0b4

/* Shared memory region base address, 64 bits in two halves */
    VIRTIO_MMIO_SHM_BASE_LOW        = 0x0b8
    VIRTIO_MMIO_SHM_BASE_HIGH       = 0x0bc
)

//
// Interrupt Status
//
const (
    VirtioInitVring   = 1
    VirtioInitConfig  = 2
)

//
// Generic features.
//
const (
    VirtioFVersion1     = 1 << 32
    VirtioFInOrder      = 1 << 35
    VirtioRingFEventIdx = 1 << 29
)

//
// Simple notification (for channels).
//
type VirtIoNotification struct {
}

//
// Virtio devices work by registering a device,
// and getting back a channel. This channel will
// be used to send and receive all data for the
// device -- the exact message protocol and all
// other details are completely left over for the
// device driver itself.
//

type VirtioChannel struct {
	*VirtIoDevice

    Ready   int
	Channel uint

	// Our channels.
	// Incoming is filled by the guest, and this
	// is what higher-level drivers should pay attention
	// to. Outgoing is where the buffers should be placed
	// once they are filled. The exact semantics of how
	// long buffers are held, etc. depends on the device.
	incoming chan *VirtioBuffer
	outgoing chan *VirtioBuffer

	// Notification channel.
	// This is used internally for notifications that
	// drive us consuming buffers. It is not intended
	// for any device-specific code to use.
	notifications chan VirtIoNotification

    // fast mmio interface
    queueIface    hypervisor.FastMMIOInterface

	// Currently pending notifications?
	pending int32

	// What index have we consumed up to?
	Consumed uint16

	// The queue size.
    QueueSize           Register

    // virtQueue
    DescriptionTable    Register
    AvailRing           Register
    UsedRing            Register

	// Our underlying ring.
	vring C.struct_vring
}

func (vchannel *VirtioChannel) processOne(n uint16) error {

	var buf *VirtioBuffer
	var addr C.__u64
	var length C.__u32
	var buf_flags C.__u16
	var next C.__u16
	index := C.__u16(n)


	for {
		// Read the entry.
		C.vring_get_index(
			&vchannel.vring,
			index,
			&addr,
			&length,
			&buf_flags,
			&next)

		// Append our buffer.
		has_next := (buf_flags & C.__u16(C.VirtioDescFNext)) != C.__u16(0)
		is_write := (buf_flags & C.__u16(C.VirtioDescFWrite)) != C.__u16(0)
		is_indirect := (buf_flags & C.__u16(C.VirtioDescFIndirect)) != C.__u16(0)

		// Do we have a buffer?
		if buf == nil {
			buf = NewVirtioBuffer(uint16(index), !is_write)
		}

		if is_indirect {
			// FIXME: Map all indirect buffers.
			vchannel.VirtIoDevice.Vm.log.Error("WARNING: Indirect buffers not supported.")

		} else {
			// Map the given address.
			data, err := vchannel.VirtIoDevice.mmap(
				hypervisor.Paddr(addr),
				int(length))
			if err != nil {
				vchannel.VirtIoDevice.Vm.log.Error(
					"Unable to map [%x,%x]? Flags are %x, next is %x.\n",
					addr,
					addr+C.__u64(length)-1,
					buf_flags,
					next)
				return err
			}

			// Append this segment.
			buf.Append(data)
		}

		// Are we finished?
		if !has_next {
			// Send these buffers.
			vchannel.incoming <- buf
			break

		} else {
			// Keep chaining.
			index = next
			continue
		}
	}

	// We're good.
	return nil
}

func (vchannel *VirtioChannel) consumeOne() (bool, error) {

	var flags C.__u16
	var index C.__u16
	var used_event C.__u16

	// Fetch the next buffer.
	// FIXME: We are currently not using the flags or the
	// used_event on the incoming queue. We will need to
	// support this eventually (notifying when we are short).
	if C.vring_get_buf(
		&vchannel.vring,
		C.__u16(vchannel.Consumed),
		&flags,
		&index,
		&used_event) != 0 {

		// We're up a buffer.
        // in virtio.c: function vring_get_buf
        // set vring_avail_event(vring) = consumed + 1
        // so vchannel.Consumed + 1
		vchannel.Consumed += 1

		// Process the buffer.
		err := vchannel.processOne(uint16(index))
		if err != nil {
			return false, err
		}

		return true, nil
	}

	return false, nil
}

func (vchannel *VirtioChannel) ProcessIncoming() error {

	for _ = range vchannel.notifications {
		// The device is active.
		vchannel.VirtIoDevice.Acquire()

		// Reset our pending variable.
		// A write to the notification register
		// will drop a notification in the channel
		// again -- which is okay as the channel
		// should now be empty.
		atomic.StoreInt32(&vchannel.pending, 0)

		for {
			found, err := vchannel.consumeOne()
			if err != nil {
				return err
			}
			if !found {
				break
			}
		}

		// No longer active.
		vchannel.VirtIoDevice.Release()
	}

	return nil
}

func (vchannel *VirtioChannel) ProcessOutgoing() error {

	for buf := range vchannel.outgoing {

		// The device is active.
		vchannel.VirtIoDevice.Acquire()

		// Put in the virtqueue.
		var evt_interrupt C.int
		var no_interrupt C.int
		C.vring_put_buf(
			&vchannel.vring,
			C.__u16(buf.index),
			C.__u32(buf.length),
			&evt_interrupt,
			&no_interrupt)

		if vchannel.HasFeatures(VirtioRingFEventIdx) {
			// This is used the event index.
			if evt_interrupt != C.int(0) {
				// Interrupt the guest.
				vchannel.VirtIoDevice.Interrupt()
			}
		} else {
			// We have no event index.
			if no_interrupt == C.int(0) {
				// Interrupt the guest.
                fmt.Println("device:", vchannel.VirtIoDevice.Name, "#id:", vchannel.Channel, " send interrupt")
				vchannel.VirtIoDevice.Interrupt()
			}
		}

		// We can release until the next buffer comes back.
		vchannel.VirtIoDevice.Release()
	}

	return nil
}

func (vchannel *VirtioChannel) remap() error {

	if vchannel.DescriptionTable.Value != 0 &&
       vchannel.AvailRing.Value != 0 &&
       vchannel.UsedRing.Value != 0 {

		descTable, err := vchannel.VirtIoDevice.GuestMemory(
			hypervisor.Paddr(vchannel.DescriptionTable.Value))
		if err != nil {
			return err
		}

		avail, err := vchannel.VirtIoDevice.GuestMemory(
			hypervisor.Paddr(vchannel.AvailRing.Value))
		if err != nil {
			return err
		}

		used, err := vchannel.VirtIoDevice.GuestMemory(
			hypervisor.Paddr(vchannel.UsedRing.Value))
		if err != nil {
			return err
		}

		// Initialize the ring.
		C.vring_mmio_init(
			&vchannel.vring,
			C.uint(vchannel.QueueSize.Value),
			unsafe.Pointer(&descTable[0]),
            unsafe.Pointer(&avail[0]),
            unsafe.Pointer(&used[0]),
			hypervisor.PageSize)

		// Notify the consumer.
        select {
        case vchannel.notifications <- VirtIoNotification{}:
        default:
            // fmt.Println("vchannel.notifications had notify.")
        }

	} else {
		// Leave the address cleared. No notifcations
		// will be processed as per the Write() function.
        fmt.Println(vchannel.Name, " vchannel:", vchannel.Channel, " consumed = 0")
		vchannel.Consumed = 0
	}

	return nil
}

func (vchannel *VirtioChannel) start() error {

	// Can't have size 0 or a non power of 2.
	// Ideally this wil be provided by the device.
	if vchannel.QueueSize.Value == 0 ||
		(vchannel.QueueSize.Value-1)&vchannel.QueueSize.Value != 0 {
		return ErrInvalidQueueSize
	}

	// Ensure our mappings are correct.
	err := vchannel.remap()
	if err != nil {
        vchannel.VirtIoDevice.Vm.log.Error("vchannel remap failed:", err.Error())
		return err
	}

	// Start our goroutine which will process outgoing buffers.
	// This will add the outgoing buffers back into the vchannel.
	go vchannel.ProcessOutgoing()
	go vchannel.ProcessIncoming()

	return nil
}

func (vchannel *VirtioChannel) init() {
	vchannel.incoming = make(chan *VirtioBuffer, vchannel.QueueSize.Value)
	vchannel.outgoing = make(chan *VirtioBuffer, vchannel.QueueSize.Value)
}

func (virtio *VirtIoDevice) NewVirtioChannel(n uint, size uint) *VirtioChannel {

	vchannel := new(VirtioChannel)
	vchannel.Channel = n
	vchannel.QueueSize.Value = uint64(size)
	vchannel.notifications = make(chan VirtIoNotification, 1)
    vchannel.VirtIoDevice = virtio
	vchannel.init()

	return vchannel
}

//
// Our channel map is just queue# => channel object.
//
type VirtioChannelMap map[uint]*VirtioChannel

type VirtIoShareMemoryRegion struct {
    Base    Register
    Length  Register
}

type VirtioShareMemoryRegionMap map[uint]*VirtIoShareMemoryRegion

type VirtIoDevice struct {

    Device

    Vm                      *LightVMM
	Channels                VirtioChannelMap
    Config                  *Ram

    DeviceStatus            Register
    HostFeatures            Register
    HostFeatureSel          uint64
    GuestFeatures           Register
    GuestFeatureSel         uint64
    ConfigGeneration        Register

    InterruptIface          hypervisor.InterruptInterface
    InterruptStatus         uint32

    QueueSelect             Register

    ShareMemoryRegionSel    Register
    ShareMemoryRegions      VirtioShareMemoryRegionMap
}

func (vm *LightVMM) NewVirtIoDevice(
                    name      string,
                    vtype     uint64,
                    base      hypervisor.Paddr,
                    irq       int,
                    maxSize   int,
) (*VirtIoDevice, error) {

    vDevice := new(VirtIoDevice)

    vDevice.Channels = make(VirtioChannelMap)
    vDevice.Device.Name = name
    vDevice.Device.Base = base
    vDevice.Device.IrqNum = irq
    vDevice.Device.Type = vtype
    vDevice.Vm          = vm
    vDevice.ShareMemoryRegions = make(VirtioShareMemoryRegionMap)

    vDevice.Config = NewRam(0)
    vDevice.SetFeatures(VirtioFVersion1 | VirtioRingFEventIdx)
    vDevice.DeviceStatus.Write(0, 4, VirtioStatusInit)

    return vDevice, nil
}

func (virtio *VirtIoDevice) ClearFeatures() {
    virtio.HostFeatures.Value = 0
}

func (virtio *VirtIoDevice) SetFeatures(features uint64) {
    virtio.HostFeatures.Value = virtio.HostFeatures.Value | uint64(features)
}

func (virtio *VirtIoDevice) HasFeatures(features uint32) bool {
    return (virtio.GetFeatures() & features) == features
}

func (virtio *VirtIoDevice) GetFeatures() uint32 {
    return uint32(virtio.GuestFeatures.Value & virtio.HostFeatures.Value)
}

func (virtio *VirtIoDevice) Interrupt() error {

    virtio.InterruptStatus |= VirtioInitVring   // set interrupt status = 1
    return virtio.InterruptIface.Interrupt()
}

func (virtio *VirtIoDevice) Detach(vm *LightVMM) error {

    return virtio.Device.Detach(vm)
}

func (virtio *VirtIoDevice) Attach(vm *LightVMM, busType int) error {

    var err error

    virtio.InterruptIface, err = vm.hyperVm.RegisterInterrupt(virtio.Device.IrqNum)
    if err != nil {
        return err
    }

    for _, vchannel := range virtio.Channels {

        vchannel.queueIface, err = vm.hyperVm.RegisterFastMMIO(
                                        virtio.Device.Base + hypervisor.Paddr(C.VIRTIO_MMIO_QUEUE_NOTIFY),
                                        4,
                                        uint64(vchannel.Channel))
        if err != nil {
            virtio.InterruptIface.Close()
            return err
        }

        go func(v *VirtIoDevice, queueIface hypervisor.FastMMIOInterface, index uint) {

            for {
                _, err := queueIface.Wait()
                if err == nil {
                    queue, ok := v.Channels[index]
                    if ok {
                        queue.notifications <- VirtIoNotification{}
                    } else {
                        v.Vm.log.Error("not found channel:", v.QueueSelect.Value)
                        break
                    }
                } else {
                    v.Vm.log.Error("eventfd wait error:", err.Error())
                    break
                }
            }
            queueIface.Close()
        } (virtio, vchannel.queueIface, vchannel.Channel)
    }

    virtio.Device.Iomap = IoMap {
            IoRegion{0x0, 0x1000}: &VirtIoDeviceConfig{virtio},
    }

    return virtio.Device.Attach(vm, busType)
}

type VirtIoDeviceConfig struct {
    *VirtIoDevice
}

func (config *VirtIoDeviceConfig) Read(offset uint64, size uint) (uint64, error) {

    switch C.int(offset) {

    case C.VIRTIO_MMIO_MAGIC_VALUE:
         return MMIO_MAGIC_VALUE, nil

    case C.VIRTIO_MMIO_VERSION:
         return MMIO_VERSION, nil

    case C.VIRTIO_MMIO_DEVICE_ID:
         return config.VirtIoDevice.Type, nil

    case C.VIRTIO_MMIO_VENDOR_ID:
         return VENDOR_ID, nil

    case C.VIRTIO_MMIO_DEVICE_FEATURES:
         feature, _ := config.VirtIoDevice.HostFeatures.Read(0, size)
         if config.VirtIoDevice.HostFeatureSel == 1 {
            feature = feature >> 32
            feature |= 0x1
         } else {
            feature = feature & 0xffffffff
         }
         return feature, nil

    case C.VIRTIO_MMIO_QUEUE_NUM_MAX:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            return queue.QueueSize.Value, nil
        }
        // We return zero if the queue doesn't exists
        return 0, nil

    case C.VIRTIO_MMIO_QUEUE_READY:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            return uint64(queue.Ready), nil
        }
        return 0, ErrNotFoundVChannel

    case C.VIRTIO_MMIO_INTERRUPT_STATUS:
        return uint64(config.VirtIoDevice.InterruptStatus), nil

    case C.VIRTIO_MMIO_STATUS:
        return config.VirtIoDevice.DeviceStatus.Read(0, size)

    case VIRTIO_MMIO_SHM_LEN_LOW:
        shm, ok := config.VirtIoDevice.ShareMemoryRegions[uint(config.ShareMemoryRegionSel.Value)]
        if ok {
            return shm.Length.Read(0, 4)
        } else {
            config.Vm.log.Error("not found shm by id: %d", config.ShareMemoryRegionSel.Value)
        }
        return 0, ErrNotFoundShm

    case VIRTIO_MMIO_SHM_LEN_HIGH:
        shm, ok := config.VirtIoDevice.ShareMemoryRegions[uint(config.ShareMemoryRegionSel.Value)]
        if ok {
            return shm.Length.Read(4, 4)
        } else {
            config.Vm.log.Error("not found shm by id: %d", config.ShareMemoryRegionSel.Value)
        }
        return 0, ErrNotFoundShm

    case VIRTIO_MMIO_SHM_BASE_LOW:
        shm, ok := config.VirtIoDevice.ShareMemoryRegions[uint(config.ShareMemoryRegionSel.Value)]
        if ok {
            return shm.Base.Read(0, 4)
        } else {
            config.Vm.log.Error("not found shm by id: %d", config.ShareMemoryRegionSel.Value)
        }
        return 0, ErrNotFoundShm

    case VIRTIO_MMIO_SHM_BASE_HIGH:
        shm, ok := config.VirtIoDevice.ShareMemoryRegions[uint(config.ShareMemoryRegionSel.Value)]
        if ok {
            return shm.Base.Read(4, 4)
        } else {
            config.Vm.log.Error("not found shm by id: %d", config.ShareMemoryRegionSel.Value)
        }
        return 0, ErrNotFoundShm

    case C.VIRTIO_MMIO_CONFIG_GENERATION:
        return config.VirtIoDevice.ConfigGeneration.Read(0, size)

    default:
        if offset >= C.VIRTIO_MMIO_CONFIG && offset < 0xfff {
            offset = offset - C.VIRTIO_MMIO_CONFIG
            return config.VirtIoDevice.Config.Read(uint64(offset), size)
        }
        config.Vm.log.Error("unknown MMIO register")
    }

    return 0, ErrUnknownMMIOReg
}

func (config *VirtIoDeviceConfig) CheckDeviceStatus(set uint32, clr uint32) bool {

    return (config.DeviceStatus.Value & uint64(set | clr)) == uint64(set)
}

func (config *VirtIoDeviceConfig) SetDeviceStatus(status uint64) error {

    regVal, _ := config.VirtIoDevice.DeviceStatus.Read(0, 4)

    switch (^regVal & status) {

    case VirtioStatusAck:
        if regVal == VirtioStatusInit {
            return config.VirtIoDevice.DeviceStatus.Write(0, 4, status)
        }

    case VirtioStatusDriver:
        if regVal == VirtioStatusAck {
            return config.VirtIoDevice.DeviceStatus.Write(0, 4, status)
        }
    case VirtioStatusFeatureOk:
        if regVal == (VirtioStatusAck | VirtioStatusDriver) {
            return config.VirtIoDevice.DeviceStatus.Write(0, 4, status)
        }
    case VirtioStatusDriverOk:
        if regVal == (VirtioStatusAck | VirtioStatusDriver | VirtioStatusFeatureOk) {

            for _, vchannel := range config.VirtIoDevice.Channels {
                err := vchannel.start()
                if err != nil {
                    config.VirtIoDevice.Vm.log.Error("start device: %s failed: %s", config.Name, err.Error())
                    return err
                }
            }
            return config.VirtIoDevice.DeviceStatus.Write(0, 4, status)
        }
    default:
        if (status & VirtioStatusFailed) != 0 {
            return config.VirtIoDevice.DeviceStatus.Write(0, 4, status | regVal)
        }
        if (status == VirtioStatusInit) {
            for _, vchannel := range config.VirtIoDevice.Channels {
                vchannel.DescriptionTable.Write(0, 8, 0)
                vchannel.AvailRing.Write(0, 8, 0)
                vchannel.UsedRing.Write(0, 8, 0)
            }
            return config.VirtIoDevice.DeviceStatus.Write(0, 4, status)
        }

        return ErrDevideStatus
    }

    return nil
}

func (config *VirtIoDeviceConfig) Write(offset uint64, size uint, value uint64) error {

    switch C.int(offset) {

    case C.VIRTIO_MMIO_DEVICE_FEATURES_SEL:
        config.VirtIoDevice.HostFeatureSel = value

    case C.VIRTIO_MMIO_DRIVER_FEATURES:
        if config.CheckDeviceStatus(
                    VirtioStatusDriver,
                    VirtioStatusFeatureOk | VirtioStatusFailed) {

            switch config.VirtIoDevice.GuestFeatureSel {
            case 0:
                config.VirtIoDevice.GuestFeatures.Write(0, 4, value)
            case 1:
                config.VirtIoDevice.GuestFeatures.Write(4, 4, value)
            default:
                config.Vm.log.Error("unknown ack feature page")
            }
        }

    case C.VIRTIO_MMIO_DRIVER_FEATURES_SEL:
        config.VirtIoDevice.GuestFeatureSel = value

    case C.VIRTIO_MMIO_QUEUE_SEL:
        return config.VirtIoDevice.QueueSelect.Write(0, 4, value)

    case C.VIRTIO_MMIO_QUEUE_NUM:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            queue.QueueSize.Write(0, 4, value)
        } else {
            config.Vm.log.Error("not found channel by id: %d", config.QueueSelect.Value)
        }
    case C.VIRTIO_MMIO_QUEUE_NOTIFY:
        queue, ok := config.VirtIoDevice.Channels[uint(value)]
        if ok {
            if queue.DescriptionTable.Value != 0 {
                if atomic.CompareAndSwapInt32(&queue.pending, 0, 1) {
                    queue.notifications <- VirtIoNotification{}
                }
            }
            return nil
        }
        return ErrNotFoundVChannel

    case C.VIRTIO_MMIO_QUEUE_READY:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            if value == 1 {
                queue.Ready = 1
            } else {
                queue.Ready = 0
            }
            return nil
        }
        return ErrNotFoundVChannel

    case C.VIRTIO_MMIO_INTERRUPT_ACK:
        if config.CheckDeviceStatus(
                    VirtioStatusDriverOk, 0) {

            interruptStatus := config.VirtIoDevice.InterruptStatus
            config.VirtIoDevice.InterruptStatus = interruptStatus & uint32(^value)
        }

    case C.VIRTIO_MMIO_STATUS:
        return config.SetDeviceStatus(value)

    case C.VIRTIO_MMIO_QUEUE_DESC_LOW:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            return queue.DescriptionTable.Write(0, 4, value)
        } else {
            config.Vm.log.Error("not found channel by id: %d", config.QueueSelect.Value)
        }
        return ErrNotFoundVChannel

    case C.VIRTIO_MMIO_QUEUE_DESC_HIGH:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            queue.DescriptionTable.Write(4, 4, value)
        } else {
            config.Vm.log.Error("not found channel by id: %d", config.QueueSelect.Value)
        }
        return ErrNotFoundVChannel

    case C.VIRTIO_MMIO_QUEUE_AVAIL_LOW:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            return queue.AvailRing.Write(0, 4, value)
        } else {
            config.Vm.log.Error("not found channel by id: %d", config.QueueSelect.Value)
        }
        return ErrNotFoundVChannel

    case C.VIRTIO_MMIO_QUEUE_AVAIL_HIGH:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            queue.AvailRing.Write(4, 4, value)
        } else {
            config.Vm.log.Error("not found channel by id: %d", config.QueueSelect.Value)
        }
        return ErrNotFoundVChannel

    case C.VIRTIO_MMIO_QUEUE_USED_LOW:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            return queue.UsedRing.Write(0, 4, value)
        } else {
            config.Vm.log.Error("not found channel by id: %d", config.QueueSelect.Value)
        }
        return ErrNotFoundVChannel

    case C.VIRTIO_MMIO_QUEUE_USED_HIGH:
        queue, ok := config.VirtIoDevice.Channels[uint(config.QueueSelect.Value)]
        if ok {
            queue.UsedRing.Write(4, 4, value)
        } else {
            config.Vm.log.Error("not found channel by id: %d", config.QueueSelect.Value)
        }
        return ErrNotFoundVChannel

    case VIRTIO_MMIO_SHM_SEL:
        return config.VirtIoDevice.ShareMemoryRegionSel.Write(0, 4, value)

    default:
        if offset >= C.VIRTIO_MMIO_CONFIG && offset < 0xfff {
            offset = offset - C.VIRTIO_MMIO_CONFIG
            return config.VirtIoDevice.Config.Write(uint64(offset), size, value)
        }

        config.Vm.log.Error("unknown MMIO register")
        return ErrUnknownMMIOReg
    }

    return nil
}


