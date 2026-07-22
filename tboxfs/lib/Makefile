CC=gcc
LD=gcc
CFLAGS=-I../include -I. -DFUSE_USE_VERSION=35 -DFUSERMOUNT_DIR=""

all: libfuse.a

libfuse.a:
	$(CC) $(CFLAGS) -c fuse_lowlevel.c
	$(CC) $(CFLAGS) -c fuse_log.c
	$(CC) $(CFLAGS) -c virtio.c
	$(CC) $(CFLAGS) -c buffer.c
	$(CC) $(CFLAGS) -c fuse.c
	$(CC) $(CFLAGS) -c fuse_opt.c
	$(CC) $(CFLAGS) -c helper.c
	$(CC) $(CFLAGS) -c mount.c
	$(CC) $(CFLAGS) -c fuse_loop_mt.c
	$(CC) $(CFLAGS) -c modules/iconv.c
	$(CC) $(CFLAGS) -c modules/subdir.c

	ar rcs libfuse.a *.o

clean:
	rm -rf libfuse.a *.o
