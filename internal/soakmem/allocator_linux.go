// Package soakmem provides Linux allocator measurements for the soak tests.
package soakmem

/*
#include <stdlib.h>
#if defined(__GLIBC__)
#if __GLIBC_PREREQ(2, 33)
#include <malloc.h>
#define HAVE_MALLINFO2
#endif
#endif

static int allocator_sample(size_t *used, size_t *mapped) {
#ifdef HAVE_MALLINFO2
	struct mallinfo2 info = mallinfo2();
	*used = info.uordblks;
	*mapped = info.hblkhd;
	return 1;
#else
	return 0;
#endif
}
*/
import "C"

// GlibcKiB samples the process allocator, including non-OpenSSL users.
// Both values are -1 when the build lacks mallinfo2 support.
func GlibcKiB() (used, mapped int64) {
	var u, m C.size_t
	if C.allocator_sample(&u, &m) == 0 {
		return -1, -1
	}
	return int64(u / 1024), int64(m / 1024)
}
