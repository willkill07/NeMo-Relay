// SPDX-FileCopyrightText: Copyright (c) 2026, NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package nemo_relay

import (
	"fmt"
	"os"
	"reflect"
	"unsafe"

	"github.com/ebitengine/purego"
)

type nativeCallback = unsafe.Pointer

func init() {
	path := os.Getenv("NEMO_RELAY_FFI_LIBRARY")
	if path == "" {
		path = defaultNativeLibrary()
	}
	lookup, err := openNativeLibrary(path)
	if err != nil {
		panic(fmt.Errorf("nemo_relay: load FFI library %q (set NEMO_RELAY_FFI_LIBRARY to its path): %w", path, err))
	}

	// Resolve the entire ABI against the library before publishing callbacks.
	// The library stays loaded for the lifetime of its Go wrappers and handles.
	api := reflect.ValueOf(&ffi).Elem()
	for i := range api.NumField() {
		symbol := api.Type().Field(i).Tag.Get("symbol")
		address, err := lookup(symbol)
		if err != nil {
			panic(fmt.Errorf("nemo_relay: FFI library %q is incompatible: missing %s: %w", path, symbol, err))
		}
		purego.RegisterFunc(api.Field(i).Addr().Interface(), address)
	}
	initializeNativeCallbacks()
}

func nativeMalloc(size uintptr) unsafe.Pointer {
	return ffi.Alloc(size)
}

func nativeFree(ptr unsafe.Pointer) {
	ffi.Free(ptr)
}

func nativeCString(s string) *byte {
	ptr := (*byte)(nativeMalloc(uintptr(len(s)) + 1))
	if ptr == nil {
		panic("nemo_relay: failed to allocate native string")
	}
	buffer := unsafe.Slice(ptr, len(s)+1)
	copy(buffer, s)
	buffer[len(s)] = 0
	return ptr
}

func nativeGoString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	end := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), end)) != 0 {
		end++
	}
	return string(unsafe.Slice(ptr, end))
}

func nativeCallNext(callback nativeCallback, args *byte, context unsafe.Pointer) *byte {
	var next func(*byte, unsafe.Pointer) *byte
	purego.RegisterFunc(&next, uintptr(callback))
	return next(args, context)
}
