package lightvmm

import(
    "io/ioutil"
    "unsafe"
    "tbox-vmm/hypervisor"
)

/*
#include "elfloader.h"

*/
import "C"

//export LoadELFSection
func LoadELFSection(
        self unsafe.Pointer,
        paddr C.size_t,
        dataPtr unsafe.Pointer,
        length C.size_t,
) {
    vmap := (*MemoryMap)(self);
    data := GetByteSlicenFromData(dataPtr, int(length))
    vmap.Write(hypervisor.Paddr(paddr), data)
}

func LoadLinuxKernel(
        path string,
        vmap *MemoryMap,
        paddr hypervisor.Paddr,
) (hypervisor.Paddr, error) {

    data, err := ioutil.ReadFile(path)
    if err != nil {
        return hypervisor.Paddr(0), err
    }

    entryPoint := C.LoadELFImage(
                    unsafe.Pointer(vmap),
                    unsafe.Pointer(uintptr(paddr)),
                    (*C.char)(unsafe.Pointer(&data[0])),
            )
    if entryPoint <= 0 {
        return hypervisor.Paddr(0), ErrInvalidKernel
    }

    return hypervisor.Paddr(entryPoint), nil
}
