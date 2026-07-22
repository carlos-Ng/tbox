package lightvmm

import (
    "unsafe"
)

type SliceMock struct {
    addr uintptr
    l  int
    c  int
}

func GetByteSlicenFromData(
        dataPtr unsafe.Pointer,
        length  int,
) []byte {

    dataSlick := &SliceMock {
                    addr: uintptr(dataPtr),
                    l:  length,
                    c:  length,
                }
    data := *(*[]byte)(unsafe.Pointer(dataSlick))

    return data
}
