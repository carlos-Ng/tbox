package main

import (
    "os"
    "flag"
    "tbox-vmm/common/config"
    "tbox-vmm/common/logger"
    "tbox-vmm/lightvmm"

    "net/http"
    _ "net/http/pprof"

    "log"
)

const (
    MAJOR_VERSION = 1
    MINOR_VERSION = 0
)

func StartPerformanceAnalyzer() {
    http.ListenAndServe("0.0.0.0:12345", nil)
}

func main() {

    configPath := flag.String("c", "./conf/tbox-vmm.cfg", "configure file path")
    showOpt    := flag.Bool("show", false, "show vmm configure")
    newOpt     := flag.Bool("new", false, "new tbox vmm template configure")
    pprofOpt   := flag.Bool("pprof", false, "start performance analyzer")

    flag.Parse()

    if *newOpt {
        config.NewVmmConfigTemplate()
        os.Exit(1)
    } else if *showOpt {
        conf, err := config.LoadVmmConfig(*configPath)
        if err != nil {
            log.Fatalf("load config error: %v", err)
            return
        }
        conf.PrintVmmConfig()
        os.Exit(1)
    } else if *pprofOpt {
        go StartPerformanceAnalyzer()
    }

    conf, err := config.LoadVmmConfig(*configPath)
    if err != nil {
        log.Fatalf("load config error: %v", err)
        return
    }

    logger := logger.LogSystemInit(&conf.Vlog)

    logger.Info("tbox vmm version %d.%d\n", MAJOR_VERSION, MINOR_VERSION)
    vm, err := lightvmm.NewLightVMM(conf)
    if err != nil {
        log.Fatalf("new lightVMM error: %v", err)
        return
    }
    defer vm.Dispose()

    logger.Info("new LightVMM ...[OK]")

    vm.SetupLogger(logger)
    vm.VirtualDeviceTableInit()

    err = vm.LoadOSKernel()
    if err != nil {
        log.Fatalf("load vmlinux error: %v", err)
        return
    }
    vm.Configure()

    err = vm.SetupVirtualDevice()
    if err != nil {
        log.Fatalf("setup virtual device error: %v", err)
        vm.DisposeVirtualDevice()
        return
    }
    vm.Start()
    logger.Info("detach virtual device...")
    vm.DisposeVirtualDevice()
    logger.Info("tbox-vmm say bye!")
    os.Exit(0)
}
