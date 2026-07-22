package hypervisor

import (
	"fmt"
)

// Exit events.
// When running the vcpu (i.e. vcpu.Run()), you should check
// the return value to see if it matches these types. They should
// be handled appropriate and Run() can be called again to resume.
type ExitUnknown struct {
	Code uint32
}

func (exit *ExitUnknown) Error() string {
	return fmt.Sprintf("Unknown exit reason: %d", exit.Code)
}

type ExitMmio struct {
	IoAddr   Paddr
	IoData   *uint64
	IoLength uint32
	IoWrite  bool
}

func (exitmmio *ExitMmio) Addr() Paddr {
	return exitmmio.IoAddr
}

func (exitmmio *ExitMmio) Data() *uint64 {
	return exitmmio.IoData
}

func (exitmmio *ExitMmio) Length() uint {
	return uint(exitmmio.IoLength)
}

func (exitmmio *ExitMmio) IsWrite() bool {
	return exitmmio.IoWrite
}

func (exit *ExitMmio) Error() string {
	if exit.IoWrite {
		return fmt.Sprintf(
			"Memory-mapped write to %08x (length: %d)",
			exit.IoAddr,
			exit.IoLength)
	}
	return fmt.Sprintf(
		"Memory-mapped read from %08x (length: %d)",
		exit.IoAddr,
		exit.IoLength)
}

type ExitPio struct {
	IoPort Paddr
	IoSize uint8
	IoData *uint64
	IoOut  bool
}

func (exitio *ExitPio) Port() Paddr {
	return exitio.IoPort
}

func (exitio *ExitPio) Size() uint {
	return uint(exitio.IoSize)
}

func (exitio *ExitPio) Data() *uint64 {
	return exitio.IoData
}

func (exitio *ExitPio) IsOut() bool {
	return exitio.IoOut
}

func (exit *ExitPio) Error() string {
	if exit.IoOut {
		return fmt.Sprintf(
			"Port out to %04x (size: %d)",
			exit.IoPort,
			exit.IoSize)
	}
	return fmt.Sprintf(
		"Port in from %04x (size: %d)",
		exit.IoPort,
		exit.IoSize)
}

type ExitInternalError struct {
	Code uint32
}

func (exit *ExitInternalError) Error() string {
	return fmt.Sprintf("Internal error: %d", exit.Code)
}

type ExitException struct {
	Exception uint32
	ErrorCode uint32
}

func (exit *ExitException) Error() string {
	return fmt.Sprintf(
		"Exception (exception: %d, error_code: %d)",
		exit.Exception,
		exit.ErrorCode)
}

type ExitDebug struct {
}

func (exit *ExitDebug) Error() string {
	return fmt.Sprintf("Debug exit (single-step)")
}

type ExitShutdown struct {
}

func (exit *ExitShutdown) Error() string {
	return fmt.Sprintf("Shutdown exit")
}
