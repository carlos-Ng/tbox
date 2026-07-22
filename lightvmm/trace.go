package lightvmm

import (
    "os"
    "log"
    "time"
    "runtime/trace"
)

func TraceProfile() {

    f, err := os.Create("trace.out")
	if err != nil {
		log.Fatalf("failed to create trace output file: %v", err)
        return
	}

    defer f.Close()

    err = trace.Start(f)
    if err != nil {
		log.Fatalf("failed to start trace: %v", err)
        return
    }

    defer trace.Stop()

    time.Sleep(20 * time.Second)
}

