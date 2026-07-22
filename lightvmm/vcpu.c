#include <asm/types.h>
#include <linux/const.h>
#include "vcpu.h"

void Setup64BitGDT(void* page) {
    __u64* entry = (__u64*)page;
    entry[__BOOT_CS] = GDT_ENTRY(0xa09a, 0, 0xfffff);
    // entry[__BOOT_CS] = GDT_ENTRY(0xa09b, 0, 0xfffff);
    entry[__BOOT_DS] = GDT_ENTRY(0xc092, 0, 0xfffff);
    // entry[__BOOT_DS] = GDT_ENTRY(0xc093, 0, 0xfffff);
    entry[__BOOT_TR1] = GDT_ENTRY(0x808b, 0, 0xfffff);
    entry[__BOOT_TR2] = GDT_ENTRY(0x0000, 0, 0);
}

// Our page table builders.
void SetupPML4(void* page, __u64 pgd_addr, int size) 
{
    // We will only build a single entry.
    // Thus, we will only be able to address 512GB from within
    // the linux startup routines. I think we'll be okay.
    __u64* entry = (__u64*)page;

    // Encodes: present, writable
    *entry = (pgd_addr & 0x000ffffffffff000) | 0x3;
}

void SetupPGD(void* page, __u64 pde_addr, int size) 
{
    // Wait! Here we only build a single entry.
    // Uh-oh, that means our startup routine is now further
    // limited -- to only 1GB! We'll probably still be okay.
    __u64* entry = (__u64*)page;

    // Encodes: present, writable
    *entry = (pde_addr & 0x000ffffffffff000) | 0x3;
}

void SetupPDE(void* page, int size) 
{

    // Here we build an entry for every possible
    // index. Each entry represents 2MB addressable.
    __u64* entry = (__u64*)page;
    int i = 0, max = size / sizeof(*entry);
    for (i = 0; i < max; i += 1) {
        // Encodes: PSE (2mb), present, writable
        entry[i] = ((((__u64)i) << 21) & 0x000fffffffe00000) | 0x83;
    }
}

