package native

/*
#cgo CFLAGS: -I${SRCDIR}/../include
#cgo darwin LDFLAGS: -lidentixia_face
#cgo linux LDFLAGS: -lidentixia_face
#cgo windows LDFLAGS: -lidentixia_face
#include "identixia_face.h"
#include <stdlib.h>
#include <string.h>
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"unsafe"
)

type Context struct {
	ptr *C.ix_face_ctx
}

func Open(configJSON string) (*Context, error) {
	if C.ix_face_abi_version()>>16 != 1 {
		return nil, errors.New("ABI major is not 1")
	}
	raw := C.CString(configJSON)
	defer C.free(unsafe.Pointer(raw))
	var req C.ix_face_request
	req.struct_size = C.uint32_t(C.sizeof_ix_face_request)
	req.json.ptr = (*C.uint8_t)(unsafe.Pointer(raw))
	req.json.len = C.size_t(len(configJSON))
	var ctx *C.ix_face_ctx
	var out *C.ix_face_result
	status := C.ix_face_create(&req, &ctx, &out)
	if status != 0 || ctx == nil {
		detail := ""
		if out != nil {
			blob := C.ix_face_result_json(out)
			detail = ": " + failure(C.GoBytes(unsafe.Pointer(blob.ptr), C.int(blob.len)))
			C.ix_face_result_release(out)
		}
		return nil, fmt.Errorf("open failed (status %d)%s", int(status), detail)
	}
	if out != nil {
		C.ix_face_result_release(out)
	}
	return &Context{ptr: ctx}, nil
}

// failure is the error message in a response, or the response itself.
func failure(reply []byte) string {
	var parsed struct {
		Error struct{ Code, Message string }
	}
	if json.Unmarshal(reply, &parsed) == nil {
		if parsed.Error.Message != "" {
			return parsed.Error.Message
		}
		if parsed.Error.Code != "" {
			return parsed.Error.Code
		}
	}
	return string(reply)
}

func Activate(license string) error {
	raw := C.CString(license)
	defer C.free(unsafe.Pointer(raw))
	if C.ix_face_activate(raw) != 0 {
		return errors.New("license was not accepted")
	}
	return nil
}

func Execute(ctx *Context, requestJSON string, parts map[string][]byte) ([]byte, error) {
	raw := C.CString(requestJSON)
	defer C.free(unsafe.Pointer(raw))
	var req C.ix_face_request
	req.struct_size = C.uint32_t(C.sizeof_ix_face_request)
	req.json.ptr = (*C.uint8_t)(unsafe.Pointer(raw))
	req.json.len = C.size_t(len(requestJSON))
	holders := make([]unsafe.Pointer, 0, len(parts)*2)
	if len(parts) > 0 {
		array := C.malloc(C.size_t(len(parts)) * C.size_t(C.sizeof_ix_face_part))
		defer C.free(array)
		items := unsafe.Slice((*C.ix_face_part)(array), len(parts))
		i := 0
		for name, data := range parts {
			namePtr := C.CString(name)
			holders = append(holders, unsafe.Pointer(namePtr))
			var dataPtr unsafe.Pointer
			if len(data) > 0 {
				dataPtr = C.CBytes(data)
				holders = append(holders, dataPtr)
			}
			items[i].name.ptr = (*C.uint8_t)(unsafe.Pointer(namePtr))
			items[i].name.len = C.size_t(len(name))
			items[i].data.ptr = (*C.uint8_t)(dataPtr)
			items[i].data.len = C.size_t(len(data))
			i++
		}
		req.parts = (*C.ix_face_part)(array)
		req.part_count = C.size_t(len(parts))
	}
	defer func() {
		for _, holder := range holders {
			C.free(holder)
		}
	}()
	var out *C.ix_face_result
	C.ix_face_execute(ctx.ptr, &req, &out)
	if out == nil {
		return nil, errors.New("execute failed")
	}
	defer C.ix_face_result_release(out)
	blob := C.ix_face_result_json(out)
	return C.GoBytes(unsafe.Pointer(blob.ptr), C.int(blob.len)), nil
}

func Close(ctx *Context) {
	if ctx != nil && ctx.ptr != nil {
		C.ix_face_destroy(ctx.ptr)
		ctx.ptr = nil
	}
}
