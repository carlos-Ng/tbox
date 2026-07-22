package hypervisor

//
// x86 platform constants.
//
const (
	PageSize = 4096
)

const (
	RAX Register = iota
	RBX
	RCX
	RDX
	RSI
	RDI
	RSP
	RBP
	R8
	R9
	R10
	R11
	R12
	R13
	R14
	R15
	RIP
	RFLAGS
)

const (
	CR0 ControlRegister = iota
	CR2
	CR3
	CR4
	CR8
	EFER
	APIC_BASE
)

//
// Segment descriptor registers.
//
type DescriptorValue struct {
	Base  uint64 `json:"base"`
	Limit uint16 `json:"limit"`
}

const (
	GDT Descriptor = iota
	IDT
)

//
// Segment registers.
//
type SegmentValue struct {
	Base     uint64 `json:"base"`
	Limit    uint32 `json:"limit"`
	Selector uint16 `json:"selector"`
	Type     uint8  `json:"type"`
	Present  uint8  `json:"present"`
	Dpl      uint8  `json:"dpl"`
	Db       uint8  `json:"db"`
	L        uint8  `json:"l"`
	S        uint8  `json:"s"`
	G        uint8  `json:"g"`
	Avl      uint8  `json:"avl"`
}

const (
	CS Segment = iota
	DS
	ES
	FS
	GS
	SS
	TR
	LDT
)

//
// Utility structure containing all registers.
//
type Registers struct {
	RAX    *RegisterValue
	RBX    *RegisterValue
	RCX    *RegisterValue
	RDX    *RegisterValue
	RSI    *RegisterValue
	RDI    *RegisterValue
	RSP    *RegisterValue
	RBP    *RegisterValue
	R8     *RegisterValue
	R9     *RegisterValue
	R10    *RegisterValue
	R11    *RegisterValue
	R12    *RegisterValue
	R13    *RegisterValue
	R14    *RegisterValue
	R15    *RegisterValue
	RIP    *RegisterValue
	RFLAGS *RegisterValue

	CR0       *ControlRegisterValue
	CR2       *ControlRegisterValue
	CR3       *ControlRegisterValue
	CR4       *ControlRegisterValue
	CR8       *ControlRegisterValue
	EFER      *ControlRegisterValue
	APIC_BASE *ControlRegisterValue

	IDT *DescriptorValue
	GDT *DescriptorValue

	CS  *SegmentValue
	DS  *SegmentValue
	ES  *SegmentValue
	FS  *SegmentValue
	GS  *SegmentValue
	SS  *SegmentValue
	TR  *SegmentValue
	LDT *SegmentValue
}

type Msr struct {
	Index uint32
	Value uint64
}

//
// Our FPU state.
//
type Fpu struct {
	FPR  [8][16]uint8
	FCW  uint16
	FSW  uint16
	FTWX uint8

	LastOpcode uint16
	LastIp     uint64
	LastDp     uint64

	XMM   [16][16]uint8
	MXCSR uint32
}

//
// LApicState --
//
// Just a blob of data. KVM will be ensure
// forward-compatibility.
//
type LApicState struct {
	Data []byte
}
