# tbox-vmm

English | [简体中文](README.md)

> An experimental lightweight x86_64 virtual machine monitor written in Go and built on Linux KVM.

## Sponsor

<table>
  <tr>
    <th width="180">🏆 Sponsor 🏆</th>
    <th>Introduction</th>
  </tr>
  <tr>
    <td align="center">
      <a href="https://code.cyan-land.com/"><strong>cyan-land | Codex Relay Service</strong></a>
    </td>
    <td><strong>cyan-land | Codex Relay Service</strong><br>Thanks to Cyan-land Code for sponsoring this project. Its Codex relay service focuses on stable access, competitive pricing, privacy, security, and ease of use. It supports GPT-5.6/5.5/5.4 models and is suitable for daily development, team collaboration, and long-running project workflows.</td>
  </tr>
</table>

## Demo Preview

![tbox-vmm booting Linux 5.10.47 with Alpine Linux 3.14](snap.png)

<p align="center"><sub>tbox-vmm boots a heavily minimized Linux 5.10.47 kernel into an Alpine Linux 3.14 login console over the virtual serial port.</sub></p>

## Overview

tbox-vmm is a virtual machine experiment that I worked on from late 2019 to early 2020. It originated from Google's early Go virtual machine project, govm. Because that project did not run well on my machine, I eventually redesigned and rebuilt the VMM as this project.

The original question behind tbox-vmm was simple: could a lightweight VMM similar to Firecracker be written in Go, with only the small set of virtual devices needed to boot Linux, and eventually serve as part of a secure container runtime? To explore that idea, tbox-vmm removes the PCI bus, exposes virtio devices through `virtio-mmio`, and starts vCPUs directly in 64-bit long mode instead of emulating the traditional real-mode boot path.

Another focus of the project is integrating the virtio-fs server into the VMM process itself. There is no need to launch a separate `virtiofsd` process when a VM starts. The built-in **tboxfs** implementation maps a host directory into the guest. The guest can use it as a regular shared filesystem or, when the exported directory contains a complete rootfs, switch to it with `pivot_root`.

Virtualization and secure-container technology have advanced considerably since this experiment was created. I am publishing this early project for learning, research, and discussion. It preserves the design and implementation state of that period and should not be treated as a production-ready VMM.

## Design Highlights

- **Go + KVM:** the main VMM is written in Go and creates and runs virtual machines through the Linux KVM API.
- **Minimal device model:** PCI is not emulated; virtio devices are exposed through `virtio-mmio`.
- **Direct kernel boot:** an uncompressed x86_64 ELF `vmlinux` is loaded and entered directly in 64-bit mode after boot parameters are prepared.
- **Built-in tboxfs:** the virtio-fs server runs inside the VMM process, without an external `virtiofsd` process.
- **DAX window:** tboxfs can provide a shared-memory DAX window for virtio-fs.
- **Secure-container experiment:** the design explores isolating workloads behind a small virtual hardware surface while sharing a host-prepared rootfs.

The current source tree contains these devices:

| Device | Bus | Purpose |
| --- | --- | --- |
| `block` | virtio-mmio | Exposes a disk image as a block device |
| `fs` | virtio-mmio | Built-in tboxfs / virtio-fs shared filesystem |
| `net` | virtio-mmio | TAP-backed network device |
| `vsock` | virtio-mmio | Experimental host/guest communication |
| `console` / `debugport` | PIO | Serial console and debug serial port |
| `rtc` | PIO | Real-time clock |

## Repository Layout

| Path | Description |
| --- | --- |
| `lightvmm/` | VMM core, memory layout, Linux boot, and virtual devices |
| `hypervisor/` | Hypervisor abstraction |
| `hypervisor/kvm/` | Linux KVM implementation |
| `tboxfs/` | Built-in virtio-fs/FUSE server and static library |
| `common/` | Configuration, logging, and shared utilities |
| `conf/` | Example VM configuration |
| `data/` | Example kernel and rootfs images |

## Requirements

The current implementation targets **Linux x86_64** and depends on KVM and CGO. A Debian/Ubuntu-style distribution is the easiest starting point because the existing CGO configuration contains x86_64 Debian-style glib include paths.

Before building and running the project, provide:

- an x86_64 Linux host with hardware virtualization and KVM enabled;
- read/write access to `/dev/kvm` for the current user;
- a Go toolchain (`go.mod` records Go 1.13 as the original version);
- GCC, Linux UAPI headers, glib2 development files, and the pthread/dl system libraries;
- an uncompressed x86_64 ELF Linux kernel image (`vmlinux`);
- a bootable rootfs disk image, or a host rootfs directory that can be shared through tboxfs.

The guest kernel must enable the features required by the configured devices, including KVM guest support, a serial console, `virtio-mmio`, virtio block, virtio-fs/FUSE, virtio-net, and vsock as applicable.

## Build

```bash
go build -o tbox-vmm .
```

### Go 1.13 CGO Pointer Checking

`lightvmm/elfloader.go` passes a `*MemoryMap` to the C ELF loader, which then calls back into the Go `LoadELFSection` function. This historical implementation violates the Go 1.13 CGO pointer-passing rules and may fail when the VMM reaches the kernel ELF loading stage:

```text
runtime error: cgo argument has Go pointer to Go pointer
```

During the original development of this project, I used a locally patched Go 1.13 toolchain. I changed the Go runtime default for `debug.cgocheck` from `1` to `0`, rebuilt the Go toolchain, and then built tbox-vmm. Programs built with that toolchain did not perform this CGO access-validity check by default.

With an unmodified Go 1.13 toolchain, the check can instead be disabled for an individual VMM run:

```bash
GODEBUG=cgocheck=0 ./tbox-vmm -c ./conf/tbox-vmm.cfg
```

This is only a compatibility workaround for reproducing the historical project; it does not make the CGO pointer transfer valid. Disabling `cgocheck` can hide memory-safety and garbage-collector problems and should only be used in a controlled experimental environment. A proper long-term fix requires redesigning the Go/C ownership and callback interface in the ELF loader so that an object containing Go pointers is never retained by or passed back through C.

The repository includes a historically built `tboxfs/lib/libfuse.a`. To rebuild it:

```bash
make -C tboxfs/lib clean all
go build -o tbox-vmm .
```

If the glib headers are not installed at the paths embedded in the source, adjust the CGO flags in `tboxfs/tboxfs.go` using the output of `pkg-config --cflags glib-2.0` for your distribution.

## Quick Start

The included [`conf/tbox-vmm.cfg`](conf/tbox-vmm.cfg) points to `data/vmlinux` and `data/rootfs.ext4`. Review and adapt it to your host before running the VMM, especially the `mount_point` setting.

```bash
# Inspect the resolved configuration
./tbox-vmm -show -c ./conf/tbox-vmm.cfg

# Start the VM
./tbox-vmm -c ./conf/tbox-vmm.cfg
```

To generate a new configuration template:

```bash
./tbox-vmm -new
```

The template is written to `conf/tbox-vmm-template.cfg`; pass the edited file with `-c`.

The serial device's `option` selects its connection mode:

- `stdio` uses the current terminal directly;
- `console` or an empty value creates a PTY. The program prints a path such as `console = /dev/pts/3`, which can be opened with a tool such as `minicom -D /dev/pts/3`.

The optional `-pprof` flag starts the Go pprof HTTP server on `0.0.0.0:12345`. It has no authentication and must not be exposed to an untrusted network.

## tboxfs and Rootfs Mapping

The `mount_point` setting is the **host directory** exported to the guest. The virtio-fs tag is fixed to `tboxfs`. Mount it inside the guest with:

```bash
mkdir -p /mnt/tboxfs
mount -t virtiofs tboxfs /mnt/tboxfs
```

If the exported directory contains a complete rootfs, the guest init flow can prepare `/proc`, `/sys`, `/dev`, and other required mounts and use `pivot_root` to switch to it. The exact sequence depends on the guest distribution and init system, so the project does not impose a single script.

> **Security warning:** the current example configuration sets `"mount_point": "/"`, which attempts to expose the host root directory to the guest. tboxfs runs in the VMM process, and its effective access is determined by that process's host permissions. Change this to a dedicated, minimal, permission-controlled rootfs directory before running. Never export the host root to an untrusted guest from a privileged process.

## Main Configuration Fields

| Field | Meaning |
| --- | --- |
| `vcpu.nums_vcpu` | Number of vCPUs |
| `vmem.memory_size` | Guest memory in MiB |
| `vdevices` | Devices and their bus, MMIO/PIO base, IRQ, and kernel options |
| `kernel_path` | Path to an uncompressed ELF `vmlinux` |
| `rootfs_path` | Disk image used by the virtio block device |
| `kernel_params` | Additional guest kernel command-line parameters |
| `dax_window` | virtio-fs DAX window in MiB; `0` disables it |
| `mount_point` | Host directory exported by tboxfs |
| `net_adapter_name` | TAP interface used by virtio-net |
| `mac_address` | Guest MAC address; generated when empty |
| `vsock_path` / `vsock_port` | Unix socket path and port for the experimental vsock implementation |
| `log` | Log path, rotation, and level settings |

MMIO addresses and IRQs are appended to the kernel command line as `virtio_mmio.device=...` parameters. Ensure that address ranges and interrupt numbers do not conflict when changing the device layout.

## Project Status and Limitations

- This is an early-stage historical experiment and has not been systematically validated against modern kernels or Go toolchains.
- Only the KVM backend and x86_64 boot path are implemented. macOS, Windows, and other host CPU architectures are not supported.
- The device model and error handling do not meet production security requirements. Do not use this VMM for untrusted workloads.
- The ELF loader depends on disabling Go 1.13 `cgocheck`; this is a historical compatibility measure, not a CGO-compliant implementation.
- The vsock source records known unfinished work around shutdown flags, the event queue, and general code cleanup.
- Networking requires permission to create or use a TAP interface; routing, bridging, or NAT must be configured separately.
- The repository currently has no automated integration tests or complete kernel/rootfs build pipeline.

## Origins and Licensing

The project was originally inspired by Google's early govm work and reuses some source files that retain their original copyright notices. tboxfs also contains code from the FUSE project. Preserve all copyright and license notices in the source files.

Original code copyrighted by the tbox-vmm authors and contributors is released under the [Apache License 2.0](LICENSE). Third-party source and binary content carrying separate copyright or license notices is not relicensed by this declaration and remains subject to its original terms. Preserve those notices and satisfy the applicable obligations when using or redistributing the repository.

This project is published solely for virtualization research, learning, and technical exchange. It is not a production-oriented commercial product, and its authors and contributors provide no commercial support or warranties of merchantability or fitness for a particular purpose. Apache-2.0 is a permissive open-source license; this statement describes the project's intended role and does not add restrictions to the rights granted by that license.

## Contact

If you are interested in this experiment, contact me at **polymorphours@gmail.com**.

## Acknowledgements

- Special thanks to key project partners **physicalmtea** and **xrw67**;
- Google's early govm project for its inspiration and foundational work;
- the Linux KVM, virtio, and FUSE communities.
