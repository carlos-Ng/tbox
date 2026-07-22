package lightvmm

import (
    "fmt"
	"crypto/rand"
	"net"
    "unsafe"
	"tbox-vmm/hypervisor"
    "tbox-vmm/common/config"
)

/*
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>
#include <sys/types.h>
#include <sys/socket.h>
#include <netinet/in.h>
#include <arpa/inet.h>
#include <sys/stat.h>
#include <sys/ioctl.h>
#include <fcntl.h>
#include <linux/if.h>
#include <linux/if_tun.h>
#include <linux/virtio_net.h>

int new_tap_device(int fd, char *name, int offload)
{
    int rt = 0;
    int flags = IFF_TAP | IFF_NO_PI;
    struct ifreq    ifr;
    unsigned int features;

    if (offload) {
        rt = ioctl(fd, TUNGETFEATURES, &features);
        if (rt != 0) {
            return -1;
        }
        if (features & IFF_VNET_HDR) {
            flags |= IFF_VNET_HDR;
        } else {
            printf("unsupport vnet_hdr\n");
            return -1;
        }
    }

    bzero(&ifr, sizeof(ifr));
    ifr.ifr_flags = flags;
    if (name) {
        strncpy(ifr.ifr_name, name, IFNAMSIZ);
    }

    rt = ioctl(fd, TUNSETIFF, (void *)&ifr);
    if (rt != 0) {
        return -1;
    }

    if (name) {
        strcpy(name, ifr.ifr_name);
    }

    return 0;
}

int get_tap_vnethdrlen(int fd)
{
    int rt = 0;
    int vnethdrlen = 0;

    rt = ioctl(fd, TUNGETVNETHDRSZ, &vnethdrlen);
    if (rt != 0) {
        return -1;
    }

    return vnethdrlen;
}

int get_vnet_hdr_size()
{
    return sizeof(struct virtio_net_hdr_v1);
}

int tap_set_offload(int fd)
{
    int rt = 0;
    int size = get_vnet_hdr_size();
    int flags = TUN_F_CSUM | TUN_F_TSO4 | TUN_F_TSO6 | TUN_F_UFO;

    rt = ioctl(fd, TUNSETVNETHDRSZ, &size);
    if (rt != 0) {
        return -1;
    }

    rt = ioctl(fd, TUNSETOFFLOAD, flags);
    if (rt != 0) {
        return -1;
    }

    return 0;
}

int new_net_device(char *name, int offload)
{
    int rt = 0;
    int fd = 0;

    fd = open("/dev/net/tun", O_RDWR | O_CLOEXEC);
    if (fd < 0) {
        return -1;
    }

    rt = new_tap_device(fd, name, offload);
    if (rt < 0) {
        goto return_error;
    }

    if (offload) {
        rt = tap_set_offload(fd);
        if (rt != 0) {
            goto return_error;
        }
    }

    return fd;

return_error:

    close(fd);
    return -1;
}

*/
import "C"


const (
	VirtioNetFCsum     uint64 = 1 << 0
    VirtioNetGuestCsum        = 1 << 1
	VirtioNetFMac             = 1 << 5
    VirtioNetFGuestTso4       = 1 << 7
    VirtioNetFGuestTso6       = 1 << 8
    VirtioNetFGuestUfo        = 1 << 10
	VirtioNetFHostTso4        = 1 << 11
	VirtioNetFHostTso6        = 1 << 12
	VirtioNetFHostEcn         = 1 << 13
	VirtioNetFHostUfo         = 1 << 14
	VirtioNetFStatus          = 1 << 16
)

const (
	VirtioNetLinkUp   = (1 << 0)
	VirtioNetAnnounce = (1 << 1)
)

const (
	VirtioNetMacOffset    = 0
	VirtioNetMacLen       = 6
	VirtioNetStatusOffset = (VirtioNetMacOffset + VirtioNetMacLen)
	VirtioNetStatusLen    = 2
	VirtioNetConfigLen    = (VirtioNetMacLen + VirtioNetStatusLen)
)

var VirtioNetHeaderSize int = 12

const (
      TAP_DISABLE_OFFLOAD   C.int = 0
      TAP_ENABLE_OFFLOAD    C.int = 1
)

type VirtIoNetDevice struct {
	*VirtIoDevice

	Fd         int         // tap device
	Mac        string      // MAC address
    vnethdrlen int         // vnethdr is opened?
}

func (device *VirtIoNetDevice) processPackets(
	vchannel *VirtioChannel,
	recv bool) error {

	for buf := range vchannel.incoming {

		header := buf.Map(0, VirtioNetHeaderSize)

		if len(header) < VirtioNetHeaderSize {
			vchannel.outgoing <- buf
			continue
		}

		pktStart := VirtioNetHeaderSize - device.vnethdrlen
		pktEnd := buf.Length() - pktStart

		if recv {
            _, err := buf.Read(device.Fd, pktStart, pktEnd)
            if err != nil {
                device.Vm.log.Error("tap rx error:", err.Error())
            }
		} else {
            _, err := buf.Write(device.Fd, pktStart, pktEnd)
            if err != nil {
                device.Vm.log.Error("tap tx error:", err.Error())
            }
		}

		vchannel.outgoing <- buf
	}

	return nil
}

func (vm *LightVMM) NewVirtIoNetDevice(conf *config.VdeviceConfig) (VirtualDeviceIface, error) {

    virtioDevice, err := vm.NewVirtIoDevice(
                            conf.Name,
                            VirtioTypeNet,
                            hypervisor.Paddr(conf.Base),
                            conf.IrqNum,
                            256,
                            )
    if err != nil {
        return nil, err
    }

    virtioDevice.Channels[0] = virtioDevice.NewVirtioChannel(0, 256)
    virtioDevice.Channels[1] = virtioDevice.NewVirtioChannel(1, 256)

    return &VirtIoNetDevice{
                VirtIoDevice: virtioDevice,
        }, nil
}

func (device *VirtIoNetDevice) Attach(vm *LightVMM, busType int) error {

    nicName := C.CString(vm.vmConfig.NetAdapterName)
    defer C.free(unsafe.Pointer(nicName))

    VirtioNetHeaderSize = int(C.get_vnet_hdr_size())

    fd := C.new_net_device(nicName, TAP_ENABLE_OFFLOAD)
    if fd < C.int(0) {
        vm.log.Error("create tap device: name = %s failed", device.Name)
        return fmt.Errorf("create tap device failed")
    }
    device.Fd = int(fd)

    hdrlen := C.get_tap_vnethdrlen(fd)
    if hdrlen < C.int(0) {
        hdrlen = C.int(0)
    }
    device.vnethdrlen = int(hdrlen)

    device.SetFeatures(VirtioNetFCsum | VirtioNetFHostTso4 |VirtioNetFHostUfo)

    device.Config.GrowTo(VirtioNetConfigLen)
    device.Mac = vm.vmConfig.MACAddress

	var mac net.HardwareAddr
	if device.Mac != "" {
		var err error
		mac, err = net.ParseMAC(device.Mac)
		if err != nil {
			return err
		}
	} else {
		mac = make([]byte, 6)
		rand.Read(mac[3:])
		mac[0] = 0x28
		mac[1] = 0x48
		mac[2] = 0x46
	}
	device.SetFeatures(VirtioNetFMac)

	for i := 0; i < len(mac); i += 1 {
		device.Config.Set8(VirtioNetMacOffset+i, mac[i])
	}

	device.SetFeatures(VirtioNetFStatus)
	device.Config.Set16(VirtioNetStatusOffset, VirtioNetLinkUp)

	go device.processPackets(device.Channels[0], true)
	go device.processPackets(device.Channels[1], false)

    return device.VirtIoDevice.Attach(vm, busType)
}
