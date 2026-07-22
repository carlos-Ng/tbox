package lightvmm

import (
    "errors"
)

var ErrInvalidParameter   error = errors.New("invalid parameter")
var ErrOutOfMemory        error = errors.New("out of memory")
var ErrInvalidKernel      error = errors.New("invalid kernel")
var ErrNotFoundBusAddr    error = errors.New("not found bus address")
var ErrUnknownBusType     error = errors.New("unknown bus type")
var ErrUnknownMMIOReg     error = errors.New("unknown MMIO register")
var ErrDevideStatus       error = errors.New("unknown device status")
var ErrNotFoundVChannel   error = errors.New("not found vchannel")
var ErrNotFoundMemRegion  error = errors.New("not found memory region")
var ErrNotFoundShm        error = errors.New("not found share memory region")
var ErrInvalidQueueSize   error = errors.New("invalid virtio queue size")
var ErrNotFoundVsockKey   error = errors.New("not found vsock key")
var ErrMapDAXWindow       error = errors.New("map dax window error")
var ErrMemRegionOverlaps  error = errors.New("memory region overlaps")
var ErrGuestShutdown      error = errors.New("guest OS shutdown")
var ErrVcpuExcept         error = errors.New("vcpu except exit")
var ErrVcpuNotAttach      error = errors.New("vcpu not attach")
var ErrVcpuExitNoReason   error = errors.New("vcpu exit no reason")
var ErrVcpuExitUnknown    error = errors.New("vcpu exit unknown")
