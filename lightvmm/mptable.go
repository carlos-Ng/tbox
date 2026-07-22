package lightvmm

import (
    "unsafe"
)

/*
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include "mpspec_def.h"

#define IRQ_MAX                     23
#define IO_APIC_DEFAULT_PHYS_BASE   0xFEC00000
#define APIC_DEFAULT_PHYS_BASE      0xFEE00000

#define MPC_SPEC    4

const char *MPC_OEM = "FC      ";
const char *MPC_PRODUCT_ID = "000000000000";

int ComputeMPSize(int numcpus)
{
    int size = 0;

    size += sizeof(struct mpf_intel);
    size += sizeof(struct mpc_table);
    size += numcpus * sizeof(struct mpc_cpu);
    size += sizeof(struct mpc_ioapic);
    size += sizeof(struct mpc_bus);
    size += (IRQ_MAX + 1) * sizeof(struct mpc_intsrc);
    size += (2 * sizeof(struct mpc_lintsrc));

    return size;
}

int ComputeCheckSum(unsigned char *mp, int len)
{
    int sum = 0;

    while (len--)
        sum += *mp++;

    return sum & 0xff;
}

void SetupMpfIntel(void *buf, unsigned int addr)
{
    struct mpf_intel *mpf = (struct mpf_intel *)buf;

    memset(mpf, 0, sizeof(struct mpf_intel));
    mpf->length = 1;
    mpf->specification = 4;
    strncpy(mpf->signature, "_MP_", 4);
    mpf->physptr = addr + sizeof(struct mpf_intel);
    mpf->checksum = ComputeCheckSum((unsigned char *)mpf, sizeof(struct mpf_intel));
    mpf->checksum = ~(mpf->checksum) + 1;
}

int MpfIntelSize(void)
{
    return sizeof(struct mpf_intel);
}

int SetupMpcCpu(void *buf, unsigned char cpuid)
{
    struct mpc_cpu *mpcpu = (struct mpc_cpu *)buf;

    memset(mpcpu, 0, sizeof(struct mpc_cpu));
    mpcpu->type = MP_PROCESSOR;
    mpcpu->apicid = cpuid;
    mpcpu->apicver = APIC_VERSION;
    mpcpu->cpuflag = CPU_ENABLED | (cpuid == 0 ? CPU_BOOTPROCESSOR : 0);
    mpcpu->cpufeature = CPU_STEPPING;
    mpcpu->featureflag = CPU_FEATURE_APIC | CPU_FEATURE_FPU;

    return ComputeCheckSum((unsigned char *)mpcpu, sizeof(struct mpc_cpu));
}

int MpcCpuSize(void)
{
    return sizeof(struct mpc_cpu);
}

int SetupMpcBus(void *buf)
{
    struct mpc_bus *mpcbus = (struct mpc_bus *)buf;

    memset(mpcbus, 0, sizeof(struct mpc_bus));
    mpcbus->type = MP_BUS;
    mpcbus->busid = 0;
    strncpy(mpcbus->bustype, "ISA   ", 6);

    return ComputeCheckSum((unsigned char *)mpcbus, sizeof(struct mpc_bus));
}

int MpcBusSize(void)
{
    return sizeof(struct mpc_bus);
}

int SetupMpcIOApic(void *buf, unsigned char ioapicid)
{
    struct mpc_ioapic *ioapic = (struct mpc_ioapic *)buf;

    memset(ioapic, 0, sizeof(struct mpc_ioapic));
    ioapic->type = MP_IOAPIC;
    ioapic->apicid = ioapicid;
    ioapic->apicver = APIC_VERSION;
    ioapic->flags = MPC_APIC_USABLE;
    ioapic->apicaddr = IO_APIC_DEFAULT_PHYS_BASE;

    return ComputeCheckSum((unsigned char *)ioapic, sizeof(struct mpc_ioapic));
}

int MpcIOApicSize(void)
{
    return sizeof(struct mpc_ioapic);
}

int SetupMpcIntsrc(void *buf, unsigned char ioapicid, unsigned char irq)
{
    struct mpc_intsrc *intsrc = (struct mpc_intsrc *)buf;

    memset(intsrc, 0, sizeof(struct mpc_intsrc));
    intsrc->type = MP_INTSRC;
    intsrc->irqtype = mp_INT;
    intsrc->irqflag = MP_IRQDIR_DEFAULT;
    intsrc->srcbus = 0;
    intsrc->srcbusirq = irq;
    intsrc->dstapic = ioapicid;
    intsrc->dstirq = irq;

    return ComputeCheckSum((unsigned char *)intsrc, sizeof(struct mpc_intsrc));
}

int MpcIntsrcSize(void)
{
    return sizeof(struct mpc_intsrc);
}

int SetupMpcLintsrc1(void *buf)
{
    struct mpc_lintsrc *lintsrc = (struct mpc_lintsrc *)buf;

    memset(lintsrc, 0, sizeof(struct mpc_lintsrc));
    lintsrc->type = MP_LINTSRC;
    lintsrc->irqtype = mp_ExtINT;
    lintsrc->irqflag = MP_IRQDIR_DEFAULT;
    lintsrc->srcbusid = 0;
    lintsrc->srcbusirq = 0;
    lintsrc->destapic = 0;
    lintsrc->destapiclint = 0;

    return ComputeCheckSum((unsigned char *)lintsrc, sizeof(struct mpc_lintsrc));
}

int SetupMpcLintsrc2(void *buf)
{
    struct mpc_lintsrc *lintsrc = (struct mpc_lintsrc *)buf;
    memset(lintsrc, 0, sizeof(struct mpc_lintsrc));
    lintsrc->type = MP_LINTSRC;
    lintsrc->irqtype = mp_NMI;
    lintsrc->irqflag = MP_IRQDIR_DEFAULT;
    lintsrc->srcbusid = 0;
    lintsrc->srcbusirq = 0;
    lintsrc->destapic = MP_APIC_ALL;
    lintsrc->destapiclint = 1;

    return ComputeCheckSum((unsigned char *)lintsrc, sizeof(struct mpc_lintsrc));
}

int MpcLintsrcSize(void)
{
    return sizeof(struct mpc_lintsrc);
}

void SetupMpcTable(void *buf, int length, int checksum)
{
    struct mpc_table *mpctable = (struct mpc_table *)buf;
    int val = 0;

    memset(mpctable, 0, sizeof(struct mpc_table));
    mpctable->length = (unsigned int)length;
    mpctable->spec   = MPC_SPEC;
    strncpy(mpctable->oem, "FC      ", 8);
    strncpy(mpctable->productid, "000000000000", 12);
    mpctable->lapic  = APIC_DEFAULT_PHYS_BASE;
    strncpy(mpctable->signature, MPC_SIGNATURE, 4);

    val = ComputeCheckSum(
            (unsigned char *)mpctable, 
            sizeof(struct mpc_table)
            ) + checksum;

    mpctable->checksum = ~(val) + 1;
}

int MpcTableSize(void)
{
    return sizeof(struct mpc_table);
}

*/
import "C"

func SetupMPTable(numcpus int) []byte {

    mptableSize := C.ComputeMPSize(C.int(numcpus))
    if mptableSize > 1024 {
        return []byte{}
    }

    var dataPtr C.int = 0
    var chkSum  C.int  = 0
    var ioapicid C.uchar = C.uchar(numcpus + 1)
    mptable := make([]byte, int(mptableSize))

    C.SetupMpfIntel(unsafe.Pointer(&mptable[dataPtr]), C.uint(MPTABLE_START))
    dataPtr += C.MpfIntelSize()

    tablePtr := dataPtr
    dataPtr += C.MpcTableSize()

    for i := 0; i < numcpus; i++ {
        chkSum += C.SetupMpcCpu(unsafe.Pointer(&mptable[dataPtr]), C.uchar(i))
        dataPtr += C.MpcCpuSize()
    }

    chkSum += C.SetupMpcBus(unsafe.Pointer(&mptable[dataPtr]))
    dataPtr += C.MpcBusSize()

    chkSum += C.SetupMpcIOApic(unsafe.Pointer(&mptable[dataPtr]), ioapicid)
    dataPtr += C.MpcIOApicSize()

    for i := 0; i <= IRQ_MAX; i++ {
        chkSum += C.SetupMpcIntsrc(unsafe.Pointer(&mptable[dataPtr]), ioapicid, C.uchar(i))
        dataPtr += C.MpcIntsrcSize()
    }

    chkSum += C.SetupMpcLintsrc1(unsafe.Pointer(&mptable[dataPtr]))
    dataPtr += C.MpcLintsrcSize()
    chkSum += C.SetupMpcLintsrc2(unsafe.Pointer(&mptable[dataPtr]))
    dataPtr += C.MpcLintsrcSize()

    C.SetupMpcTable(unsafe.Pointer(&mptable[tablePtr]), dataPtr - tablePtr, chkSum)

    return mptable
}

