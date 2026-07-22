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

// +build linux i386 amd64
package kvm

/*
#define type _type
#include <linux/kvm.h>
#include <string.h>

// VCPU Ioctls.
const int IoctlGetRegs = KVM_GET_REGS;
const int IoctlSetRegs = KVM_SET_REGS;
const int IoctlGetSRegs = KVM_GET_SREGS;
const int IoctlSetSRegs = KVM_SET_SREGS;

// VM Ioctls.
const int IoctlSetIdentityMapAddr = KVM_SET_IDENTITY_MAP_ADDR;
const int IoctlSetTssAddr = KVM_SET_TSS_ADDR;

// Helper: see the comment in refreshSRegs().
void clear_interrupt_bitmap(struct kvm_sregs *sregs) {
    memset(sregs->interrupt_bitmap, 0, sizeof(sregs->interrupt_bitmap));
}
*/
import "C"

import (
	"log"
	"syscall"
	"unsafe"
    "tbox-vmm/hypervisor"
)

func (vcpu *Vcpu) refreshRegs(dirty bool) error {
	// Ensure that our registers are up-to-date.
	// NOTE: We don't use the sync registers capability
	// which will expose the registers via the shared page.
	// We don't really manipulate the registers often
	// beyond the bootloader, so there's really no sense
	// having the checks for dirty registers, etc.
	if !vcpu.regs_cached {
		_, _, e := syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(vcpu.fd),
			uintptr(C.IoctlGetRegs),
			uintptr(unsafe.Pointer(&vcpu.regs)))
		if e != 0 {
			return e
		}
		vcpu.regs_cached = true
	}

	if dirty {
		vcpu.regs_dirty = true
	}
	return nil
}

func (vcpu *Vcpu) flushRegs() error {
	// Ensure that our registers are up-to-date.
	if vcpu.regs_dirty {
		_, _, e := syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(vcpu.fd),
			uintptr(C.IoctlSetRegs),
			uintptr(unsafe.Pointer(&vcpu.regs)))
		if e != 0 {
			return e
		}
		vcpu.regs_dirty = false
	}

	vcpu.regs_cached = false
	return nil
}

func (vcpu *Vcpu) refreshSRegs(dirty bool) error {
	// Ensure that our special registers are up-to-date.
	if !vcpu.sregs_cached {
		_, _, e := syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(vcpu.fd),
			uintptr(C.IoctlGetSRegs),
			uintptr(unsafe.Pointer(&vcpu.sregs)))
		if e != 0 {
			return e
		}
		vcpu.sregs_cached = true

		// We never attempt to inject an interrupt via
		// the interrupt_bitmap mechanism. We handle that
		// via other state functions and explicitly.
		C.clear_interrupt_bitmap(&vcpu.sregs)
	}

	if dirty {
		vcpu.sregs_dirty = true
	}
	return nil
}

func (vcpu *Vcpu) flushSRegs() error {
	// Ensure that our registers are up-to-date.
	if vcpu.sregs_dirty {
		_, _, e := syscall.Syscall(
			syscall.SYS_IOCTL,
			uintptr(vcpu.fd),
			uintptr(C.IoctlSetSRegs),
			uintptr(unsafe.Pointer(&vcpu.sregs)))
		if e != 0 {
			return e
		}
		vcpu.sregs_dirty = false
	}

	vcpu.sregs_cached = false
	return nil
}

func (vcpu *Vcpu) flushAllRegs() error {
	// Flush all registers.
	err := vcpu.flushSRegs()
	if err != nil {
		return err
	}
	return vcpu.flushRegs()
}

func (vcpu *Vcpu) SetRegister(reg hypervisor.Register, val hypervisor.RegisterValue) error {
	err := vcpu.refreshRegs(true)
	if err != nil {
		return err
	}

	switch reg {
	case hypervisor.RAX:
		vcpu.regs.rax = C.__u64(val)
	case hypervisor.RBX:
		vcpu.regs.rbx = C.__u64(val)
	case hypervisor.RCX:
		vcpu.regs.rcx = C.__u64(val)
	case hypervisor.RDX:
		vcpu.regs.rdx = C.__u64(val)
	case hypervisor.RSI:
		vcpu.regs.rsi = C.__u64(val)
	case hypervisor.RDI:
		vcpu.regs.rdi = C.__u64(val)
	case hypervisor.RSP:
		vcpu.regs.rsp = C.__u64(val)
	case hypervisor.RBP:
		vcpu.regs.rbp = C.__u64(val)
	case hypervisor.R8:
		vcpu.regs.r8 = C.__u64(val)
	case hypervisor.R9:
		vcpu.regs.r9 = C.__u64(val)
	case hypervisor.R10:
		vcpu.regs.r10 = C.__u64(val)
	case hypervisor.R11:
		vcpu.regs.r11 = C.__u64(val)
	case hypervisor.R12:
		vcpu.regs.r12 = C.__u64(val)
	case hypervisor.R13:
		vcpu.regs.r13 = C.__u64(val)
	case hypervisor.R14:
		vcpu.regs.r14 = C.__u64(val)
	case hypervisor.R15:
		vcpu.regs.r15 = C.__u64(val)
	case hypervisor.RIP:
		vcpu.regs.rip = C.__u64(val)
	case hypervisor.RFLAGS:
		vcpu.regs.rflags = C.__u64(val)
	default:
		return UnknownRegister
	}

	return nil
}

func (vcpu *Vcpu) GetRegister(reg hypervisor.Register) (hypervisor.RegisterValue, error) {
	err := vcpu.refreshRegs(false)
	if err != nil {
		return hypervisor.RegisterValue(0), err
	}

	switch reg {
	case hypervisor.RAX:
		return hypervisor.RegisterValue(vcpu.regs.rax), nil
	case hypervisor.RBX:
		return hypervisor.RegisterValue(vcpu.regs.rbx), nil
	case hypervisor.RCX:
		return hypervisor.RegisterValue(vcpu.regs.rcx), nil
	case hypervisor.RDX:
		return hypervisor.RegisterValue(vcpu.regs.rdx), nil
	case hypervisor.RSI:
		return hypervisor.RegisterValue(vcpu.regs.rsi), nil
	case hypervisor.RDI:
		return hypervisor.RegisterValue(vcpu.regs.rdi), nil
	case hypervisor.RSP:
		return hypervisor.RegisterValue(vcpu.regs.rsp), nil
	case hypervisor.RBP:
		return hypervisor.RegisterValue(vcpu.regs.rbp), nil
	case hypervisor.R8:
		return hypervisor.RegisterValue(vcpu.regs.r8), nil
	case hypervisor.R9:
		return hypervisor.RegisterValue(vcpu.regs.r9), nil
	case hypervisor.R10:
		return hypervisor.RegisterValue(vcpu.regs.r10), nil
	case hypervisor.R11:
		return hypervisor.RegisterValue(vcpu.regs.r11), nil
	case hypervisor.R12:
		return hypervisor.RegisterValue(vcpu.regs.r12), nil
	case hypervisor.R13:
		return hypervisor.RegisterValue(vcpu.regs.r13), nil
	case hypervisor.R14:
		return hypervisor.RegisterValue(vcpu.regs.r14), nil
	case hypervisor.R15:
		return hypervisor.RegisterValue(vcpu.regs.r15), nil
	case hypervisor.RIP:
		return hypervisor.RegisterValue(vcpu.regs.rip), nil
	case hypervisor.RFLAGS:
		return hypervisor.RegisterValue(vcpu.regs.rflags), nil
	}

	return hypervisor.RegisterValue(0), UnknownRegister
}

func (vcpu *Vcpu) SetControlRegister(
	reg hypervisor.ControlRegister,
	val hypervisor.ControlRegisterValue,
	sync bool) error {

	err := vcpu.refreshSRegs(true)
	if err != nil {
		return err
	}

	switch reg {
	case hypervisor.CR0:
		vcpu.sregs.cr0 = C.__u64(val)
	case hypervisor.CR2:
		vcpu.sregs.cr2 = C.__u64(val)
	case hypervisor.CR3:
		vcpu.sregs.cr3 = C.__u64(val)
	case hypervisor.CR4:
		vcpu.sregs.cr4 = C.__u64(val)
	case hypervisor.CR8:
		vcpu.sregs.cr8 = C.__u64(val)
	case hypervisor.EFER:
		vcpu.sregs.efer = C.__u64(val)
	case hypervisor.APIC_BASE:
		vcpu.sregs.apic_base = C.__u64(val)
	default:
		return UnknownRegister
	}

	if sync {
		err = vcpu.flushSRegs()
		if err != nil {
			return err
		}
	}

	return nil
}

func (vcpu *Vcpu) GetControlRegister(reg hypervisor.ControlRegister) (hypervisor.ControlRegisterValue, error) {
	err := vcpu.refreshSRegs(false)
	if err != nil {
		return hypervisor.ControlRegisterValue(0), err
	}

	switch reg {
	case hypervisor.CR0:
		return hypervisor.ControlRegisterValue(vcpu.sregs.cr0), nil
	case hypervisor.CR2:
		return hypervisor.ControlRegisterValue(vcpu.sregs.cr2), nil
	case hypervisor.CR3:
		return hypervisor.ControlRegisterValue(vcpu.sregs.cr3), nil
	case hypervisor.CR4:
		return hypervisor.ControlRegisterValue(vcpu.sregs.cr4), nil
	case hypervisor.CR8:
		return hypervisor.ControlRegisterValue(vcpu.sregs.cr8), nil
	case hypervisor.EFER:
		return hypervisor.ControlRegisterValue(vcpu.sregs.efer), nil
	case hypervisor.APIC_BASE:
		return hypervisor.ControlRegisterValue(vcpu.sregs.apic_base), nil
	}

	return hypervisor.ControlRegisterValue(0), UnknownRegister
}

func (vcpu *Vcpu) SetSegment(
	seg hypervisor.Segment,
	val hypervisor.SegmentValue,
	sync bool) error {

	err := vcpu.refreshSRegs(true)
	if err != nil {
		return err
	}

	switch seg {
	case hypervisor.CS:
		vcpu.sregs.cs.base = C.__u64(val.Base)
		vcpu.sregs.cs.limit = C.__u32(val.Limit)
		vcpu.sregs.cs.selector = C.__u16(val.Selector)
		vcpu.sregs.cs._type = C.__u8(val.Type)
		vcpu.sregs.cs.present = C.__u8(val.Present)
		vcpu.sregs.cs.dpl = C.__u8(val.Dpl)
		vcpu.sregs.cs.db = C.__u8(val.Db)
		vcpu.sregs.cs.s = C.__u8(val.S)
		vcpu.sregs.cs.l = C.__u8(val.L)
		vcpu.sregs.cs.g = C.__u8(val.G)
		vcpu.sregs.cs.avl = C.__u8(val.Avl)
		vcpu.sregs.cs.unusable = C.__u8(^val.Present & 0x1)
	case hypervisor.DS:
		vcpu.sregs.ds.base = C.__u64(val.Base)
		vcpu.sregs.ds.limit = C.__u32(val.Limit)
		vcpu.sregs.ds.selector = C.__u16(val.Selector)
		vcpu.sregs.ds._type = C.__u8(val.Type)
		vcpu.sregs.ds.present = C.__u8(val.Present)
		vcpu.sregs.ds.dpl = C.__u8(val.Dpl)
		vcpu.sregs.ds.db = C.__u8(val.Db)
		vcpu.sregs.ds.s = C.__u8(val.S)
		vcpu.sregs.ds.l = C.__u8(val.L)
		vcpu.sregs.ds.g = C.__u8(val.G)
		vcpu.sregs.ds.avl = C.__u8(val.Avl)
		vcpu.sregs.ds.unusable = C.__u8(^val.Present & 0x1)
	case hypervisor.ES:
		vcpu.sregs.es.base = C.__u64(val.Base)
		vcpu.sregs.es.limit = C.__u32(val.Limit)
		vcpu.sregs.es.selector = C.__u16(val.Selector)
		vcpu.sregs.es._type = C.__u8(val.Type)
		vcpu.sregs.es.present = C.__u8(val.Present)
		vcpu.sregs.es.dpl = C.__u8(val.Dpl)
		vcpu.sregs.es.db = C.__u8(val.Db)
		vcpu.sregs.es.s = C.__u8(val.S)
		vcpu.sregs.es.l = C.__u8(val.L)
		vcpu.sregs.es.g = C.__u8(val.G)
		vcpu.sregs.es.avl = C.__u8(val.Avl)
		vcpu.sregs.es.unusable = C.__u8(^val.Present & 0x1)
	case hypervisor.FS:
		vcpu.sregs.fs.base = C.__u64(val.Base)
		vcpu.sregs.fs.limit = C.__u32(val.Limit)
		vcpu.sregs.fs.selector = C.__u16(val.Selector)
		vcpu.sregs.fs._type = C.__u8(val.Type)
		vcpu.sregs.fs.present = C.__u8(val.Present)
		vcpu.sregs.fs.dpl = C.__u8(val.Dpl)
		vcpu.sregs.fs.db = C.__u8(val.Db)
		vcpu.sregs.fs.s = C.__u8(val.S)
		vcpu.sregs.fs.l = C.__u8(val.L)
		vcpu.sregs.fs.g = C.__u8(val.G)
		vcpu.sregs.fs.avl = C.__u8(val.Avl)
		vcpu.sregs.fs.unusable = C.__u8(^val.Present & 0x1)
	case hypervisor.GS:
		vcpu.sregs.gs.base = C.__u64(val.Base)
		vcpu.sregs.gs.limit = C.__u32(val.Limit)
		vcpu.sregs.gs.selector = C.__u16(val.Selector)
		vcpu.sregs.gs._type = C.__u8(val.Type)
		vcpu.sregs.gs.present = C.__u8(val.Present)
		vcpu.sregs.gs.dpl = C.__u8(val.Dpl)
		vcpu.sregs.gs.db = C.__u8(val.Db)
		vcpu.sregs.gs.s = C.__u8(val.S)
		vcpu.sregs.gs.l = C.__u8(val.L)
		vcpu.sregs.gs.g = C.__u8(val.G)
		vcpu.sregs.gs.avl = C.__u8(val.Avl)
		vcpu.sregs.gs.unusable = C.__u8(^val.Present & 0x1)
	case hypervisor.SS:
		vcpu.sregs.ss.base = C.__u64(val.Base)
		vcpu.sregs.ss.limit = C.__u32(val.Limit)
		vcpu.sregs.ss.selector = C.__u16(val.Selector)
		vcpu.sregs.ss._type = C.__u8(val.Type)
		vcpu.sregs.ss.present = C.__u8(val.Present)
		vcpu.sregs.ss.dpl = C.__u8(val.Dpl)
		vcpu.sregs.ss.db = C.__u8(val.Db)
		vcpu.sregs.ss.s = C.__u8(val.S)
		vcpu.sregs.ss.l = C.__u8(val.L)
		vcpu.sregs.ss.g = C.__u8(val.G)
		vcpu.sregs.ss.avl = C.__u8(val.Avl)
		vcpu.sregs.ss.unusable = C.__u8(^val.Present & 0x1)
	case hypervisor.TR:
		vcpu.sregs.tr.base = C.__u64(val.Base)
		vcpu.sregs.tr.limit = C.__u32(val.Limit)
		vcpu.sregs.tr.selector = C.__u16(val.Selector)
		vcpu.sregs.tr._type = C.__u8(val.Type)
		vcpu.sregs.tr.present = C.__u8(val.Present)
		vcpu.sregs.tr.dpl = C.__u8(val.Dpl)
		vcpu.sregs.tr.db = C.__u8(val.Db)
		vcpu.sregs.tr.s = C.__u8(val.S)
		vcpu.sregs.tr.l = C.__u8(val.L)
		vcpu.sregs.tr.g = C.__u8(val.G)
		vcpu.sregs.tr.avl = C.__u8(val.Avl)
		vcpu.sregs.tr.unusable = C.__u8(^val.Present & 0x1)
	case hypervisor.LDT:
		vcpu.sregs.ldt.base = C.__u64(val.Base)
		vcpu.sregs.ldt.limit = C.__u32(val.Limit)
		vcpu.sregs.ldt.selector = C.__u16(val.Selector)
		vcpu.sregs.ldt._type = C.__u8(val.Type)
		vcpu.sregs.ldt.present = C.__u8(val.Present)
		vcpu.sregs.ldt.dpl = C.__u8(val.Dpl)
		vcpu.sregs.ldt.db = C.__u8(val.Db)
		vcpu.sregs.ldt.s = C.__u8(val.S)
		vcpu.sregs.ldt.l = C.__u8(val.L)
		vcpu.sregs.ldt.g = C.__u8(val.G)
		vcpu.sregs.ldt.avl = C.__u8(val.Avl)
		vcpu.sregs.ldt.unusable = C.__u8(^val.Present & 0x1)
	default:
		return UnknownRegister
	}

	if sync {
		err = vcpu.flushSRegs()
		if err != nil {
			return err
		}
	}

	return nil
}

func (vcpu *Vcpu) GetSegment(seg hypervisor.Segment) (hypervisor.SegmentValue, error) {
	err := vcpu.refreshSRegs(false)
	if err != nil {
		return hypervisor.SegmentValue{}, err
	}

	switch seg {
	case hypervisor.CS:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.cs.base),
				Limit:    uint32(vcpu.sregs.cs.limit),
				Selector: uint16(vcpu.sregs.cs.selector),
				Type:     uint8(vcpu.sregs.cs._type),
				Present:  uint8(vcpu.sregs.cs.present),
				Dpl:      uint8(vcpu.sregs.cs.dpl),
				Db:       uint8(vcpu.sregs.cs.db),
				S:        uint8(vcpu.sregs.cs.s),
				L:        uint8(vcpu.sregs.cs.l),
				G:        uint8(vcpu.sregs.cs.g),
				Avl:      uint8(vcpu.sregs.cs.avl)},
			nil
	case hypervisor.DS:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.ds.base),
				Limit:    uint32(vcpu.sregs.ds.limit),
				Selector: uint16(vcpu.sregs.ds.selector),
				Type:     uint8(vcpu.sregs.ds._type),
				Present:  uint8(vcpu.sregs.ds.present),
				Dpl:      uint8(vcpu.sregs.ds.dpl),
				Db:       uint8(vcpu.sregs.ds.db),
				S:        uint8(vcpu.sregs.ds.s),
				L:        uint8(vcpu.sregs.ds.l),
				G:        uint8(vcpu.sregs.ds.g),
				Avl:      uint8(vcpu.sregs.ds.avl)},
			nil
	case hypervisor.ES:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.es.base),
				Limit:    uint32(vcpu.sregs.es.limit),
				Selector: uint16(vcpu.sregs.es.selector),
				Type:     uint8(vcpu.sregs.es._type),
				Present:  uint8(vcpu.sregs.es.present),
				Dpl:      uint8(vcpu.sregs.es.dpl),
				Db:       uint8(vcpu.sregs.es.db),
				S:        uint8(vcpu.sregs.es.s),
				L:        uint8(vcpu.sregs.es.l),
				G:        uint8(vcpu.sregs.es.g),
				Avl:      uint8(vcpu.sregs.es.avl)},
			nil
	case hypervisor.FS:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.fs.base),
				Limit:    uint32(vcpu.sregs.fs.limit),
				Selector: uint16(vcpu.sregs.fs.selector),
				Type:     uint8(vcpu.sregs.fs._type),
				Present:  uint8(vcpu.sregs.fs.present),
				Dpl:      uint8(vcpu.sregs.fs.dpl),
				Db:       uint8(vcpu.sregs.fs.db),
				S:        uint8(vcpu.sregs.fs.s),
				L:        uint8(vcpu.sregs.fs.l),
				G:        uint8(vcpu.sregs.fs.g),
				Avl:      uint8(vcpu.sregs.fs.avl)},
			nil
	case hypervisor.GS:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.gs.base),
				Limit:    uint32(vcpu.sregs.gs.limit),
				Selector: uint16(vcpu.sregs.gs.selector),
				Type:     uint8(vcpu.sregs.gs._type),
				Present:  uint8(vcpu.sregs.gs.present),
				Dpl:      uint8(vcpu.sregs.gs.dpl),
				Db:       uint8(vcpu.sregs.gs.db),
				S:        uint8(vcpu.sregs.gs.s),
				L:        uint8(vcpu.sregs.gs.l),
				G:        uint8(vcpu.sregs.gs.g),
				Avl:      uint8(vcpu.sregs.gs.avl)},
			nil
	case hypervisor.SS:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.ss.base),
				Limit:    uint32(vcpu.sregs.ss.limit),
				Selector: uint16(vcpu.sregs.ss.selector),
				Type:     uint8(vcpu.sregs.ss._type),
				Present:  uint8(vcpu.sregs.ss.present),
				Dpl:      uint8(vcpu.sregs.ss.dpl),
				Db:       uint8(vcpu.sregs.ss.db),
				S:        uint8(vcpu.sregs.ss.s),
				L:        uint8(vcpu.sregs.ss.l),
				G:        uint8(vcpu.sregs.ss.g),
				Avl:      uint8(vcpu.sregs.ss.avl)},
			nil
	case hypervisor.TR:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.tr.base),
				Limit:    uint32(vcpu.sregs.tr.limit),
				Selector: uint16(vcpu.sregs.tr.selector),
				Type:     uint8(vcpu.sregs.tr._type),
				Present:  uint8(vcpu.sregs.tr.present),
				Dpl:      uint8(vcpu.sregs.tr.dpl),
				Db:       uint8(vcpu.sregs.tr.db),
				S:        uint8(vcpu.sregs.tr.s),
				L:        uint8(vcpu.sregs.tr.l),
				G:        uint8(vcpu.sregs.tr.g),
				Avl:      uint8(vcpu.sregs.tr.avl)},
			nil
	case hypervisor.LDT:
		return hypervisor.SegmentValue{
				Base:     uint64(vcpu.sregs.ldt.base),
				Limit:    uint32(vcpu.sregs.ldt.limit),
				Selector: uint16(vcpu.sregs.ldt.selector),
				Type:     uint8(vcpu.sregs.ldt._type),
				Present:  uint8(vcpu.sregs.ldt.present),
				Dpl:      uint8(vcpu.sregs.ldt.dpl),
				Db:       uint8(vcpu.sregs.ldt.db),
				S:        uint8(vcpu.sregs.ldt.s),
				L:        uint8(vcpu.sregs.ldt.l),
				G:        uint8(vcpu.sregs.ldt.g),
				Avl:      uint8(vcpu.sregs.ldt.avl)},
			nil
	}

	return hypervisor.SegmentValue{}, UnknownRegister
}

func (vcpu *Vcpu) SetDescriptor(
	desc hypervisor.Descriptor,
	val hypervisor.DescriptorValue,
	sync bool) error {

	err := vcpu.refreshSRegs(true)
	if err != nil {
		return err
	}

	switch desc {
	case hypervisor.GDT:
		vcpu.sregs.gdt.base = C.__u64(val.Base)
		vcpu.sregs.gdt.limit = C.__u16(val.Limit)
	case hypervisor.IDT:
		vcpu.sregs.idt.base = C.__u64(val.Base)
		vcpu.sregs.idt.limit = C.__u16(val.Limit)
	default:
		return UnknownRegister
	}

	if sync {
		err = vcpu.flushSRegs()
		if err != nil {
			return err
		}
	}

	return nil
}

func (vcpu *Vcpu) GetDescriptor(desc hypervisor.Descriptor) (hypervisor.DescriptorValue, error) {
	err := vcpu.refreshSRegs(false)
	if err != nil {
		return hypervisor.DescriptorValue{}, err
	}

	switch desc {
	case hypervisor.GDT:
		return hypervisor.DescriptorValue{
				Base:  uint64(vcpu.sregs.gdt.base),
				Limit: uint16(vcpu.sregs.gdt.limit)},
			nil
	case hypervisor.IDT:
		return hypervisor.DescriptorValue{
				Base:  uint64(vcpu.sregs.idt.base),
				Limit: uint16(vcpu.sregs.idt.limit)},
			nil
	}

	return hypervisor.DescriptorValue{}, UnknownRegister
}

func (vm *Vm) SizeSpecialMemory() uint64 {
	return 4 * hypervisor.PageSize
}

func (vm *Vm) MapSpecialMemory(addr hypervisor.Paddr) error {

	// We require 1 page for the identity map.
	err := vm.MapReservedMemory(addr, hypervisor.PageSize)
	if err != nil {
		return err
	}

	// Set the EPT identity map.
	// (This requires a single page).
	ept_identity_addr := C.__u64(addr)
	_, _, e := syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(vm.fd),
		uintptr(C.IoctlSetIdentityMapAddr),
		uintptr(unsafe.Pointer(&ept_identity_addr)))
	if e != 0 {
		log.Printf("Unable to set identity map to %08x!", addr)
		return e
	}

	// We require 3 pages for the TSS address.
	err = vm.MapReservedMemory(addr+hypervisor.PageSize, 3*hypervisor.PageSize)
	if err != nil {
		return err
	}

	// Set the TSS address to above.
	// (This requires three pages).
	_, _, e = syscall.Syscall(
		syscall.SYS_IOCTL,
		uintptr(vm.fd),
		uintptr(C.IoctlSetTssAddr),
		uintptr(addr+hypervisor.PageSize))
	if e != 0 {
		log.Printf("Unable to set TSS ADDR to %08x!", addr+hypervisor.PageSize)
		return e
	}

	// We're okay.
	return nil
}

func (vm *Vm) SetTSSAddress(addr hypervisor.Paddr) error {

    // Set the TSS address to above.
    // (This requires three pages).
    _, _, e := syscall.Syscall(
        syscall.SYS_IOCTL,
        uintptr(vm.fd),
        uintptr(C.IoctlSetTssAddr),
        uintptr(addr))
    if e != 0 {
        log.Printf("Unable to set TSS ADDR to %08x!", addr+hypervisor.PageSize)
        return e
    }

    // We're okay.
    return nil
}

