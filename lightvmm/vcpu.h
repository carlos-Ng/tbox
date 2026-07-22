#ifndef _GOVMM_VCPU_H_
#define _GOVMM_VCPU_H_

#define __BOOT_CS 2
#define __BOOT_DS 3
#define __BOOT_TR1 4
#define __BOOT_TR2 5

#define GDT_ENTRY(flags, base, limit)               \
    ((((base)  & _AC(0xff000000,ULL)) << (56-24)) | \
     (((flags) & _AC(0x0000f0ff,ULL)) << 40) |      \
     (((limit) & _AC(0x000f0000,ULL)) << (48-16)) | \
     (((base)  & _AC(0x00ffffff,ULL)) << 16) |      \
     (((limit) & _AC(0x0000ffff,ULL))))

void Setup64BitGDT(void* page);
void SetupPML4(void* page, __u64 pgd_addr, int size);
void SetupPGD(void* page, __u64 pde_addr, int size);
void SetupPDE(void* page, int size);

#endif // _GOVMM_VCPU_H_

