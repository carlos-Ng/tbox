#define _GNU_SOURCE

#include "config.h"
#include "fuse_kernel.h"
#include "fuse_i.h"
#include "fuse_opt.h"
#include "fuse_misc.h"

#include <stdio.h>
#include <stdlib.h>
#include <unistd.h>
#include <string.h>
#include <stddef.h>
#include <sys/types.h>
#include <sys/uio.h>

#if 0
void fuse_virtio_umount(int fd)
{
    if (fd != -1)
        close(fd);
}


int fuse_virtio_mount(const char *fsdev, const char *mountpoint)
{
    int rc = -1;
    int fd = -1;
    int len = 0;
    int maximumBufferSize = 65535;
    struct sockaddr_un un;

    memset(&un, 0, sizeof(un));
    un.sun_family = AF_UNIX;
    strcpy(un.sun_path, fsdev);
    len = offsetof(struct sockaddr_un, sun_path) + strlen(un.sun_path);

    fd = socket(AF_UNIX, SOCK_SEQPACKET, 0);
    if (fd < 0) {
        fuse_log(FUSE_LOG_ERR, "fuse: new unix socket error\n");
        return fd;
    }

    if (connect(fd, (struct sockaddr *)&un, len) < 0) {
        fuse_log(FUSE_LOG_ERR, "fuse: connect fsdev: %s error\n", fsdev);
        close(fd);
        return -1;
    }

    rc = setsockopt(fd, 
                    SOL_SOCKET, 
                    SO_SNDBUF, 
                    (const char*)&maximumBufferSize, 
                    sizeof(int));
    if (rc == -1) {
        fuse_log(FUSE_LOG_ERR, "fuse: set socket option(SO_SNDBUF) error\n");
        close(fd);
        return -1;
    }

    rc = setsockopt(fd, 
                    SOL_SOCKET, 
                    SO_RCVBUF, 
                    (const char*)&maximumBufferSize, 
                    sizeof(int));
    if (rc == -1) {
        fuse_log(FUSE_LOG_ERR, "fuse: set socket option(SO_RCVBUF) error\n");
        close(fd);
        return -1;
    }

    return fd;
}

#endif

extern size_t VirtioReadRequest(void *, char *, size_t);
extern int VirtioReplyResponse(void *, char *, size_t);

static void hexdump(const void* p, size_t size) {  
    const uint8_t *c = p;  
  
    printf("Dumping %ld bytes from %p:\r\n", size, p);  
  
    while (size > 0) {  
        unsigned i;  
  
        for (i = 0; i < 16; i++) {  
            if (i < size)  
                printf("%02x ", c[i]);  
            else  
                printf("   ");  
        }  
  
        for (i = 0; i < 16; i++) {  
            if (i < size)  
                printf("%c", c[i] >= 32 && c[i] < 127 ? c[i] : '.');  
            else  
                printf(" ");  
        }  
  
        printf("\r\n");  
  
        c += 16;  
  
        if (size <= 16)  
            break;  
  
        size -= 16;  
    }  
}


void fuse_virtio_umount(int fd)
{
    return;
}


int fuse_virtio_mount(const void *server, const char *mountpoint)
{
    return 0;
}

int fuse_virtio_read(void *server, char *buf, size_t size)
{
    return VirtioReadRequest(server, buf, size);
}

static size_t iov_copy(
                const struct iovec *iov, 
                size_t count, 
                char *buf,
                size_t size)
{
    size_t seg;
    size_t offset = 0;

    for (seg = 0; seg < count; seg++) {
        if (iov[seg].iov_len <= size) {
            memcpy(buf + offset, iov[seg].iov_base, iov[seg].iov_len);
            offset += iov[seg].iov_len;
            size -= iov[seg].iov_len;
        }
    }
 
    return offset;
}

static  size_t iov_length(const struct iovec *iov, size_t count)
{
    size_t seg;
    size_t ret = 0;

    for (seg = 0; seg < count; seg++)
        ret += iov[seg].iov_len;
    return ret;
}

size_t fuse_virtio_writev(void *server, struct iovec *iov, int count)
{
    char *buf;
    size_t ncopy = iov_length(iov, count);

    buf = (char *)malloc(ncopy);
    if (!buf) {
        return -1;
    }
    iov_copy(iov, count, buf, ncopy);
 
    ncopy = VirtioReplyResponse(server, buf, ncopy);
    free(buf);

    return ncopy;
}
