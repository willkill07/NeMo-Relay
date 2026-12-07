// SPDX-FileCopyrightText: Copyright (c) 2026, NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

//go:build darwin || linux

package nemo_relay

import (
	"runtime"
	"unsafe"

	"github.com/ebitengine/purego"
)

func defaultNativeLibrary() string {
	if runtime.GOOS == "darwin" {
		return "libnemo_relay_ffi.dylib"
	}
	return "libnemo_relay_ffi.so"
}

func openNativeLibrary(path string) (func(string) (uintptr, error), error) {
	handle, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil, err
	}
	return func(symbol string) (uintptr, error) { return purego.Dlsym(handle, symbol) }, nil
}

func newNativeCallback(fn any) nativeCallback {
	address := purego.NewCallback(fn)
	return *(*unsafe.Pointer)(unsafe.Pointer(&address))
}
