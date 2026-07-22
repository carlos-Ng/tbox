# tbox-vmm

[English](README_EN.md) | 简体中文

> 一个使用 Go 编写、基于 Linux KVM 的轻量级 x86_64 虚拟机监控器实验项目。

## 赞助商

<table>
  <tr>
    <th width="180">🏆 赞助商 🏆</th>
    <th>介绍</th>
  </tr>
  <tr>
    <td align="center">
      <a href="https://code.cyan-land.com/"><strong>cyan-land｜codex 专用中转站</strong></a>
    </td>
    <td><strong>cyan-land｜codex 专用中转站</strong><br>感谢 Cyan-land Code 赞助本项目。codex 专用中转站，主打接入稳定、价格划算、小众隐私、安全省心，支持 GPT-5.6/5.5/5.4 模型，适合日常开发、团队协作和长期项目工作流。</td>
  </tr>
</table>

## 运行效果

![tbox-vmm 启动 Linux 5.10.47 与 Alpine Linux 3.14](snap.png)

<p align="center"><sub>tbox-vmm 通过串口控制台将深度裁剪的 Linux 5.10.47 启动至 Alpine Linux 3.14 登录终端。</sub></p>

## 项目简介

tbox-vmm 是我在 2019 年底至 2020 年初开展的虚拟机实验项目。它源于 Google 早期的 Go 虚拟机项目 govm；由于原项目在我的机器上运行效果不理想，我最终重新设计并构建了这个项目。

项目最初希望探索一件事：能否使用 Go 编写一个类似 Firecracker 的小型 VMM，仅保留运行 Linux 所需的少量虚拟化设备，并在未来作为安全容器运行时的一部分。为此，tbox-vmm 移除了 PCI 总线，使用 `virtio-mmio` 连接设备，并让 vCPU 跳过传统实模式、直接进入 64 位长模式启动内核。

这个项目的另一个重点是将 virtio-fs 服务端直接集成到 VMM 进程中。虚拟机启动时不需要额外拉起独立的 `virtiofsd` 进程；内置的 **tboxfs** 可以把宿主机目录映射到来宾系统。来宾可以把该共享目录作为普通文件系统使用，也可以在准备好完整 rootfs 的情况下，通过 `pivot_root` 将它切换为来宾系统的根文件系统。

如今相关虚拟化与安全容器技术已经有了很大发展。我决定公开这个早期项目，供学习、研究和交流使用。它保留了当时的设计和实现状态，不应被视为可直接用于生产环境的 VMM。

## 设计特点

- **Go + KVM**：VMM 主体使用 Go 编写，通过 Linux KVM API 创建和运行虚拟机。
- **精简设备模型**：不模拟 PCI，virtio 设备通过 `virtio-mmio` 暴露给来宾。
- **直接内核启动**：加载未压缩的 x86_64 ELF `vmlinux`，建立启动参数后直接进入 64 位内核入口。
- **内置 tboxfs**：将 virtio-fs 服务端放在 VMM 进程内，无需外挂 `virtiofsd`。
- **DAX 窗口**：tboxfs 支持为 virtio-fs 配置 DAX 共享内存窗口。
- **面向安全容器的实验**：用较小的虚拟硬件面隔离工作负载，并允许共享宿主机准备好的 rootfs。

当前代码包含以下设备：

| 设备 | 总线 | 说明 |
| --- | --- | --- |
| `block` | virtio-mmio | 以磁盘镜像作为块设备 |
| `fs` | virtio-mmio | 内置 tboxfs / virtio-fs 共享文件系统 |
| `net` | virtio-mmio | 基于 TAP 的网络设备 |
| `vsock` | virtio-mmio | 来宾与宿主机通信的实验性实现 |
| `console` / `debugport` | PIO | 串口控制台和调试串口 |
| `rtc` | PIO | 实时时钟 |

## 代码结构

| 目录 | 说明 |
| --- | --- |
| `lightvmm/` | VMM 核心、内存布局、Linux 启动和虚拟设备 |
| `hypervisor/` | Hypervisor 抽象接口 |
| `hypervisor/kvm/` | Linux KVM 实现 |
| `tboxfs/` | 内置 virtio-fs/FUSE 服务端及其静态库 |
| `common/` | 配置、日志和通用工具 |
| `conf/` | 虚拟机配置示例 |
| `data/` | 示例内核与 rootfs 镜像 |

## 运行环境

tbox-vmm 当前实现面向 **Linux x86_64**，依赖 KVM 和 CGO。建议使用 Debian/Ubuntu 系发行版，因为现有 CGO 配置包含 x86_64 Debian 风格的 glib 路径。

构建和运行前请准备：

- 支持硬件虚拟化并已启用 KVM 的 x86_64 Linux 主机；
- 当前用户对 `/dev/kvm` 有读写权限；
- Go 工具链（`go.mod` 记录的初始版本为 Go 1.13）；
- GCC、Linux UAPI 头文件、glib2 开发文件和 pthread/dl 等系统库；
- 未压缩的 x86_64 ELF Linux 内核映像 `vmlinux`；
- 可启动的 rootfs 磁盘镜像，或可通过 tboxfs 共享的宿主机 rootfs 目录。

来宾内核需要启用与实际配置相对应的功能，包括 KVM 来宾支持、串口控制台、`virtio-mmio`、virtio block、virtio-fs/FUSE、virtio-net 和 vsock 等。

## 构建

```bash
go build -o tbox-vmm .
```

### Go 1.13 CGO 指针检查

`lightvmm/elfloader.go` 会把 `*MemoryMap` 传给 C ELF loader，再由 C 回调 Go 的 `LoadELFSection`。这段历史实现不符合 Go 1.13 的 CGO 指针传递规则，运行到内核 ELF 加载阶段时可能报出以下错误：

```text
runtime error: cgo argument has Go pointer to Go pointer
```

开发本项目时，我使用的是自行修改过的 Go 1.13：将 Go runtime 中 `debug.cgocheck` 的默认值从 `1` 改为 `0`，重新编译 Go 工具链后再构建 tbox-vmm。这样生成的程序默认不会执行该项 CGO 访问合法性检查。

如果使用未修改的 Go 1.13，可以在启动 VMM 时临时关闭检查：

```bash
GODEBUG=cgocheck=0 ./tbox-vmm -c ./conf/tbox-vmm.cfg
```

这只是复现历史项目的兼容办法，并没有修复不合法的 CGO 指针传递。关闭 `cgocheck` 会隐藏潜在的内存安全和垃圾回收问题，只应在受控的实验环境中使用。长期修复需要重写 ELF loader 的 Go/C 内存所有权和回调接口，避免把包含 Go 指针的对象交给 C 保存或回传。

仓库包含历史构建的 `tboxfs/lib/libfuse.a`。如果需要重新构建该静态库：

```bash
make -C tboxfs/lib clean all
go build -o tbox-vmm .
```

如果 glib 的头文件不在源码中写明的位置，需要按照当前发行版的 `pkg-config --cflags glib-2.0` 输出调整 `tboxfs/tboxfs.go` 中的 CGO 参数。

## 快速开始

仓库中的 [`conf/tbox-vmm.cfg`](conf/tbox-vmm.cfg) 指向 `data/vmlinux` 和 `data/rootfs.ext4`。请先检查并按本机环境修改配置，尤其是 `mount_point`。

```bash
# 查看配置
./tbox-vmm -show -c ./conf/tbox-vmm.cfg

# 启动虚拟机
./tbox-vmm -c ./conf/tbox-vmm.cfg
```

也可以生成新的配置模板：

```bash
./tbox-vmm -new
```

模板会写入 `conf/tbox-vmm-template.cfg`。修改后可通过 `-c` 指定该文件。

串口设备的 `option` 决定连接方式：

- `stdio`：直接使用当前终端；
- `console` 或空值：创建 PTY，程序会打印类似 `console = /dev/pts/3` 的路径，可用 `minicom -D /dev/pts/3` 等工具连接。

可选的 `-pprof` 参数会在 `0.0.0.0:12345` 启动 Go pprof HTTP 服务。该地址没有认证，请勿暴露到不可信网络。

## tboxfs 与 rootfs 映射

配置中的 `mount_point` 是要导出给来宾的**宿主机目录**，virtio-fs 的标签固定为 `tboxfs`。在来宾中可按如下方式挂载：

```bash
mkdir -p /mnt/tboxfs
mount -t virtiofs tboxfs /mnt/tboxfs
```

如果导出的目录是一套完整 rootfs，可在来宾 init 流程中准备 `/proc`、`/sys`、`/dev` 等挂载并使用 `pivot_root` 切换根目录。具体顺序取决于来宾发行版和 init 系统，因此项目不强制提供统一脚本。

> **安全警告：** 示例配置当前使用 `"mount_point": "/"`，这会尝试把宿主机根目录暴露给来宾。tboxfs 运行在 VMM 进程中，实际访问能力取决于该进程的宿主机权限。运行前应将其改为专用、最小化且权限受控的 rootfs 目录；不要以高权限向不可信来宾导出宿主机根目录。

## 主要配置项

| 字段 | 含义 |
| --- | --- |
| `vcpu.nums_vcpu` | vCPU 数量 |
| `vmem.memory_size` | 来宾内存，单位 MiB |
| `vdevices` | 要创建的设备及总线、MMIO/PIO 基址、中断号和内核参数 |
| `kernel_path` | 未压缩 ELF `vmlinux` 路径 |
| `rootfs_path` | virtio block 使用的磁盘镜像路径 |
| `kernel_params` | 追加到来宾内核命令行的参数 |
| `dax_window` | virtio-fs DAX 窗口大小，单位 MiB；`0` 表示禁用 |
| `mount_point` | tboxfs 导出的宿主机目录 |
| `net_adapter_name` | virtio-net 使用的 TAP 设备名 |
| `mac_address` | 来宾网卡 MAC；留空时自动生成 |
| `vsock_path` / `vsock_port` | 实验性 vsock 的 Unix socket 路径和端口 |
| `log` | 日志路径、轮转和级别设置 |

设备的 MMIO 地址和 IRQ 会被拼接为 `virtio_mmio.device=...` 内核参数。修改设备布局时，应确保地址区间和中断号不冲突。

## 当前状态与限制

- 这是一个停止于早期阶段的实验性、历史性代码库，尚未进行现代内核和 Go 工具链的系统兼容性验证。
- 仅实现 KVM 后端和 x86_64 启动路径，不支持 macOS、Windows 或其他 CPU 架构作为宿主环境。
- 设备模型和错误处理并未达到生产级安全要求；不要用它运行不可信工作负载。
- ELF loader 依赖关闭 Go 1.13 的 `cgocheck`；这是历史兼容措施，不是符合 CGO 指针规则的实现。
- vsock 源码中记录了未完成的 shutdown flags、event queue 和代码整理问题。
- 网络设备需要主机具备创建/使用 TAP 设备的权限，并由使用者自行配置路由、网桥或 NAT。
- 仓库目前没有自动化集成测试，也没有完整的内核/rootfs 构建流水线。

## 项目来源与许可说明

项目最初受到 Google 早期 govm 工作的启发并复用了部分带有原始版权声明的代码；tboxfs 也包含来自 FUSE 项目的代码。请保留各源文件中的版权与许可声明。

本项目中由 tbox-vmm 作者和贡献者拥有版权的原创代码采用 [Apache License 2.0](LICENSE) 开源。仓库中带有独立版权或许可证声明的第三方代码与二进制内容不因此被重新许可，仍分别遵循其原始许可证；使用和再分发时请保留相关声明并履行对应义务。

本项目公开发布的目的仅为虚拟化技术研究、学习和交流。它不是面向生产环境的商业产品，作者和贡献者不提供商业支持、适销性保证或特定用途保证。Apache-2.0 是宽松开源许可证，本段描述的是项目定位，而不是额外限制该许可证授予的合法使用权利。

## 联系方式

如果你对这个实验项目感兴趣，欢迎通过 **polymorphours@gmail.com** 联系我。

## 致谢

- 感谢重要的项目伙伴 **physicalmtea** 和 **xrw67**；
- 感谢 Google 早期 govm 项目带来的启发与基础工作；
- 感谢 Linux KVM、virtio 和 FUSE 社区。
