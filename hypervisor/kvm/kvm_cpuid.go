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

package kvm

/*
#include <linux/kvm.h>
#include "kvm_cpuid.h"

const int IoctlGetSupportedCpuid = KVM_GET_SUPPORTED_CPUID;
const int IoctlSetCpuid = KVM_SET_CPUID2;
const int IoctlGetCpuid = KVM_GET_CPUID2;
*/
import "C"

import (
	"syscall"
	"unsafe"
    "tbox-vmm/hypervisor"
)

type Cpuid struct {
	Function uint32 `json:"function"`
	Index    uint32 `json:"index"`
	Flags    uint32 `json:"flags"`

	EAX uint32
	EBX uint32
	ECX uint32
	EDX uint32
}

func supportedCpuid(fd int) ([]Cpuid, error) {

	// Initialize our cpuid data.
	cpuidData := make([]byte, hypervisor.PageSize, hypervisor.PageSize)
	cpuids := make([]Cpuid, 0, 0)
	C.cpuid_init(unsafe.Pointer(&cpuidData[0]), hypervisor.PageSize)

	for {
		_, _, e := syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(fd),
			uintptr(C.IoctlGetSupportedCpuid),
			uintptr(unsafe.Pointer(&cpuidData[0])))

		if e == syscall.ENOMEM {
			// The nent field will now have been
			// adjusted, and we can run it again.
			continue
		} else if e != 0 {
			return nil, e
		}

		// We're good!
		break
	}

	// Extract each function.
	for i := 0; ; i += 1 {
		// Is there a valid function?
		var function C.__u32
		var index C.__u32
		var flags C.__u32
		var eax C.__u32
		var ebx C.__u32
		var ecx C.__u32
		var edx C.__u32

		e := C.cpuid_get(
			unsafe.Pointer(&cpuidData[0]),
			C.int(i),
			&function,
			&index,
			&flags,
			&eax,
			&ebx,
			&ecx,
			&edx)

		// Any left?
		if e != 0 {
			break
		}

		// Add this MSR.
		cpuids = append(cpuids, Cpuid{
			Function: uint32(function),
			Index:    uint32(index),
			Flags:    uint32(flags),
			EAX:      uint32(eax),
			EBX:      uint32(ebx),
			ECX:      uint32(ecx),
			EDX:      uint32(edx)})
	}

	// Done.
	return cpuids, nil
}

func nativeCpuid(function uint32) Cpuid {

	var eax C.__u32
	var ebx C.__u32
	var ecx C.__u32
	var edx C.__u32

	// Query our native function.
	C.cpuid_native(C.__u32(function), &eax, &ebx, &ecx, &edx)

	// Transform.
	return Cpuid{
		Function: function,
		EAX:      uint32(eax),
		EBX:      uint32(ebx),
		ECX:      uint32(ecx),
		EDX:      uint32(edx)}
}


func defaultCpuid(fd int) ([]Cpuid, error) {

	// Get the supported cpuids.
	cpuids, err := supportedCpuid(fd)
	if err != nil {
		return nil, err
	}

	// Change the vendor & feature bits.
	result := make([]Cpuid, 0, len(cpuids))
	for _, cpuid := range cpuids {

        switch cpuid.Function {
        case 0:
			native_cpuid := nativeCpuid(cpuid.Function)
            cpuid.Index = native_cpuid.Index
			cpuid.EBX = native_cpuid.EBX
			cpuid.ECX = native_cpuid.ECX
			cpuid.EDX = native_cpuid.EDX
        case 1:
			native_cpuid := nativeCpuid(cpuid.Function)
			cpuid.EAX = native_cpuid.EAX
			cpuid.EBX = 8 << 8
            cpuid.ECX &= ^uint32(1 << 2)
            cpuid.ECX &= ^uint32(1 << 3)
            cpuid.ECX &= ^uint32(1 << 4)
            cpuid.ECX &= ^uint32(1 << 5)
            cpuid.ECX &= ^uint32(1 << 6)
            cpuid.ECX &= ^uint32(1 << 7)
            cpuid.ECX &= ^uint32(1 << 8)
            cpuid.ECX &= ^uint32(1 << 10)
            cpuid.ECX &= ^uint32(1 << 11)
            cpuid.ECX &= ^uint32(1 << 12)
            cpuid.ECX &= ^uint32(1 << 14)
            cpuid.ECX &= ^uint32(1 << 15)
            cpuid.ECX &= ^uint32(1 << 22)
            cpuid.ECX &= ^uint32(1 << 27)
            cpuid.ECX |= (1 << 31)              // set hypervisor bit and tell cpu run in hypervisor.
            cpuid.ECX |= (1 << 24)              // TSC deadline timer
			cpuid.EDX |= (1 << 9)
			cpuid.EDX |= (1 << 12)              // enable MTRR features
            cpuid.EDX &= ^uint32(1 << 18)
            cpuid.EDX &= ^uint32(1 << 21)
            cpuid.EDX &= ^uint32(1 << 22)
            cpuid.EDX &= ^uint32(1 << 27)
            cpuid.EDX &= ^uint32(1 << 29)
            cpuid.EDX &= ^uint32(1 << 31)
        case 0xb:
//			native_cpuid := nativeCpuid(cpuid.Function)
//            cpuid.Index = native_cpuid.Index
//            cpuid.Flags = native_cpuid.Flags
            cpuid.EAX = 0
            cpuid.EBX = 0
            cpuid.ECX = 0
            // cpuid.EDX = cpuid.Index
            switch cpuid.Index {
            case 0:
                    cpuid.EAX = 0
                    cpuid.EBX = 1               // one core
                    cpuid.ECX = 1               // thread level
            case 1:
                    cpuid.EAX = 7               // LEAFBH_INDEX1_APICID
                    cpuid.EBX = 1               // cpu count
                    cpuid.ECX = cpuid.Index
                    cpuid.ECX |= (2 << 8)       // core level
            }
        case 0x1f:
            // cpuid.EDX = cpuid.Index
        case 0x80000001:
			// Mask our NX support.
			// FIXME: This seems to cause the system
			// to freeze up during boot. I'm not sure
			// why NX support would do that, but it's
			// a mystery that should be solved soon.
			// cpuid.EDX &= ^uint32(1 << 20)
            cpuid.ECX &=^uint32(1 << 8)
            cpuid.EDX &=^uint32(1 << 26)
        case 0x80000002:                        // set cpu model name = "TBOX Virtual CPU version 1.0"
            cpuid.EAX = 0x584f4254              // hex dump command: hexdump -v -e '4/4 "%08x "' -e '"\n"'
			cpuid.EBX = 0x72695620
			cpuid.ECX = 0x6c617574
			cpuid.EDX = 0x55504320
        case 0x80000003:
			cpuid.EAX = 0x72657620
			cpuid.EBX = 0x6e6f6973
			cpuid.ECX = 0x302e3120
			cpuid.EDX = 0x0
        case 0x80000004:
			cpuid.EAX = 0
			cpuid.EBX = 0
			cpuid.ECX = 0
			cpuid.EDX = 0
        case 0x80000008:
            cpuid.EAX = (cpuid.EAX & 0xffffff00) | (40 & 0xff)      // set phys bits = 40
        case 0x40000001:
            cpuid.EAX &= ^uint32(1 << 14)                           // close async pf
        }

		result = append(result, cpuid)
	}

	return result, nil
}

func (vcpu *Vcpu) SetCpuid(cpuids []Cpuid) error {

	// Initialize our cpuid data.
	cpuidData := make([]byte, hypervisor.PageSize, hypervisor.PageSize)
	for i, cpuid := range cpuids {
		e := C.cpuid_set(
			unsafe.Pointer(&cpuidData[0]),
			C.int(hypervisor.PageSize),
			C.int(i),
			C.__u32(cpuid.Function),
			C.__u32(cpuid.Index),
			C.__u32(cpuid.Flags),
			C.__u32(cpuid.EAX),
			C.__u32(cpuid.EBX),
			C.__u32(cpuid.ECX),
			C.__u32(cpuid.EDX))
		if e != 0 {
			return syscall.Errno(e)
		}
	}

	// Set our vcpuid.
	_, _, e := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(vcpu.fd),
		uintptr(C.IoctlSetCpuid),
		uintptr(unsafe.Pointer(&cpuidData[0])))
	if e != 0 {
		return e
	}

	// We're good.
	vcpu.cpuid = cpuids
	return nil
}

func (vcpu *Vcpu) GetCpuid() ([]Cpuid, error) {
	// This is super annoying. If we are querying
	// capabilities, then it expects us to give the
	// size of the buffer we pass, and it will say ENOMEM
	// if have too many entries. On the other hand, if
	// we are calling GET_CPUID2, then it expects us to
	// pass zero and will only adjust nent after it gives
	// us E2BIG as a result. How dumb is that?
	// Anyways, all this lead to just caching the thing.
	return vcpu.cpuid, nil
}
