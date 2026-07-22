package lightvmm

import(
    "time"
    "runtime"
    "tbox-vmm/hypervisor"
    "encoding/binary"
)

/*
#include <asm/types.h>
#include "vcpu.h"

const int BootCsSelector = __BOOT_CS * sizeof(__u64);
const int BootDsSelector = __BOOT_DS * sizeof(__u64);
const int BootTrSelector = __BOOT_TR1 * sizeof(__u64);

*/
import "C"

const (
    MSR_IA32_SYSENTER_CS  uint32 = 0x174
    MSR_IA32_SYSENTER_ESP uint32 = 0x175
    MSR_IA32_SYSENTER_EIP uint32 = 0x176
    MSR_STAR              uint32 = 0xc0000081
    MSR_CSTAR             uint32 = 0xc0000083
    MSR_KERNEL_GS_BASE    uint32 = 0xc0000102
    MSR_SYSCALL_MASK      uint32 = 0xc0000084
    MSR_LSTAR             uint32 = 0xc0000082
    MSR_IA32_TSC          uint32 = 0x00000010
    MSR_IA32_MISC_ENABLE  uint32 = 0x000001a0

    MSR_IA32_MISC_ENABLE_FAST_STRING uint64 = 0x00000001

    APIC_LVT0             uint32 = 0x350
    APIC_LVT1             uint32 = 0x360
    APIC_MODE_NMI         uint32 = 0x4
    APIC_MODE_EXTINT      uint32 = 0x7

    EFER_LME                     = 0x100
    EFER_LMA                     = 0x400
)

type Vcpu struct {
    cpuid       uint
    vmInstance  *LightVMM
    hyperVm     hypervisor.VmInterface
    hyperVcpu   hypervisor.VcpuInterface
}


func NewVcpu(hvm hypervisor.VmInterface, cpuid uint) (*Vcpu, error) {

    vcpu, err := hvm.NewVcpu(cpuid)
    if err != nil {
        return &Vcpu{
                vmInstance: nil,
                hyperVcpu: nil,
        }, err
    }

    return &Vcpu{
                cpuid: cpuid,
                hyperVcpu: vcpu,
                hyperVm: hvm,
                vmInstance: nil,
            }, nil
}

func (vcpu *Vcpu) Attach(vm *LightVMM) error {
    vcpu.vmInstance = vm
    return nil
}

func (vcpu *Vcpu) Dispose() {

    if (vcpu.hyperVcpu != nil) {
        vcpu.hyperVcpu.Dispose()
    }
}

func (vcpu *Vcpu) Config() {

    vcpu.SetupMsrs()
    vcpu.SetupFPU()
    vcpu.SetupLocalInterrupt()
    vcpu.SetupGDT(hypervisor.Paddr(GDT_BASE_ADDRESS))
    vcpu.SetupIDT()
    vcpu.EnableProtectMode()
    vcpu.EnablePagingMode(hypervisor.Paddr(PML4_BASE_ADDRESS))
    vcpu.SetupBootSegmentRegister()
}

func createBootMsrEntries() []hypervisor.Msr {

    msrs := make([]hypervisor.Msr, 0)

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_IA32_SYSENTER_CS,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_IA32_SYSENTER_ESP,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_IA32_SYSENTER_EIP,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_STAR,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_CSTAR,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_KERNEL_GS_BASE,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_SYSCALL_MASK,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_LSTAR,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_IA32_TSC,
                            Value: 0,
                        })

    msrs = append(msrs, hypervisor.Msr {
                            Index: MSR_IA32_MISC_ENABLE,
                            Value: MSR_IA32_MISC_ENABLE_FAST_STRING,
                        })

    return msrs
}

func (vcpu *Vcpu)SetupMsrs() error {

    msrs := createBootMsrEntries()

    return vcpu.hyperVcpu.SetMsrs(msrs)
}

func (vcpu *Vcpu)SetupFPU() error {

    fpuState := hypervisor.Fpu {
                    FCW: 0x37f,
                    MXCSR: 0x1f80,
                }

    return vcpu.hyperVcpu.SetFpuState(fpuState)
}

func setLApicDeliverMode(register uint32, mode uint32) uint32 {
    return ((register) & ^uint32(0x700)) | ((mode) << 8)
}

func getLApicRegister(apicState []byte, register uint32) uint32 {
    apicReg := apicState[register:register + 4]
    return binary.LittleEndian.Uint32(apicReg)
}

func setLApicRegister(apicState []byte, register uint32, value uint32) {
    v := make([]byte, 4)
    binary.LittleEndian.PutUint32(v, value)
    copy(apicState[register:register + 4], v)
}

func (vcpu *Vcpu)SetupLocalInterrupt() error {

    localApic, err := vcpu.hyperVcpu.GetLApic()
    if err != nil {
        return err
    }

    lvt0 := getLApicRegister(localApic.Data, APIC_LVT0);
    setLApicRegister(
            localApic.Data,
            APIC_LVT0,
            setLApicDeliverMode(
                    lvt0,
                    APIC_MODE_EXTINT,
            ))

    lvt1 := getLApicRegister(localApic.Data, APIC_LVT1);
    setLApicRegister(
            localApic.Data,
            APIC_LVT1,
            setLApicDeliverMode(
                    lvt1,
                    APIC_MODE_NMI,
            ))

    return vcpu.hyperVcpu.SetLApic(localApic)
}

func (vcpu *Vcpu)SetupGDT(gdtAddr hypervisor.Paddr) error {

    BootGdt := hypervisor.DescriptorValue{
                Base:  uint64(gdtAddr),
                Limit: uint16(hypervisor.PageSize),
               }

    return vcpu.hyperVcpu.SetDescriptor(hypervisor.GDT, BootGdt, true)
}

func (vcpu *Vcpu)SetupIDT() error {

    BootIdt := hypervisor.DescriptorValue{
                Base:  0,
                Limit: 0,
               }
	return vcpu.hyperVcpu.SetDescriptor(hypervisor.IDT, BootIdt, true)
}

func (vcpu *Vcpu)EnableProtectMode() error {

    cr0, err := vcpu.hyperVcpu.GetControlRegister(hypervisor.CR0)
    if err != nil {
        return err
    }
    cr0 = cr0 | (1 << 0) // Protected mode.
    return vcpu.hyperVcpu.SetControlRegister(hypervisor.CR0, cr0, true)
}

func (vcpu *Vcpu)EnablePagingMode(cr3 hypervisor.Paddr) error {

    cr4, err := vcpu.hyperVcpu.GetControlRegister(hypervisor.CR4)
    if err != nil {
        return err
    }
    cr4 = cr4 | (1 << 5) // PAE enabled.
    err = vcpu.hyperVcpu.SetControlRegister(hypervisor.CR4, cr4, true)
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetControlRegister(
                hypervisor.CR3,
                hypervisor.ControlRegisterValue(cr3),
                true)
    if err != nil {
        return err
    }

    efer, err := vcpu.hyperVcpu.GetControlRegister(hypervisor.EFER)
    if err != nil {
        return err
    }
    efer = efer | EFER_LME | EFER_LMA   // enable long mode
    err = vcpu.hyperVcpu.SetControlRegister(hypervisor.EFER, efer, false)
    if err != nil {
        return err
    }
    cr0, err := vcpu.hyperVcpu.GetControlRegister(hypervisor.CR0)
    if err != nil {
        return err
    }

    cr0 = cr0 | (1 << 31) // Paging enable.

    return vcpu.hyperVcpu.SetControlRegister(hypervisor.CR0, cr0, true)
}

func (vcpu *Vcpu)SetupBootRegister(bootIP hypervisor.Paddr) error {

    err := vcpu.hyperVcpu.SetRegister(hypervisor.RIP, hypervisor.RegisterValue(bootIP))
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetRegister(hypervisor.RFLAGS, hypervisor.RegisterValue(0x0000000000000002))
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetRegister(hypervisor.RSP, hypervisor.RegisterValue(BOOT_STACK_POINTER))
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetRegister(hypervisor.RBP, hypervisor.RegisterValue(BOOT_STACK_POINTER))
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetRegister(hypervisor.RSI, hypervisor.RegisterValue(ZERO_PAGE_START))
    if err != nil {
        return err
    }

    return nil
}

func (vcpu *Vcpu)SetupBootSegmentRegister() error {

    BootCs := hypervisor.SegmentValue{
                Base:     0,
                Limit:    0xffffffff,
                Selector: uint16(C.BootCsSelector), // @ 0x10
                Dpl:      0,                        // Privilege level (kernel).
                Db:       0,                        // 32-bit segment?
                G:        1,                        // Granularity (page).
                S:        1,                        // As per BOOT_CS (code/data).
                L:        1,                        // 64-bit extension.
                Type:     0xb,                      // As per BOOT_CS (access must be set).
                Present:  1,
    }

    BootDs := hypervisor.SegmentValue{
                Base:     0,
                Limit:    0xffffffff,
                Selector: uint16(C.BootDsSelector), // @ 0x18
                Dpl:      0,                        // Privilege level (kernel).
                Db:       1,                        // 32-bit segment?
                G:        1,                        // Granularity (page).
                S:        1,                        // As per BOOT_DS (code/data).
                L:        0,                        // 64-bit extension.
                Type:     0x3,                      // As per BOOT_DS (access must be set).
                Present:  1,
    }

    BootTr := hypervisor.SegmentValue{
                Base:     0,
                Limit:    0xffffffff,
                Selector: uint16(C.BootTrSelector), // @ 0x20
                Dpl:      0,                        // Privilege level (kernel).
                Db:       1,                        // 32-bit segment?
                G:        1,                        // Granularity (page).
                S:        0,                        // As per BOOT_TR (system).
                L:        0,                        // 64-bit extension.
                Type:     0xb,                      // As per BOOT_TR.
                Present:  1,
    }

    err := vcpu.hyperVcpu.SetSegment(hypervisor.CS, BootCs, true)
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetSegment(hypervisor.DS, BootDs, true)
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetSegment(hypervisor.ES, BootDs, true)
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetSegment(hypervisor.FS, BootDs, true)
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetSegment(hypervisor.GS, BootDs, true)
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetSegment(hypervisor.SS, BootDs, true)
    if err != nil {
        return err
    }

    err = vcpu.hyperVcpu.SetSegment(hypervisor.TR, BootTr, true)
    if err != nil {
        return err
    }

    return nil
}

func (vcpu *Vcpu) VcpuRun() error {

    var err error
    var total time.Duration
    var mean time.Duration
    var ioTotal time.Duration
    var ioMean time.Duration
    var ioCount uint32 = 0
    var count uint32 = 0

    if vcpu.vmInstance == nil {
        return ErrVcpuNotAttach
    }

    runtime.LockOSThread()
    defer runtime.UnlockOSThread()

    for {

        start := time.Now()
        err = vcpu.hyperVcpu.Run()
        if err == nil {
            return ErrVcpuExitNoReason
        }
        count += 1
        elapsed := time.Since(start)
        total += elapsed
        mean = total/time.Duration(count)

        switch err.(type) {
        case *hypervisor.ExitPio:
            pioStart := time.Now()
            ioevent := &PioEvent{err.(*hypervisor.ExitPio)}
            vcpu.vmInstance.pioBus.PortIo(ioevent)
            ioCount += 1
            pioElapsed := time.Since(pioStart)
            ioTotal += pioElapsed
            ioMean = ioTotal/time.Duration(ioCount)
        case *hypervisor.ExitMmio:
//            mmioStart := time.Now()
            ioevent := &MmioEvent{err.(*hypervisor.ExitMmio)}
            vcpu.vmInstance.mmioBus.MmIo(ioevent)
//            ioCount += 1
//            mmioElapsed := time.Since(mmioStart)
//            ioTotal += mmioElapsed
//            ioMean = ioTotal/time.Duration(ioCount)
        case *hypervisor.ExitShutdown:
            vcpu.vmInstance.log.Info("vcpu exit(%v) mean: %v", count, mean)
            vcpu.vmInstance.log.Info("vcpu io(%v) mean: %v", ioCount, ioMean)
            return ErrGuestShutdown
        default:
            vcpu.vmInstance.log.Info("vcpu exit(%v) mean: %v",count, mean)
            vcpu.vmInstance.log.Info("vcpu io(%v) mean: %v", ioCount, ioMean)
            return err
        }
    }
}

