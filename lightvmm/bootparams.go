package lightvmm

import (
    "fmt"
    "unsafe"
    "tbox-vmm/hypervisor"
)

/*

#include <asm/types.h>
#include <linux/const.h>
#include <string.h>
#include <asm/bootparam.h>
#include <asm/e820.h>


#define KERNEL_BOOT_FLAG_MAGIC  0xaa55
#define KERNEL_HDR_MAGIC        0x53726448
#define KERNEL_LOADER_OTHER     0xff

#define KERNEL_MIN_ALIGNMENT_BYTES  0x01000000

const int E820Ram = E820_RAM;
const int E820Pmem = E820_PMEM;
const int E820Pram = E820_PRAM;

static inline void E820SetRegion(
    void *buf,
    __u64 start,
    __u64 size,
    __u8 type) {

    struct boot_params* boot = (struct boot_params *)buf;

    boot->e820_table[boot->e820_entries].addr = start;
    boot->e820_table[boot->e820_entries].size = size;
    boot->e820_table[boot->e820_entries].type = type;

    boot->e820_entries += 1;
}


void
SetupBootParams(
        void *buf, 
        unsigned int cmdline_ptr,
        unsigned int cmdline_size)
{
    struct boot_params* boot = (struct boot_params *)buf;

    boot->hdr.type_of_loader = KERNEL_LOADER_OTHER;
    boot->hdr.boot_flag = KERNEL_BOOT_FLAG_MAGIC;
    boot->hdr.header = KERNEL_HDR_MAGIC;
    boot->hdr.cmd_line_ptr = cmdline_ptr;
    boot->hdr.cmdline_size = cmdline_size;
    boot->hdr.kernel_alignment = KERNEL_MIN_ALIGNMENT_BYTES;

    boot->hdr.loadflags = 0;
    boot->hdr.setup_move_size = 0;
    boot->hdr.heap_end_ptr = 0;
    boot->hdr.setup_data = 0;

    boot->e820_entries = 0;
}

*/
import "C"

func (vm *LightVMM) GetKernelCmdline() string {

    kernelCmdline := "panic=1 pci=off"

    for _, device := range vm.vmConfig.VDevices {

        switch device.Name {
        case "console":
            kernelCmdline += " console=ttyS0"
        case "debugport":
            kernelCmdline += " kgdboc=ttyS1,115200"
        case "rtc":
        default:
            deviceDesc := fmt.Sprintf(" virtio_mmio.device=4K@0x%x:%d", device.Base, device.IrqNum)
            kernelCmdline += deviceDesc
            if device.Option != "" {
                kernelCmdline = kernelCmdline + " " + device.Option
            }
        }
    }

    if vm.vmConfig.KernelParams != "" {
        kernelCmdline = kernelCmdline + " " + vm.vmConfig.KernelParams
    }

    return kernelCmdline
}

func (vm *LightVMM) SetupBootParams() []byte {

    bootParams := make([]byte, hypervisor.PageSize)

    var end32bitGapStart    uint64 = MMIO_MEM_START
    var himemStart          uint64 = HIMEM_START

    C.SetupBootParams(
            unsafe.Pointer(&bootParams[0]),
            C.uint(CMDLINE_START),
            C.uint(len(vm.GetKernelCmdline())),
    )

    C.E820SetRegion(
            unsafe.Pointer(&bootParams[0]),
            C.__u64(0),
            C.__u64(EBDA_START),
            C.E820_RAM,
    )

    memoryTotal := uint64(vm.vmConfig.VMem.MemorySize)
    var lastAddr uint64 = (memoryTotal << 20)

    if lastAddr < end32bitGapStart {

            C.E820SetRegion(
               unsafe.Pointer(&bootParams[0]),
                C.__u64(himemStart),
                C.__u64(lastAddr - himemStart),
                C.E820_RAM,
            )
    } else {

            C.E820SetRegion(
               unsafe.Pointer(&bootParams[0]),
                C.__u64(himemStart),
                C.__u64(end32bitGapStart - himemStart),
                C.E820_RAM,
            )

            // skip MMIO region

            C.E820SetRegion(
               unsafe.Pointer(&bootParams[0]),
                C.__u64(FIRST_ADDR_PAST_32BITS),
                C.__u64(lastAddr - end32bitGapStart),
                C.E820_RAM,
            )

    }

    if vm.vmConfig.DaxWindow != 0 {
        C.E820SetRegion(
                unsafe.Pointer(&bootParams[0]),
                C.__u64(DAX_WINDOW_BASE),
                C.__u64(vm.vmConfig.DaxWindow << 20),
                C.E820_PRAM,
                )
    }

    return bootParams
}
