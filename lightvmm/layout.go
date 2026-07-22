package lightvmm

const (

    MPTABLE_START uint64 = 0x9fc00
    HIMEM_START   uint64 = 0x100000

    IRQ_BASE             = 5
    IRQ_MAX              = 23

    CMDLINE_START uint32 = 0x20000

    GDT_BASE_ADDRESS     = 0x1000
    PML4_BASE_ADDRESS    = 0x9000
    PGD_BASE_ADDRESS     = 0xa000
    PDE_BASE_ADDRESS     = 0xb000

    ZERO_PAGE_START      = 0x7000
    KVM_TSS_ADDRESS      = 0xfffbd000
    BOOT_STACK_POINTER   = 0x8ff0

    EBDA_START             uint64 = 0x9fc00;
    FIRST_ADDR_PAST_32BITS uint64 = (1 << 32)
    MEM_32BIT_GAP_SIZE     uint64 = (768 << 20)
    MMIO_MEM_START         uint64 = FIRST_ADDR_PAST_32BITS - MEM_32BIT_GAP_SIZE

    DAX_WINDOW_BASE      = 0x100000000
)
