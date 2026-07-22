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
#include <linux/kvm.h>

// IOCTL calls.
const int IoctlIoEventFd = KVM_IOEVENTFD;

// from LightVMM
const int IoctlIrqFd = KVM_IRQFD;

// IOCTL flags.
const int IoctlIoEventFdFlagPio = KVM_IOEVENTFD_FLAG_PIO;
const int IoctlIoEventFdFlagDatamatch = KVM_IOEVENTFD_FLAG_DATAMATCH;
const int IoctlIoEventFdFlagDeassign = KVM_IOEVENTFD_FLAG_DEASSIGN;
*/
import "C"

import (
	"syscall"
	"unsafe"
    "tbox-vmm/hypervisor"
)

type BoundEventFd struct {

	// Our system eventfd.
	*EventFd

	// Our VM reference.
	*Vm

	// Address information.
	paddr  hypervisor.Paddr
	size   uint
	is_pio bool

	// Value information.
	has_value bool
	value     uint64
}

// from LightVMM
type IrqChipEventFd struct {

    *EventFd
    *Vm
    gsi int
}

func (vm *Vm) SetEventFd(
	eventfd *EventFd,
	paddr hypervisor.Paddr,
	size uint,
	is_pio bool,
	unbind bool,
	has_value bool,
	value uint64) error {

	var ioeventfd C.struct_kvm_ioeventfd
	ioeventfd.addr = C.__u64(paddr)
	ioeventfd.len = C.__u32(size)
	ioeventfd.fd = C.__s32(eventfd.Fd())
	ioeventfd.datamatch = C.__u64(value)

	if is_pio {
		ioeventfd.flags |= C.__u32(C.IoctlIoEventFdFlagPio)
	}
	if unbind {
		ioeventfd.flags |= C.__u32(C.IoctlIoEventFdFlagDeassign)
	}
	if has_value {
		ioeventfd.flags |= C.__u32(C.IoctlIoEventFdFlagDatamatch)
	}

	// Bind / unbind the eventfd.
	_, _, e := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(vm.fd),
		uintptr(C.IoctlIoEventFd),
		uintptr(unsafe.Pointer(&ioeventfd)))
	if e != 0 {
		return e
	}

	// Success.
	return nil
}


func (vm *Vm) NewBoundEventFd(
	paddr hypervisor.Paddr,
	size uint,
	is_pio bool,
	has_value bool,
	value uint64) (*BoundEventFd, error) {

	// Create our system eventfd.
	eventfd, err := NewEventFd()
	if err != nil {
		return nil, err
	}

	// Bind the eventfd.
	err = vm.SetEventFd(
		eventfd,
		paddr,
		size,
		is_pio,
		false,
		has_value,
		value)
	if err != nil {
		eventfd.Close()
		return nil, err
	}

	// Return our bound event.
	return &BoundEventFd{
		EventFd:   eventfd,
		Vm:        vm,
		paddr:     paddr,
		size:      size,
		is_pio:    is_pio,
		has_value: has_value,
		value:     value,
	}, nil
}

func (vm *Vm) RegisterFastMMIO(
        paddr hypervisor.Paddr,
        size  uint,
        value uint64,
) (hypervisor.FastMMIOInterface, error) {

    fd, err := vm.NewBoundEventFd(paddr, size, false, true, value)
    if err != nil {
        return nil, err
    }

    return fd, nil
}

func (fd *BoundEventFd) Wait() (uint64, error) {

    return fd.EventFd.Wait()
}

func (fd *BoundEventFd) Close() error {

	// Unbind the event.
	err := fd.Vm.SetEventFd(
		fd.EventFd,
		fd.paddr,
		fd.size,
		fd.is_pio,
		true,
		fd.has_value,
		fd.value)
	if err != nil {
		return err
	}

	// Close the eventfd.
	return fd.Close()
}

func (vm *Vm) SetIrqFd(
	eventfd *EventFd,
	gsi int,
    assign bool) error {

	var kvmirqfd C.struct_kvm_irqfd

	kvmirqfd.fd = C.__u32(eventfd.Fd())
    kvmirqfd.gsi = C.__u32(gsi)

    if assign {
        kvmirqfd.flags = C.__u32(0)
    } else {
        kvmirqfd.flags = C.KVM_IRQFD_FLAG_DEASSIGN
    }

	// Bind / unbind the irqfd.
	_, _, e := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(vm.fd),
		uintptr(C.IoctlIrqFd),
		uintptr(unsafe.Pointer(&kvmirqfd)))
	if e != 0 {
		return e
	}

	// Success.
	return nil
}

func (vm *Vm) NewIrqFd(gsi int) (*IrqChipEventFd, error) {

	// Create our system eventfd.
	eventfd, err := NewEventFd()
	if err != nil {
		return nil, err
	}

    err = vm.SetIrqFd(eventfd, gsi, true)
    if err != nil {
        eventfd.Close()
        return nil, err
    }

    return &IrqChipEventFd {
            EventFd: eventfd,
            Vm:  vm,
            gsi: gsi,
            }, nil
}

func (vm *Vm) NewIrqFdNonBlock(gsi int) (*IrqChipEventFd, error) {

	// Create our system eventfd.
	eventfd, err := NewEventFdNonBlock()
	if err != nil {
		return nil, err
	}

    err = vm.SetIrqFd(eventfd, gsi, true)
    if err != nil {
        eventfd.Close()
        return nil, err
    }

    return &IrqChipEventFd {
            EventFd: eventfd,
            Vm:  vm,
            gsi: gsi,
            }, nil
}

func (vm *Vm) RegisterInterrupt(irq int) (hypervisor.InterruptInterface, error) {

    fd, err := vm.NewIrqFd(irq)
    if err != nil {
        return nil, err
    }

    return fd, nil
}

func (fd *IrqChipEventFd) Interrupt() error {

   _, err := syscall.Write(fd.EventFd.Fd(), []byte{1,0,0,0,0,0,0,0})
    if err != nil {
        return err
    }

    return nil
}

func (fd *IrqChipEventFd) Close() error {

    err := fd.Vm.SetIrqFd(fd.EventFd, fd.gsi, false)
    if err != nil {
        return err
    }
    return fd.Close()
}
