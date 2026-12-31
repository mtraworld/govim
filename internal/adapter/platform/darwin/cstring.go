//go:build darwin

package darwin

/*
#include <stdlib.h>
*/
import "C"

import "unsafe"

// FreeCString frees a C string from C.CString. Nil your pointer after.
func FreeCString(ptr unsafe.Pointer) {
	if ptr != nil {
		C.free(ptr)
	}
}
