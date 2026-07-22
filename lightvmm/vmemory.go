package lightvmm

import (
    "fmt"
    "syscall"
    "unsafe"
    "io/ioutil"
    "tbox-vmm/hypervisor"
)

/*
#include <asm/types.h>
#include "vcpu.h"

*/
import "C"

const (
    MemoryTypeNone int =iota
    MemoryTypeRam  int = 1
    MemoryTypePmem int = 2
)

type MemoryRegion struct {
    Base    hypervisor.Paddr
    Size    int
}

type MemoryBlock struct {
    MemoryRegion
    Addr    []byte
    Type    int
    Proto   int
}

type MemoryMap map[MemoryRegion]*MemoryBlock

func (region *MemoryRegion) End() hypervisor.Paddr {
    return region.Base.After(uint64(region.Size))
}

func (region *MemoryRegion) Overlaps(start hypervisor.Paddr, size int) bool {
    return ((region.Base >= start && region.Base < start.After(uint64(size))) ||
            (region.End() > start && region.End() <= start.After(uint64(size))))
}

func (region *MemoryRegion) Contains(start hypervisor.Paddr, size int) bool {
    return region.Base <= start && region.End() >= start.After(uint64(size))
}

func NewMemoryBlock(
        size    int,
        proto   int,
        flags   int,
        memType int,
) (*MemoryBlock, error) {

    addr, err := syscall.Mmap(
                     int(-1),
                     0,
                     size,
                     proto,
                     flags,
                 )
    if err != nil {
        return nil, err
    }

//    syscall.Madvise(addr, syscall.MADV_HUGEPAGE)

    return &MemoryBlock {
                Addr: addr,
                Type: memType,
                Proto: proto,
                }, nil
}

func (memoryBlock *MemoryBlock) Free() {

    syscall.Munmap(memoryBlock.Addr)
    memoryBlock.Type = MemoryTypeNone
    memoryBlock.Proto = 0
}

func (memory *MemoryMap) Lookup(
        addr hypervisor.Paddr,
        size int,
) (*MemoryBlock, error) {

    for region, _:= range *memory {
        if region.Contains(addr, size) {
            return (*memory)[region], nil
        }
    }

    return nil, ErrNotFoundMemRegion
}

func (memory *MemoryMap) Add(memBlock *MemoryBlock) {

    region := memBlock.MemoryRegion
    (*memory)[region] = memBlock
}

func (memory *MemoryMap) Remove(region MemoryRegion) {

    _, ok := (*memory)[region]
    if ok {
        delete((*memory), region)
    }
}

func (memory *MemoryMap) Allocate(
        base hypervisor.Paddr,
        mbSize int,
        memType int,
) error {

    size := (mbSize << 20)

    for region, _ := range *memory {
        if region.Overlaps(base, size) {
            return ErrMemRegionOverlaps
        }
    }

    memBlock, err := NewMemoryBlock(
                    size,
                    syscall.PROT_READ|syscall.PROT_WRITE,
                    syscall.MAP_SHARED|syscall.MAP_ANONYMOUS|syscall.MAP_NORESERVE,
                    memType)
    if err != nil {
        return err
    }

    memBlock.MemoryRegion.Base = base
    memBlock.MemoryRegion.Size = size

    memory.Add(memBlock)

    return nil
}

func (memory *MemoryMap) Free(
        base hypervisor.Paddr,
        size int,
) {

    memBlock, err := memory.Lookup(base, size)
    if err != nil {
        return
    }
    memBlock.Free()
    memory.Remove(MemoryRegion{
                    Base: base,
                    Size: size})
}

func (memory *MemoryMap) Dispose() {

    for region, block := range *memory {
        block.Free()
        memory.Remove(region)
    }
}

func (memory *MemoryMap) Attach(vm hypervisor.VmInterface) error {

    for region, block := range *memory {

        err := vm.MapUserMemory(
                hypervisor.Paddr(region.Base),
                uint64(region.Size),
                block.Addr,
                false)
        if err != nil {
            memory.Detach(vm)
            return err
        }
    }

    return nil
}

func (memory *MemoryMap) Detach(vm hypervisor.VmInterface) {

    for region, block := range *memory {

        vm.MapUserMemory(
                hypervisor.Paddr(region.Base),
                uint64(0),
                block.Addr,
                false)
    }
}

func (memory *MemoryMap) FlatMemory() {

    memory.buildGDT()
    memory.buildPageTable()
}

func (memory *MemoryMap) buildGDT() {

    memBlock, err := memory.Lookup(GDT_BASE_ADDRESS, 256)
    if err != nil {
        panic("not mmap virtual memory\n")
    }

    C.Setup64BitGDT(
            unsafe.Pointer(
                    &memBlock.Addr[GDT_BASE_ADDRESS],
            ))
}

func (memory *MemoryMap) buildPageTable() {

    memory.setupPML4()
    memory.setupPGD()
    memory.setupPDE()
}

func (memory *MemoryMap) setupPML4() {

    memBlock, err := memory.Lookup(PML4_BASE_ADDRESS, hypervisor.PageSize)
    if err != nil {
        panic("not mmap virtual memory\n")
    }

    C.SetupPML4(
            unsafe.Pointer(
                    &memBlock.Addr[PML4_BASE_ADDRESS],
            ),
            C.__u64(PGD_BASE_ADDRESS),
            hypervisor.PageSize,
    )
}

func (memory *MemoryMap) setupPGD() {

    memBlock, err := memory.Lookup(PGD_BASE_ADDRESS, hypervisor.PageSize)
    if err != nil {
        panic("not mmap virtual memory\n")
    }

    C.SetupPGD(
            unsafe.Pointer(
                    &memBlock.Addr[PGD_BASE_ADDRESS],
            ),
            C.__u64(PDE_BASE_ADDRESS),
            hypervisor.PageSize,
    )

}

func (memory *MemoryMap) setupPDE() {

    memBlock, err := memory.Lookup(PDE_BASE_ADDRESS, hypervisor.PageSize)
    if err != nil {
        panic("not mmap virtual memory\n")
    }

    C.SetupPDE(
            unsafe.Pointer(
                    &memBlock.Addr[PDE_BASE_ADDRESS],
            ),
            hypervisor.PageSize,
    )
}

func (memory *MemoryMap) Mmap(
        paddr hypervisor.Paddr,
        size int,
) ([]byte, error) {

    memBlock, err := memory.Lookup(paddr, size)
    if err != nil {
        return []byte{}, err
    }

    addr := int(paddr - memBlock.MemoryRegion.Base)

    return memBlock.Addr[addr:addr + size], nil
}

func (memory *MemoryMap) MmapNoLimit(
        paddr hypervisor.Paddr,
) ([]byte, error) {

    memBlock, err := memory.Lookup(paddr, 0)
    if err != nil {
        return []byte{}, err
    }

    addr := int(paddr - memBlock.MemoryRegion.Base)

    return memBlock.Addr[addr:], nil
}

func (memory *MemoryMap) Read(
        addr hypervisor.Paddr,
        buf []byte,
        size int) error {

    memBlock, err := memory.Lookup(addr, size)
    if err != nil {
        return err
    }

    copy(buf, memBlock.Addr[addr:addr.After(uint64(size))])

    return nil
}

func (memory *MemoryMap) Write(
        addr hypervisor.Paddr,
        buf []byte,
) error {

    size := len(buf)

    memBlock, err := memory.Lookup(addr, size)
    if err != nil {
        return err
    }

    copy(memBlock.Addr[addr:addr.After(uint64(size))], buf)

    return nil
}

func (memory *MemoryMap) Dump() {

    for region, block := range *memory {

        name := fmt.Sprintf(
                    "%x-%x.dump",
                    region.Base,
                    region.Base.After(uint64(region.Size)))
        ioutil.WriteFile(name, block.Addr, 0600)
    }
}
