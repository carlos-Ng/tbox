package lightvmm

import (
    "fmt"
    "os"
    "syscall"
    "bufio"
    "tbox-vmm/hypervisor"
    "tbox-vmm/common/config"
    libconsole "github.com/containerd/console"
    "golang.org/x/crypto/ssh/terminal"
)

const (
    FIFO_SIZE   int = 64

    DATA        uint8 = 0
    IER         uint8 = 1
    IIR         uint8 = 2
    LCR         uint8 = 3
    MCR         uint8 = 4
    LSR         uint8 = 5
    MSR         uint8 = 6
    SCR         uint8 = 7

    DLAB_LOW    uint8 = 0
    DLAB_HIGH   uint8 = 1

    IER_RECV_BIT    uint8 = 0x1
    IER_THR_BIT     uint8 = 0x2
    IER_FIFO_BITS   uint8 = 0x0f

    IIR_FIFO_BITS   uint8 = 0xc0
    IIR_NONE_BIT    uint8 = 0x1
    IIR_THR_BIT     uint8 = 0x2
    IIR_RECV_BIT    uint8 = 0x4

    LCR_DLAB_BIT    uint8 = 0x80

    LSR_DATA_BIT    uint8 = 0x1
    LSR_EMPTY_BIT   uint8 = 0x20
    LSR_IDLE_BIT    uint8 = 0x40

    MCR_LOOP_BIT    uint8 = 0x10

    DEFAULT_INTERRUPT_IDENTIFICATION    uint8 = IIR_NONE_BIT
    DEFAULT_LINE_STATUS                 uint8 = LSR_EMPTY_BIT | LSR_IDLE_BIT
    DEFAULT_LINE_CONTROL                uint8 = 0x3
    DEFAULT_MODEM_CONTROL               uint8 = 0x8
    DEFAULT_MODEM_STATUS                uint8 = 0x20 | 0x10 | 0x80
    DEFAULT_BAUD_DIVISOR                uint16 = 12
)

type SerialIoIface interface {
    Init(name string, vm *LightVMM) error
    Release() error
    ReadRune() (rune, int, error)
    WriteRune(r rune) error
}

type Serial struct {

    Device
    Vm                 *LightVMM
    InterruptIface     hypervisor.InterruptInterface
    InputChannel       chan rune
    IoIface            SerialIoIface
    Mode               string

	// Registers.
    InterruptEnable    uint8
    InterruptIdent     uint8
    LineControl        uint8
    LineStatus         uint8
    ModemControl       uint8
    ModemStatus        uint8
    Scratch            uint8
    Divisor            uint16
}

type SerialStdio struct {
    reader      *bufio.Reader
    oldState    *terminal.State
}

func (stdio *SerialStdio) Init(name string, vm *LightVMM) error {

    var err error

    stdio.oldState, err = terminal.MakeRaw(syscall.Stdin)
    if err != nil {
        return err
    }
    stdio.reader = bufio.NewReader(os.Stdin)

    return nil
}

func (stdio *SerialStdio) Release() error {

    return terminal.Restore(syscall.Stdin, stdio.oldState)
}

func (stdio *SerialStdio) ReadRune() (rune, int, error) {
    return stdio.reader.ReadRune()
}

func (stdio *SerialStdio) WriteRune(r rune) error {
    _, err := os.Stdout.Write([]byte{byte(r)})
    return err
}

type SerialConsole struct {
    master  libconsole.Console
    buf     []byte
}

func (console *SerialConsole) Init(name string, vm *LightVMM) error {
    master, slave, err := libconsole.NewPty()
    if err != nil {
        fmt.Println(err.Error())
        return err
    }

    err = master.SetRaw()
    if err != nil {
        fmt.Println(err.Error())
        master.Close()
        return err
    }

    console.buf = make([]byte, 1)
    console.master = master
    fmt.Printf("%s = %s\n", name, slave)
    vm.log.Info("%s = %s", name, slave)

    return nil
}

func (stdio *SerialConsole) Release() error {

    return nil
}

func (console *SerialConsole) ReadRune() (rune, int, error) {

    n, err := console.master.Read(console.buf)
    if err == nil {
        return rune(console.buf[0]), n, nil
    }

    return rune('?'), 0, err
}

func (console *SerialConsole) WriteRune(r rune) error {

    _, err := console.master.Write([]byte{byte(r)})
    return err
}

func NewSerialIoIface(ioType string) SerialIoIface {

    switch ioType {
    case "stdio":
        return new(SerialStdio)
    case "console":
        return new(SerialConsole)
    default:
        break
    }

    return new(SerialConsole)
}

func (vm *LightVMM) NewSerial(conf *config.VdeviceConfig) (VirtualDeviceIface, error) {

    serial := new(Serial)

    serial.InputChannel = make(chan rune, 256)

    serial.Device.Iomap = IoMap {
        IoRegion{0, 8}: serial,
    }

    serial.InterruptEnable = IER_RECV_BIT
    serial.InterruptIdent  = DEFAULT_INTERRUPT_IDENTIFICATION
    serial.LineControl     = DEFAULT_LINE_CONTROL
    serial.LineStatus      = DEFAULT_LINE_STATUS
    serial.ModemControl    = DEFAULT_MODEM_CONTROL
    serial.ModemStatus     = DEFAULT_MODEM_STATUS
    serial.Scratch         = 0
    serial.Divisor         = DEFAULT_BAUD_DIVISOR

    serial.Base     = hypervisor.Paddr(conf.Base)
    serial.IrqNum   = conf.IrqNum
    serial.Name     = conf.Name

    serial.Vm       = vm
    serial.Mode     = conf.Option

    return serial, serial.SetupInterruptEvent(vm)
}

func (serial *Serial) Attach(vm *LightVMM, busType int) error {

    serial.IoIface  = NewSerialIoIface(serial.Mode)
    err := serial.IoIface.Init(serial.Name, vm)
    if err != nil {
        fmt.Println("serial io interface(",serial.Mode,") init failed")
        panic(err)
    }

    go func() {
        for {
            b, n , err := serial.IoIface.ReadRune()
            if err == nil && n > 0 {
                if !serial.IsLoop() {
                    serial.InputChannel <- b
                    serial.RecvDataInterrupt()
                }
            }
        }
    } ()

    return serial.Device.Attach(vm, busType)
}

func (serial *Serial) Detach(vm *LightVMM) error {

    err := serial.IoIface.Release()
    if err != nil {
        return err
    }
    return serial.Device.Detach(vm)
}


func (serial *Serial) SetupInterruptEvent(vm *LightVMM) error {

    var err error

    serial.InterruptIface, err = vm.hyperVm.RegisterInterrupt(serial.IrqNum)
    if err != nil {
        return err
    }
    return nil
}

func (serial *Serial) IsDLABSet() bool {
    return (serial.LineControl & LCR_DLAB_BIT) != 0
}

func (serial *Serial) IsRecvIntrEnabled() bool {
    return (serial.InterruptEnable & IER_RECV_BIT) != 0
}

func (serial *Serial) IsThrIntrEnabled() bool {
    return (serial.InterruptEnable & IER_THR_BIT) != 0
}

func (serial *Serial) IsLoop() bool {
    return (serial.ModemControl & MCR_LOOP_BIT) != 0
}

func (serial *Serial) AddInterruptBit(bit uint8) {
    serial.InterruptIdent &= ^IIR_NONE_BIT
    serial.InterruptIdent |= bit
}

func (serial *Serial) DeleteInterruptBit(bit uint8) {
    serial.InterruptIdent &= ^bit
    if serial.InterruptIdent == 0 {
        serial.InterruptIdent = IIR_NONE_BIT
    }
}

func (serial *Serial) ThrEmptyInterrupt() {
    if serial.IsThrIntrEnabled() {
        serial.AddInterruptBit(IIR_THR_BIT)
        serial.Interrupt()
    }
}

func (serial *Serial) RecvDataInterrupt() {
    if serial.IsRecvIntrEnabled() {
        serial.AddInterruptBit(IIR_RECV_BIT)
        serial.Interrupt()
    }
    if len(serial.InputChannel) != 0 {
        serial.LineStatus |= LSR_DATA_BIT
    }
}

func (serial *Serial) IirReset() {
    serial.InterruptIdent = DEFAULT_INTERRUPT_IDENTIFICATION
}

func (serial *Serial) Interrupt() {
    serial.Device.Acquire()
    defer serial.Device.Release()
    err := serial.InterruptIface.Interrupt()
    if err != nil {
        serial.Vm.log.Error("serial interrupt error:" + err.Error())
    }
}

func (serial *Serial) Write(offset uint64, size uint, value uint64) error {

    v := uint8(value)

    if uint8(offset) == DLAB_LOW && serial.IsDLABSet() {
        serial.Divisor = (serial.Divisor & 0xff00) | uint16(value)
        return nil
    }
    if uint8(offset) == DLAB_HIGH && serial.IsDLABSet() {
        serial.Divisor = (serial.Divisor & 0x00ff) | (uint16(value) << 8)
        return nil
    }

    switch uint8(offset) {
    case DATA:
        if serial.IsLoop() {
            serial.InputChannel <- rune(v)
            serial.RecvDataInterrupt()
        } else {
            err := serial.IoIface.WriteRune(rune(v))
            if err != nil {
                serial.Vm.log.Error("serial output error:", err.Error())
            }
            serial.ThrEmptyInterrupt()
        }
    case IER:
        serial.InterruptEnable = v & IER_FIFO_BITS
    case LCR:
        serial.LineControl = v
    case MCR:
        serial.ModemControl = v
    case SCR:
        serial.Scratch = v
    }
    return nil
}

func (serial *Serial) Read(offset uint64, size uint) (uint64, error) {

    if uint8(offset) == DLAB_LOW && serial.IsDLABSet() {
        return uint64(uint8(serial.Divisor)), nil
    }
    if uint8(offset) == DLAB_HIGH && serial.IsDLABSet() {
        return uint64(uint8(serial.Divisor >> 8)), nil
    }

    switch uint8(offset) {
    case DATA:
        serial.DeleteInterruptBit(IIR_RECV_BIT)

        select {
        case b := <-serial.InputChannel:
            if len(serial.InputChannel) == 0 {
                serial.LineStatus &= ^LSR_DATA_BIT
            }
            return uint64(b), nil
        default:
            serial.LineStatus &= ^LSR_DATA_BIT
        }

    case IER:
        return uint64(serial.InterruptEnable), nil
    case IIR:
        v := serial.InterruptIdent | IIR_FIFO_BITS
        serial.IirReset()
        return uint64(v), nil
    case LCR:
        return uint64(serial.LineControl), nil
    case MCR:
        return uint64(serial.ModemControl), nil
    case LSR:
        return uint64(serial.LineStatus), nil
    case MSR:
        return uint64(serial.ModemStatus), nil
    case SCR:
        return uint64(serial.Scratch), nil
    }
    return 0, nil
}

