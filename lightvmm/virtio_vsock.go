/*
当前vsock存在问题:
1. 代码较为混乱，需要整理
2. shutdown未处理flags，所以单向关闭通道会导致整个连接被reset
3. event 队列未处理
*/
package lightvmm

import (
    "sync"
    "net"
    "os"
    "bytes"
    "tbox-vmm/hypervisor"
    "tbox-vmm/common/config"
)

const (
    VSOCK_QUEUE_RX = 0
    VSOCK_QUEUE_TX = 1
    VSOCK_QUEUE_EV = 2
)

const (
    VSOCK_HOST_CID  = 2
    VSOCK_GUEST_CID = 3

    VSOCK_GUEST_PORT = 2021
    VSOCK_HOST_MAX_PORT = 65535
)

var  VSOCK_HOST_PORT_BASE = 1024

const (
    TX_BUF_SIZE = 64 * 1024
)

const (
    VirtioVsockOpNull     = 0
    VirtioVsockOpRequest  = 1
    VirtioVsockOpResponse = 2
    VirtioVsockOpRst      = 3
    VirtioVsockOpShutdown = 4
    VirtioVsockOpRw       = 5
    VirtioVsockOpCreditUpdate  = 6
    VirtioVsockOpCreditRequest = 7
)

const (
    VirtioVsockTypeStream = 1
)

const (
    StateLocalInit    uint = 0x1
    StatePeerInit      = 0x2
    StateEstablished   = 0x4
    StateLocalClosed   = 0x8
    StateKilled        = 0x10
    StatePeerClosedTx  = 0x40
    StatePeerClosedRx  = 0x80
    StateUnknown       = 0x8000
)

const (
    VIRTIO_VSOCK_SHUTDOWN_RCV  = 1
    VIRTIO_VSOCK_SHUTDOWN_SEND = 2
)

const (
    VirtioVsockSrcCidOffset   = 0
    VirtioVsockDstCidOffset   = VirtioVsockSrcCidOffset + 8
    VirtioVsockSrcPortOffset  = VirtioVsockDstCidOffset + 8
    VirtioVsockDstPortOffset  = VirtioVsockSrcPortOffset + 4
    VirtioVsockLenOffset      = VirtioVsockDstPortOffset + 4
    VirtioVsockTypeOffset     = VirtioVsockLenOffset + 4
    VirtioVsockOpOffset       = VirtioVsockTypeOffset + 2
    VirtioVsockFlagsOffset    = VirtioVsockOpOffset + 2
    VirtioVsockBufAllocOffset = VirtioVsockFlagsOffset + 4
    VirtioVsockFwdCntOffset   = VirtioVsockBufAllocOffset + 4
    VirtioVsockHeaderLen      = VirtioVsockFwdCntOffset + 4
)

type VPacketHeader struct {
    SrcCid              uint64
    DstCid              uint64
    SrcPort             uint32
    DstPort             uint32
    Length              uint32
    Type                uint16
    Operation           uint16
    Flags               uint32
    BufAlloc            uint32
    FwdCount            uint32
}

type VSock struct {

    state               uint

    localCid            uint64
    peerCid             uint64
    localPort           uint32
    peerPort            uint32

    ioLock              sync.Mutex
    txBuffer            *bytes.Buffer
    rxBuffer            *bytes.Buffer
    txNotify            chan IoBufferNotification

    bufAlloc            uint32
    fwdCount            uint32
    lastFwdCountToPeer  uint32

    peerBufAlloc        uint32
    peerFwdCount        uint32
    rxCount             uint32

    unixConnector       *net.UnixConn
    device              *VirtIoVsockDevice
}

type IoBufferNotification struct {}

type VSockConnectKey struct {
    localPort   uint32
    peerPort    uint32
}

type VSockMessage struct {
    key         VSockConnectKey
    operation   uint16
}

type VirtIoVsockDevice struct {

	*VirtIoDevice

    socketPath       string
    unixListener     *net.UnixListener

    guestCid         uint64

    rxMessageQueue   chan *VSockMessage
    vsockHashMap     map[VSockConnectKey]*VSock
    vsockMapLock     sync.RWMutex
}

func NewVPacketHeader (header *Ram) *VPacketHeader {

    return &VPacketHeader {
                SrcCid:    header.Get64(VirtioVsockSrcCidOffset),
                DstCid:    header.Get64(VirtioVsockDstCidOffset),
                SrcPort:   header.Get32(VirtioVsockSrcPortOffset),
                DstPort:   header.Get32(VirtioVsockDstPortOffset),
                Length:    header.Get32(VirtioVsockLenOffset),
                Type:      header.Get16(VirtioVsockTypeOffset),
                Operation: header.Get16(VirtioVsockOpOffset),
                BufAlloc:  header.Get32(VirtioVsockBufAllocOffset),
                FwdCount:  header.Get32(VirtioVsockFwdCntOffset),
    }
}

func (vpheader *VPacketHeader) SetVsockHeader(header *Ram) {

    header.Set64(VirtioVsockSrcCidOffset, vpheader.SrcCid)
    header.Set64(VirtioVsockDstCidOffset,vpheader.DstCid)
    header.Set32(VirtioVsockSrcPortOffset, vpheader.SrcPort)
    header.Set32(VirtioVsockDstPortOffset, vpheader.DstPort)
    header.Set32(VirtioVsockLenOffset, vpheader.Length)
    header.Set16(VirtioVsockTypeOffset, vpheader.Type)
    header.Set16(VirtioVsockOpOffset, vpheader.Operation)
    header.Set32(VirtioVsockBufAllocOffset, vpheader.BufAlloc)
    header.Set32(VirtioVsockFwdCntOffset, vpheader.FwdCount)
}


func NewLocalPort() uint32 {

    VSOCK_HOST_PORT_BASE = VSOCK_HOST_PORT_BASE + 1
    return uint32(VSOCK_HOST_PORT_BASE % VSOCK_HOST_MAX_PORT)
}

func NewVsockMessage (
        key VSockConnectKey,
        operation uint16,
) *VSockMessage {

    m := new(VSockMessage)
    m.key       = key
    m.operation = operation

    return m
}

func (vsock *VSock) GetTxVPacketHeader() *VPacketHeader {

    return &VPacketHeader {
                SrcCid:    vsock.peerCid,
                DstCid:    vsock.localCid,
                SrcPort:   vsock.peerPort,
                DstPort:   vsock.localPort,
                Length:    0,
                Flags:     0,
                Type:      VirtioVsockTypeStream,
                BufAlloc:  vsock.peerBufAlloc,
                FwdCount:  vsock.peerFwdCount,
    }
}

func (vsock *VSock) GetRxVPacketHeader() *VPacketHeader {

    return &VPacketHeader {
                SrcCid:    vsock.localCid,
                DstCid:    vsock.peerCid,
                SrcPort:   vsock.localPort,
                DstPort:   vsock.peerPort,
                Length:    0,
                Flags:     0,
                Type:      VirtioVsockTypeStream,
                BufAlloc:  TX_BUF_SIZE,
                FwdCount:  vsock.fwdCount,
    }
}

func (vsock *VSock) PeerNeedCreditUpdate() bool {

    freeBuf := TX_BUF_SIZE - (vsock.fwdCount - vsock.lastFwdCountToPeer)
    return (freeBuf < 1024)
}

func (vsock *VSock) NeedCreditUpdateFromPeer() bool {

    return (vsock.PeerAvailCredit() == 0)
}

func (vsock *VSock) PeerAvailCredit() uint32 {

    return vsock.peerBufAlloc - (vsock.rxCount - vsock.peerFwdCount)
}

func (vsock *VSock) VsockRxProcess(vpheader *VPacketHeader, buf *VirtioBuffer) {

    switch vpheader.Operation {
    case VirtioVsockOpRw:
        if vsock.state != StateEstablished {
            vsock.device.Vm.log.Debug("vsock.state != StateEstablished")
            vpheader.Operation = VirtioVsockOpRst
            return
        }

        if vsock.NeedCreditUpdateFromPeer() {
            vsock.lastFwdCountToPeer = vsock.fwdCount
            vpheader.Operation = VirtioVsockOpCreditRequest
            return
        }

        mbuf := make([]byte, vsock.PeerAvailCredit())
        vsock.ioLock.Lock()
        nReadBytes, err := vsock.rxBuffer.Read(mbuf)
        vsock.ioLock.Unlock()
        if err != nil {
            vsock.device.Vm.log.Error("read buffer failed: %s", err.Error())
            vpheader.Operation = VirtioVsockOpRst
            vsock.lastFwdCountToPeer = vsock.fwdCount
            return
        }

        buf.CopyIn(VirtioVsockHeaderLen, mbuf[:nReadBytes])

        vpheader.Length = uint32(nReadBytes)
        vsock.rxCount += vpheader.Length
        vsock.lastFwdCountToPeer = vsock.fwdCount

    case VirtioVsockOpCreditUpdate:
        vsock.lastFwdCountToPeer = vsock.fwdCount
    case VirtioVsockOpRequest:
    case VirtioVsockOpRst:

        key := VSockConnectKey {
                    localPort: vsock.localPort,
                    peerPort:  vsock.peerPort,
                }

        vsock.device.RemoveVsockConnect(key)
        vsock.CloseVsock()
    default:
        vsock.device.Vm.log.Debug("RxProcess.Operation = ", vpheader.Operation)
    }
}

func (vsock *VSock) RxBufferProcess() {

    buf := make([]byte, TX_BUF_SIZE)

    key := VSockConnectKey {
                localPort: vsock.localPort,
                peerPort:  vsock.peerPort,
                }

    for {
        if vsock.state != StateEstablished {
            vsock.device.Vm.log.Debug("vsock.state != StateEstablished")
            break
        }
        n, err := vsock.unixConnector.Read(buf)
        if err != nil {
            vsock.device.SendVsockMessage(key, VirtioVsockOpRst)
            break
        }

        vsock.ioLock.Lock()
        vsock.rxBuffer.Write(buf[:n])
        vsock.ioLock.Unlock()

        // 
        // notice:
        // if vsock.rxBuffer.Len > n, In this case, vsock.rxBuffer has data.
        // if send vsock message, then rxBuffer can read two times.
        //

        if vsock.rxBuffer.Len() <= n {
            vsock.device.SendVsockMessage(key, VirtioVsockOpRw)
        }
    }
}

func (vsock *VSock) VsockTxProcess(vpheader *VPacketHeader, buf *VirtioBuffer) uint {

    vsock.peerBufAlloc = vpheader.BufAlloc
    vsock.peerFwdCount = vpheader.FwdCount

    switch vsock.state {
    case StateEstablished:
        switch vpheader.Operation {
        case VirtioVsockOpRw:

            mbuf := buf.Map(VirtioVsockHeaderLen, int(vpheader.Length))
            vsock.ioLock.Lock()
            nWriteBytes, err := vsock.txBuffer.Write(mbuf)
            if err != nil {
                vsock.device.Vm.log.Error("vsock.txBuffer.Write error: %s", err.Error())
                vsock.ioLock.Unlock()
                vsock.state = StateKilled
                return VirtioVsockOpRst
            }
            vsock.ioLock.Unlock()
            vsock.fwdCount += uint32(nWriteBytes)
            vsock.txNotify <- IoBufferNotification{}

            if vsock.PeerNeedCreditUpdate() {
                return VirtioVsockOpCreditUpdate
            }
            return VirtioVsockOpNull

        case VirtioVsockOpShutdown:
            vsock.device.Vm.log.Debug("VsockTxProcess::VirtioVsockOpShutdown")
            vsock.state = StateKilled
            return VirtioVsockOpRst
        case VirtioVsockOpCreditRequest:
            vsock.device.Vm.log.Debug("VsockTxProcess::VirtioVsockOpCreditRequest")
            return VirtioVsockOpCreditUpdate
        }
    case StateLocalInit:
        if vpheader.Operation == VirtioVsockOpResponse {
            vsock.state = StateEstablished
            go vsock.RxBufferProcess()
            go vsock.TxBufferProcess()

            return VirtioVsockOpNull
        }
    case StateKilled:
        vsock.device.Vm.log.Debug("vsock state = StateKilled")
        return VirtioVsockOpRst
    default:
        vsock.device.Vm.log.Debug("unknown vsock.state = ", vsock.state)
    }

    return VirtioVsockOpNull
}

func (vsock *VSock) TxBufferProcess() {

    buf := make([]byte, TX_BUF_SIZE)

    for _ = range vsock.txNotify {
        if vsock.state == StateEstablished {

            bufLen := vsock.txBuffer.Len()
            for bufLen > 0 {

                vsock.ioLock.Lock()
                nReadBytes, err := vsock.txBuffer.Read(buf)
                if err != nil {
                    vsock.state = StateKilled
                    vsock.ioLock.Unlock()
                    break
                }
                vsock.ioLock.Unlock()

                nWriteBytes, err := vsock.unixConnector.Write(buf[:nReadBytes])
                if err != nil {
                    vsock.state = StateKilled
                    break
                }
                if nWriteBytes != nReadBytes {
                    vsock.state = StateKilled
                    break
                }
                bufLen = bufLen - nWriteBytes
            }
        } else {
            break
        }
    }
}

func (vsock *VSock) CloseVsock() {

    vsock.state = StateKilled
    vsock.unixConnector.Close()

    select {
    case vsock.txNotify <-IoBufferNotification{}:
    default:
        close(vsock.txNotify)
    }
}

func NewVsockLocal(
        localCid uint64,
        peerCid  uint64,
        localPort uint32,
        peerPort  uint32,
        bufAlloc uint32,
        fwdCount uint32,
        conn *net.UnixConn,
) *VSock {

    return &VSock {
                state:        StateLocalInit,
                localCid:     localCid,
                peerCid:      peerCid,
                localPort:    localPort,
                peerPort:     peerPort,
                peerBufAlloc: 0,
                peerFwdCount: 0,
                txBuffer:     new(bytes.Buffer),
                rxBuffer:     new(bytes.Buffer),
                txNotify:     make(chan IoBufferNotification),
                bufAlloc:     bufAlloc,
                fwdCount:     fwdCount,
                rxCount:      0,
                lastFwdCountToPeer: 0,
                unixConnector: conn,
    }
}

func (device *VirtIoVsockDevice) AddVsockConnect(
        key VSockConnectKey,
        vsock *VSock) {

    device.vsockMapLock.Lock()
    defer device.vsockMapLock.Unlock()

    device.vsockHashMap[key] = vsock
}

func (device *VirtIoVsockDevice) RemoveVsockConnect(key VSockConnectKey) {

    device.vsockMapLock.Lock()
    defer device.vsockMapLock.Unlock()

    delete(device.vsockHashMap, key)
}

func (device *VirtIoVsockDevice) GetVsockConnect(
        key VSockConnectKey,
) (*VSock, error) {

    device.vsockMapLock.RLock()
    defer device.vsockMapLock.RUnlock()

    vsock, ok := device.vsockHashMap[key]
    if ok {
        return vsock, nil
    }

    return nil, ErrNotFoundVsockKey
}

func (device *VirtIoVsockDevice) SendResetMessage (
        key VSockConnectKey,
) {
    device.SendVsockMessage(key, VirtioVsockOpRst)
}

func (device *VirtIoVsockDevice) SendVsockMessage (
        key VSockConnectKey,
        operation uint16,
) {
    message := NewVsockMessage(
                    key,
                    operation,
                    )
    device.WriteRxMessageQueue(message)
}

func (device *VirtIoVsockDevice) ProcessRx(vchannel *VirtioChannel) error {

    for buf := range vchannel.incoming {

        header := &Ram{buf.Map(0, VirtioVsockHeaderLen)}
        if header.Size() < VirtioVsockHeaderLen {
            device.Vm.log.Info("device.RxBufferProcess header.Size() too small")
            vchannel.outgoing <- buf
            continue
        }

        message := device.PeekRxMessageQueue()

        vsock, err := device.GetVsockConnect(message.key)
        if err == ErrNotFoundVsockKey {

            if message.operation == VirtioVsockOpRst {
                vpheader := &VPacketHeader {
                                SrcCid: VSOCK_HOST_CID,
                                DstCid: VSOCK_GUEST_CID,
                                SrcPort: message.key.localPort,
                                DstPort: message.key.peerPort,
                                Length: 0,
                                Type: VirtioVsockTypeStream,
                                Operation: VirtioVsockOpRst,
                                Flags: 0,
                                BufAlloc: 0,
                                FwdCount: 0,
                            }
                vpheader.SetVsockHeader(header)
            }
        } else {
            vpheader := vsock.GetRxVPacketHeader()
            vpheader.Operation = message.operation
            vsock.VsockRxProcess(vpheader, buf)
            vpheader.SetVsockHeader(header)
        }

        vchannel.outgoing <- buf
    }

    return nil
}

func (device *VirtIoVsockDevice) ProcessTx(vchannel *VirtioChannel) error {

    for buf := range vchannel.incoming {

        header := &Ram{buf.Map(0, VirtioVsockHeaderLen)}
        if header.Size() < VirtioVsockHeaderLen {
            vchannel.outgoing <- buf
            continue
        }

        if header.Get16(VirtioVsockTypeOffset) != VirtioVsockTypeStream {
            vchannel.outgoing <- buf
            continue
        }

        if header.Get64(VirtioVsockDstCidOffset) != VSOCK_HOST_CID {
            vchannel.outgoing <- buf
            continue
        }

        vpheader := NewVPacketHeader(header)
        key := VSockConnectKey {
                    localPort: vpheader.DstPort,
                    peerPort:  vpheader.SrcPort,
                }
        vsock, err := device.GetVsockConnect(key)
        if err == ErrNotFoundVsockKey {
            device.SendResetMessage(key)
        } else {

            if vpheader.Operation == VirtioVsockOpRst {
                device.SendResetMessage(key)
                vchannel.outgoing <- buf
                continue
            }

            op := vsock.VsockTxProcess(vpheader, buf)
            switch op {
            case VirtioVsockOpRst:
                device.SendResetMessage(key)
            case VirtioVsockOpCreditUpdate:
                device.SendVsockMessage(key, VirtioVsockOpCreditUpdate)
            default:
                device.Vm.log.Debug("vsock.VsockTxProcess return op: %v", op)
            }
        }
        vchannel.outgoing <- buf
    }

    return nil
}

func (device *VirtIoVsockDevice) ProcessEvent(vchannel *VirtioChannel) error {

    for buf := range vchannel.incoming {

        header := &Ram{buf.Map(0, 4)}
        if header.Size() < 4 {
            vchannel.outgoing <- buf
            continue
        }

//        vchannel.outgoing <- buf
    }

    return nil
}


func (device *VirtIoVsockDevice) PeekRxMessageQueue() *VSockMessage {

    var m *VSockMessage

    select {
    case m = <-device.rxMessageQueue:
    }
    return m
}

func (device *VirtIoVsockDevice) WriteRxMessageQueue(message *VSockMessage) {

    //
    // if channel has fulled, wait channel?
    //
    device.rxMessageQueue <- message
}


func (device *VirtIoVsockDevice) Attach(vm *LightVMM, busType int) error {

    os.Remove(device.socketPath)
    unixAddr, err := net.ResolveUnixAddr("unix", device.socketPath)
    if err != nil {
        device.Vm.log.Error("net.ResolveUnixAddr error:", err.Error())
        return err
    }
    device.unixListener, err = net.ListenUnix("unix", unixAddr)
    if err != nil {
        device.Vm.log.Error("net.ListenUnix error:", err.Error())
        return err
    }

    go func() {

        for {
            connect, err := device.unixListener.AcceptUnix()
            if err != nil {
                device.Vm.log.Error("unix socket accept failed:", err.Error())
                continue
            }

            vsock := NewVsockLocal(
                        VSOCK_HOST_CID,
                        VSOCK_GUEST_CID,
                        NewLocalPort(),
                        device.Vm.vmConfig.VsockPort,
                        TX_BUF_SIZE,
                        0,
                        connect,
                        )

            vsock.device = device

            key := VSockConnectKey {
                    localPort: vsock.localPort,
                    peerPort:  vsock.peerPort,
                    }

            device.AddVsockConnect(key, vsock)

            device.SendVsockMessage(key, VirtioVsockOpRequest)
        }
    } ()

    device.Config.GrowTo(8)
    device.Config.Set64(0, device.guestCid)

    go device.ProcessRx(device.Channels[VSOCK_QUEUE_RX])
    go device.ProcessTx(device.Channels[VSOCK_QUEUE_TX])
    go device.ProcessEvent(device.Channels[VSOCK_QUEUE_EV])

    return device.VirtIoDevice.Attach(vm, busType)
}

func (vm *LightVMM) NewVirtIoVsockDevice(conf *config.VdeviceConfig) (VirtualDeviceIface, error) {

    virtioDevice, err := vm.NewVirtIoDevice(
                            conf.Name,
                            VirtioTypeVsock,
                            hypervisor.Paddr(conf.Base),
                            conf.IrqNum,
                            256,
                            )
    if err != nil {
        return nil, err
    }

    virtioDevice.Channels[VSOCK_QUEUE_RX] = virtioDevice.NewVirtioChannel(0, 256)
    virtioDevice.Channels[VSOCK_QUEUE_TX] = virtioDevice.NewVirtioChannel(1, 256)
    virtioDevice.Channels[VSOCK_QUEUE_EV] = virtioDevice.NewVirtioChannel(2, 256)

    virtioDevice.SetFeatures(VirtioFInOrder)

    return &VirtIoVsockDevice{
                VirtIoDevice: virtioDevice,
                socketPath: vm.vmConfig.VsockPath,
                guestCid:   VSOCK_GUEST_CID,
                rxMessageQueue: make(chan *VSockMessage, 256),
                vsockHashMap: make(map[VSockConnectKey]*VSock, 0),
        }, nil
}

