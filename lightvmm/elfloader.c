#include <elf.h>
#include <errno.h>
#include <string.h>
#include <stdio.h>
#include "elfloader.h"

int CheckELFValid(char *base)
{
    Elf64_Ehdr *hdr64 = (Elf64_Ehdr*)base;

    if (hdr64->e_ident[EI_MAG0] != ELFMAG0 ||
        hdr64->e_ident[EI_MAG1] != ELFMAG1 ||
        hdr64->e_ident[EI_MAG2] != ELFMAG2 ||
        hdr64->e_ident[EI_MAG3] != ELFMAG3) {
        return -EINVAL;
    }

    if (hdr64->e_ident[4] != ELFCLASS64) {
        return -EINVAL;
    }

    if (hdr64->e_ident[EI_DATA] != ELFDATA2LSB) {
        return -EINVAL;
    }

    if (hdr64->e_phentsize != sizeof(Elf64_Phdr)) {
        return -EINVAL;
    }

    if (hdr64->e_phoff < sizeof(Elf64_Phdr)) {
        return -EINVAL;
    }

    return 0;
}

long long LoadELFImage(void *self, void *start_addr, char *base)
{
    Elf64_Ehdr *hdr64 = (Elf64_Ehdr*)base;
    Elf64_Phdr *phdr64;
    int i = 0;

    if (CheckELFValid(base) != 0) {
        return -EINVAL;
    }

    phdr64 = (Elf64_Phdr *)(base + hdr64->e_phoff);

    for (i = 0; i < hdr64->e_phnum; i++) {
        if (phdr64[i].p_type != PT_LOAD)
            continue;
        if (phdr64[i].p_filesz == 0)
            continue;
        if (phdr64[i].p_filesz > phdr64[i].p_memsz)
            continue;
        if (phdr64[i].p_paddr < (Elf64_Addr)start_addr) {
            return -EINVAL;
        }
        LoadELFSection(
                self, 
                phdr64[i].p_paddr,
                base + phdr64[i].p_offset,
                phdr64[i].p_filesz);
    }

    return hdr64->e_entry;
}

