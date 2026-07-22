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

// +build i386 amd64
package kvm

import (
    "tbox-vmm/hypervisor"
)

func (vcpu *Vcpu) getRegister(
	name string,
	reg hypervisor.Register,
	errs []error) (*hypervisor.RegisterValue, []error) {

	value, err := vcpu.GetRegister(reg)
	if err != nil {
		errs = append(errs, err)
		return nil, errs
	}

	return &value, errs
}

func (vcpu *Vcpu) getControlRegister(
	name string,
	reg hypervisor.ControlRegister,
	errs []error) (*hypervisor.ControlRegisterValue, []error) {

	value, err := vcpu.GetControlRegister(reg)
	if err != nil {
		errs = append(errs, err)
		return nil, errs
	}

	return &value, errs
}

func (vcpu *Vcpu) getDescriptor(
	name string,
	desc hypervisor.Descriptor,
	errs []error) (*hypervisor.DescriptorValue, []error) {

	value, err := vcpu.GetDescriptor(desc)
	if err != nil {
		errs = append(errs, err)
		return nil, errs
	}

	return &value, errs
}

func (vcpu *Vcpu) getSegment(
	name string,
	seg hypervisor.Segment,
	errs []error) (*hypervisor.SegmentValue, []error) {

	value, err := vcpu.GetSegment(seg)
	if err != nil {
		errs = append(errs, err)
		return nil, errs
	}

	return &value, errs
}

func (vcpu *Vcpu) GetRegisters() (hypervisor.Registers, error) {
	vcpu.Pause(false)
	defer vcpu.Unpause(false)

	var regs hypervisor.Registers
	errs := make([]error, 0, 0)

	regs.RAX, errs = vcpu.getRegister("RAX", hypervisor.RAX, errs)
	regs.RBX, errs = vcpu.getRegister("RBX", hypervisor.RBX, errs)
	regs.RCX, errs = vcpu.getRegister("RCX", hypervisor.RCX, errs)
	regs.RDX, errs = vcpu.getRegister("RDX", hypervisor.RDX, errs)
	regs.RSI, errs = vcpu.getRegister("RSI", hypervisor.RSI, errs)
	regs.RDI, errs = vcpu.getRegister("RDI", hypervisor.RDI, errs)
	regs.RSP, errs = vcpu.getRegister("RSP", hypervisor.RSP, errs)
	regs.RBP, errs = vcpu.getRegister("RBP", hypervisor.RBP, errs)
	regs.R8, errs = vcpu.getRegister("R8", hypervisor.R8, errs)
	regs.R9, errs = vcpu.getRegister("R9", hypervisor.R9, errs)
	regs.R10, errs = vcpu.getRegister("R10", hypervisor.R10, errs)
	regs.R11, errs = vcpu.getRegister("R11", hypervisor.R11, errs)
	regs.R12, errs = vcpu.getRegister("R12", hypervisor.R12, errs)
	regs.R13, errs = vcpu.getRegister("R13", hypervisor.R13, errs)
	regs.R14, errs = vcpu.getRegister("R14", hypervisor.R14, errs)
	regs.R15, errs = vcpu.getRegister("R15", hypervisor.R15, errs)
	regs.RIP, errs = vcpu.getRegister("RIP", hypervisor.RIP, errs)
	regs.RFLAGS, errs = vcpu.getRegister("RFLAGS", hypervisor.RFLAGS, errs)

	regs.CR0, errs = vcpu.getControlRegister("CR0", hypervisor.CR0, errs)
	regs.CR2, errs = vcpu.getControlRegister("CR2", hypervisor.CR2, errs)
	regs.CR3, errs = vcpu.getControlRegister("CR3", hypervisor.CR3, errs)
	regs.CR4, errs = vcpu.getControlRegister("CR4", hypervisor.CR4, errs)
	regs.CR8, errs = vcpu.getControlRegister("CR8", hypervisor.CR8, errs)
	regs.EFER, errs = vcpu.getControlRegister("EFER", hypervisor.EFER, errs)
	regs.APIC_BASE, errs = vcpu.getControlRegister("APIC_BASE", hypervisor.APIC_BASE, errs)

	regs.GDT, errs = vcpu.getDescriptor("GDT", hypervisor.GDT, errs)
	regs.IDT, errs = vcpu.getDescriptor("IDT", hypervisor.IDT, errs)

	regs.CS, errs = vcpu.getSegment("CS", hypervisor.CS, errs)
	regs.DS, errs = vcpu.getSegment("DS", hypervisor.DS, errs)
	regs.ES, errs = vcpu.getSegment("ES", hypervisor.ES, errs)
	regs.FS, errs = vcpu.getSegment("FS", hypervisor.FS, errs)
	regs.GS, errs = vcpu.getSegment("GS", hypervisor.GS, errs)
	regs.SS, errs = vcpu.getSegment("SS", hypervisor.SS, errs)
	regs.TR, errs = vcpu.getSegment("TR", hypervisor.TR, errs)
	regs.LDT, errs = vcpu.getSegment("LDT", hypervisor.LDT, errs)

	// Return a simple error.
	// We could actually return a more
	// meaningful error here that describes
	// all the registers which had errors,
	// but for now this will do the trick.
	for _, err := range errs {
		if err != nil {
			return hypervisor.Registers{}, err
		}
	}

	return regs, nil
}

func (vcpu *Vcpu) setRegister(
	name string,
	reg hypervisor.Register,
	value *hypervisor.RegisterValue,
	errs []error) []error {

	if value != nil {
		err := vcpu.SetRegister(reg, *value)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

func (vcpu *Vcpu) setControlRegister(
	name string,
	reg hypervisor.ControlRegister,
	value *hypervisor.ControlRegisterValue,
	errs []error) []error {

	if value != nil {
		err := vcpu.SetControlRegister(reg, *value, false)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

func (vcpu *Vcpu) setDescriptor(
	name string,
	desc hypervisor.Descriptor,
	value *hypervisor.DescriptorValue,
	errs []error) []error {

	if value != nil {
		err := vcpu.SetDescriptor(desc, *value, false)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

func (vcpu *Vcpu) setSegment(
	name string,
	seg hypervisor.Segment,
	value *hypervisor.SegmentValue,
	errs []error) []error {

	if value != nil {
		err := vcpu.SetSegment(seg, *value, false)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errs
}

func (vcpu *Vcpu) SetRegisters(regs hypervisor.Registers) error {
	vcpu.Pause(false)
	defer vcpu.Unpause(false)

	errs := make([]error, 0, 0)

	errs = vcpu.setSegment("CS", hypervisor.CS, regs.CS, errs)
	errs = vcpu.setSegment("DS", hypervisor.DS, regs.DS, errs)
	errs = vcpu.setSegment("ES", hypervisor.ES, regs.ES, errs)
	errs = vcpu.setSegment("FS", hypervisor.FS, regs.FS, errs)
	errs = vcpu.setSegment("GS", hypervisor.GS, regs.GS, errs)
	errs = vcpu.setSegment("SS", hypervisor.SS, regs.SS, errs)
	errs = vcpu.setSegment("TR", hypervisor.TR, regs.TR, errs)
	errs = vcpu.setSegment("LDT", hypervisor.LDT, regs.LDT, errs)

	errs = vcpu.setRegister("RAX", hypervisor.RAX, regs.RAX, errs)
	errs = vcpu.setRegister("RBX", hypervisor.RBX, regs.RBX, errs)
	errs = vcpu.setRegister("RCX", hypervisor.RCX, regs.RCX, errs)
	errs = vcpu.setRegister("RDX", hypervisor.RDX, regs.RDX, errs)
	errs = vcpu.setRegister("RSI", hypervisor.RSI, regs.RSI, errs)
	errs = vcpu.setRegister("RDI", hypervisor.RDI, regs.RDI, errs)
	errs = vcpu.setRegister("RSP", hypervisor.RSP, regs.RSP, errs)
	errs = vcpu.setRegister("RBP", hypervisor.RBP, regs.RBP, errs)
	errs = vcpu.setRegister("R8", hypervisor.R8, regs.R8, errs)
	errs = vcpu.setRegister("R9", hypervisor.R9, regs.R9, errs)
	errs = vcpu.setRegister("R10", hypervisor.R10, regs.R10, errs)
	errs = vcpu.setRegister("R11", hypervisor.R11, regs.R11, errs)
	errs = vcpu.setRegister("R12", hypervisor.R12, regs.R12, errs)
	errs = vcpu.setRegister("R13", hypervisor.R13, regs.R13, errs)
	errs = vcpu.setRegister("R14", hypervisor.R14, regs.R14, errs)
	errs = vcpu.setRegister("R15", hypervisor.R15, regs.R15, errs)
	errs = vcpu.setRegister("RIP", hypervisor.RIP, regs.RIP, errs)
	errs = vcpu.setRegister("RFLAGS", hypervisor.RFLAGS, regs.RFLAGS, errs)

	errs = vcpu.setControlRegister("CR0", hypervisor.CR0, regs.CR0, errs)
	errs = vcpu.setControlRegister("CR2", hypervisor.CR2, regs.CR2, errs)
	errs = vcpu.setControlRegister("CR3", hypervisor.CR3, regs.CR3, errs)
	errs = vcpu.setControlRegister("CR4", hypervisor.CR4, regs.CR4, errs)
	errs = vcpu.setControlRegister("CR8", hypervisor.CR8, regs.CR8, errs)
	errs = vcpu.setControlRegister("EFER", hypervisor.EFER, regs.EFER, errs)
	errs = vcpu.setControlRegister("APIC_BASE", hypervisor.APIC_BASE, regs.APIC_BASE, errs)

	errs = vcpu.setDescriptor("GDT", hypervisor.GDT, regs.GDT, errs)
	errs = vcpu.setDescriptor("IDT", hypervisor.IDT, regs.IDT, errs)

	// As per GetRegisters(), return a simple error.
	for _, err := range errs {
		if err != nil {
			return err
		}
	}

	return vcpu.flushAllRegs()
}
