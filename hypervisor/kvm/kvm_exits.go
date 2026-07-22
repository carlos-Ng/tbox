// Copyright 2014 Google Inc. All rights reserved.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// +build linux
package kvm

/*
#include "kvm_exits.h"
#include <string.h>
*/
import "C"

import (
	"unsafe"
    "tbox-vmm/hypervisor"
)

//export kvmExitMmio
func kvmExitMmio(
	addr C.__u64,
	data *C.__u64,
	length C.__u32,
	write C.int) unsafe.Pointer {

	return unsafe.Pointer(&hypervisor.ExitMmio{
		IoAddr:   hypervisor.Paddr(addr),
		IoData:   (*uint64)(data),
		IoLength: uint32(length),
		IoWrite:  write != C.int(0),
	})
}

//export kvmExitPio
func kvmExitPio(
	port C.__u16,
	size C.__u8,
	data unsafe.Pointer,
	length C.__u32,
	out C.int) unsafe.Pointer {

	return unsafe.Pointer(&hypervisor.ExitPio{
		IoPort: hypervisor.Paddr(port),
		IoSize: uint8(size),
		IoData: (*uint64)(data),
		IoOut:  out != C.int(0),
	})
}

//export kvmExitInternalError
func kvmExitInternalError(
	code C.__u32) unsafe.Pointer {

	return unsafe.Pointer(&hypervisor.ExitInternalError{
		Code: uint32(code),
	})
}

//export kvmExitException
func kvmExitException(
	exception C.__u32,
	error_code C.__u32) unsafe.Pointer {

	return unsafe.Pointer(&hypervisor.ExitException{
		Exception: uint32(exception),
		ErrorCode: uint32(error_code),
	})
}

//export kvmExitUnknown
func kvmExitUnknown(
	code C.__u32) unsafe.Pointer {

	return unsafe.Pointer(&hypervisor.ExitUnknown{
		Code: uint32(code),
	})
}

func (vcpu *Vcpu) GetExitError() error {
	// Handle the error.

	switch C.int(vcpu.kvm.exit_reason) {
	case C.ExitReasonMmio:
		return (*hypervisor.ExitMmio)(C.handle_exit_mmio(vcpu.kvm))
	case C.ExitReasonIo:
		return (*hypervisor.ExitPio)(C.handle_exit_io(vcpu.kvm))
	case C.ExitReasonInternalError:
		return (*hypervisor.ExitInternalError)(C.handle_exit_internal_error(vcpu.kvm))
	case C.ExitReasonException:
		return (*hypervisor.ExitException)(C.handle_exit_exception(vcpu.kvm))
	case C.ExitReasonDebug:
		return &hypervisor.ExitDebug{}
	case C.ExitReasonShutdown:
		return &hypervisor.ExitShutdown{}
	default:
		return (*hypervisor.ExitUnknown)(C.handle_exit_unknown(vcpu.kvm))
	}

	// Unreachable.
	return nil
}
