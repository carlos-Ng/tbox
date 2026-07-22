package tboxfs

/*

#cgo CFLAGS: -I./include -I/usr/include/glib-2.0 -I/usr/lib/x86_64-linux-gnu/glib-2.0/include/
#cgo LDFLAGS: ${SRCDIR}/lib/libfuse.a -ldl -lpthread -lglib-2.0

#include <string.h>
#include <stdlib.h>
#include "tboxfs.h"

*/
import "C"

import (
    "unsafe"
)

type IoResponseDone struct {}

type VirtiofsServer struct {

    MountPoint    string
    DAXWindow     []byte

    incoming chan []byte
    outgoing chan []byte

    responseDone chan IoResponseDone
}

func NewVirtiofsServer(
        mount string,
        numsIoQueue int,
        daxWindow []byte,
) *VirtiofsServer {

    server := new(VirtiofsServer)
    server.MountPoint = mount
    server.DAXWindow = daxWindow
    server.incoming = make(chan []byte, numsIoQueue)
    server.outgoing = make(chan []byte, numsIoQueue)
    server.responseDone = make(chan IoResponseDone, numsIoQueue)

    return server
}

func (server *VirtiofsServer) Run() {

    mount := C.CString(server.MountPoint)
    defer C.free(unsafe.Pointer(mount))

    C.fuse_server_run(unsafe.Pointer(server), mount)
}

func (server *VirtiofsServer) ProcessFsRequest(
        data []byte,
) ([]byte) {

    server.incoming <-data
    response := <-server.outgoing

    return response
}

func (server *VirtiofsServer) ProcessFsHiprioRequest(
        data []byte,
) {
    server.incoming <-data
}


func (server *VirtiofsServer) Read() []byte {
    data := <-server.incoming
    return data
}

func (server *VirtiofsServer) Write(data []byte) {
    server.outgoing <-data
}

func (server *VirtiofsServer) ResponseDone() {
    server.responseDone <-IoResponseDone{}
}

//export VirtioReadRequest
func VirtioReadRequest(
        self unsafe.Pointer,
        buf  *C.char,
        size C.size_t,
) C.size_t {

    server := (*VirtiofsServer)(self)
    data := server.Read()
    datalen := C.size_t(len(data))
    if datalen > size {
        return C.size_t(0)
    }
    C.memcpy(unsafe.Pointer(buf), unsafe.Pointer(&data[0]), datalen)

    return datalen
}

//export VirtioReplyResponse
func VirtioReplyResponse(
        self unsafe.Pointer,
        buf  *C.char,
        size C.size_t,
) C.size_t {

    server := (*VirtiofsServer)(self)

    data := make([]byte, size)
    C.memcpy(unsafe.Pointer(&data[0]), unsafe.Pointer(buf), size)
    server.Write(data)
    // wait response done.
    <-server.responseDone

    return C.size_t(size)
}

//export GetDAXWindowBase
func GetDAXWindowBase(
        self unsafe.Pointer,
) unsafe.Pointer {

    server := (*VirtiofsServer)(self)
    return unsafe.Pointer(&server.DAXWindow[0])
}

//export GetDAXWindowSize
func GetDAXWindowSize(
        self unsafe.Pointer,
) C.size_t {

    server := (*VirtiofsServer)(self)
    return C.size_t(len(server.DAXWindow))
}

