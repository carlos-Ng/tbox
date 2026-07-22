module tbox-vmm

go 1.13

replace (
	github.com/containerd/ttrpc => github.com/containerd/ttrpc v1.0.2
	// panic: protobuf tag not enough fields in Status.state
	// https://github.com/containerd/ttrpc/issues/62
	github.com/gogo/googleapis => github.com/gogo/googleapis v1.3.2
	github.com/gogo/protobuf => github.com/gogo/protobuf v1.3.2
	// github.com/golang/protobuf => github.com/golang/protobuf v1.3.5

	// urfave/cli must be <= v1.22.1 due to a regression: https://github.com/urfave/cli/issues/1092
	github.com/urfave/cli => github.com/urfave/cli v1.22.1
	google.golang.org/genproto => google.golang.org/genproto v0.0.0-20200224152610-e50cd9704f63
	google.golang.org/grpc => google.golang.org/grpc v1.27.1
)

require (
	github.com/StackExchange/wmi v1.2.1 // indirect
	github.com/containerd/console v1.0.2
	github.com/containerd/containerd v1.5.5
	github.com/containerd/fifo v1.0.0
	github.com/containerd/ttrpc v1.0.2
	github.com/containerd/typeurl v1.0.2
	github.com/coreos/go-systemd v0.0.0-20191104093116-d3cd4ed1dbcf
	github.com/docker/docker v20.10.8+incompatible
	github.com/gogo/protobuf v1.3.2
	github.com/google/uuid v1.2.0
	github.com/mdlayher/vsock v0.0.0-20210303205602-10d591861736
	github.com/moby/term v0.0.0-20200312100748-672ec06f55cd
	github.com/natefinch/lumberjack v2.0.0+incompatible
	github.com/opencontainers/runc v1.0.2
	github.com/opencontainers/runtime-spec v1.0.3-0.20210326190908-1c3f411f0417
	github.com/pkg/errors v0.9.1
	github.com/shirou/gopsutil v3.21.8+incompatible
	github.com/sirupsen/logrus v1.8.1
	github.com/tklauser/go-sysconf v0.3.9 // indirect
	github.com/urfave/cli v1.22.2
	github.com/vishvananda/netlink v1.1.1-0.20201029203352-d40f9887b852
	golang.org/x/crypto v0.0.0-20210322153248-0c34fe9e7dc2
	golang.org/x/net v0.0.0-20210226172049-e18ecbb05110
	golang.org/x/sys v0.0.0-20210816074244-15123e1e1f71
	google.golang.org/grpc v1.33.2
)
