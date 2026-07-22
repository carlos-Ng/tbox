#include <sys/types.h>

extern void LoadELFSection(void *self, size_t paddr, void *data, size_t length);
long long LoadELFImage(void *self, void *start_addr, char *base);
