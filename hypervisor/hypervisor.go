package hypervisor

type Paddr uint64

//
// Our general purpose registers.
//
type Register int
type RegisterValue uint64


//
// Special control registers.
//
type ControlRegister int
type ControlRegisterValue uint64

type Descriptor int
type Segment int

type VcpuInterface interface {
    Dispose() error
    SetRegister(reg Register, val RegisterValue) error
    GetRegister(reg Register) (RegisterValue, error)
    SetControlRegister(reg ControlRegister, val ControlRegisterValue, sync bool) error
    GetControlRegister(reg ControlRegister) (ControlRegisterValue, error)
    SetSegment(seg Segment, val SegmentValue, sync bool) error
    GetSegment(seg Segment) (SegmentValue, error)
    SetDescriptor(desc Descriptor, val DescriptorValue, sync bool) error
    GetDescriptor(desc Descriptor) (DescriptorValue, error)
    GetMsrs() ([]Msr, error)
    SetMsrs(msrs []Msr) error
    Run() error
    SetFpuState(state Fpu) error
    GetFpuState() (Fpu, error)
    GetLApic() (LApicState, error)
    SetLApic(state LApicState) error
}

type InterruptInterface interface {
    Interrupt() error
    Close() error
}

type FastMMIOInterface interface {
    Wait() (uint64, error)
    Close() error
}

type VmInterface interface {
    Dispose() error
    NewVcpu(id uint) (VcpuInterface, error)
    MapUserMemory(Paddr, uint64, []byte, bool) error
    CreateIrqChip() error
    CreatePit() error
    SetTSSAddress(addr Paddr) error
    RegisterInterrupt(irq int) (InterruptInterface, error)
    RegisterFastMMIO(Paddr, uint, uint64) (FastMMIOInterface, error)
}

type Vm struct {}

type Vcpu struct {}

func Align(addr uint64, alignment uint, up bool) uint64 {

	// Aligned already?
	if addr%uint64(alignment) == 0 {
		return addr
	}

	// Give the closest aligned address.
	addr = addr - (addr % uint64(alignment))

	if up {
		// Should we align up?
		return addr + uint64(alignment)
	}
	return addr
}

func (paddr Paddr) Align(alignment uint, up bool) Paddr {
	return Paddr(Align(uint64(paddr), alignment, up))
}

func (paddr Paddr) OffsetFrom(base Paddr) uint64 {
	return uint64(paddr) - uint64(base)
}

func (paddr Paddr) After(length uint64) Paddr {
	return Paddr(uint64(paddr) + uint64(length))
}
