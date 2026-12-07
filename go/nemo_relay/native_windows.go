// SPDX-FileCopyrightText: Copyright (c) 2026, NVIDIA CORPORATION & AFFILIATES. All rights reserved.
// SPDX-License-Identifier: Apache-2.0

package nemo_relay

import (
	"os"
	"path/filepath"
	"reflect"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
)

func defaultNativeLibrary() string {
	executable, err := os.Executable()
	if err != nil {
		panic("nemo_relay: cannot locate executable; set NEMO_RELAY_FFI_LIBRARY")
	}
	return filepath.Join(filepath.Dir(executable), "nemo_relay_ffi.dll")
}

func openNativeLibrary(path string) (func(string) (uintptr, error), error) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	library, err := syscall.LoadDLL(absolute)
	if err != nil {
		return nil, err
	}
	return func(symbol string) (uintptr, error) {
		proc, err := library.FindProc(symbol)
		if err != nil {
			return 0, err
		}
		return proc.Addr(), nil
	}, nil
}

func newNativeCallback(fn any) nativeCallback {
	// Windows Go callbacks require one machine-word return value. Relay
	// callbacks return a pointer, 32-bit status, or void.
	original := reflect.ValueOf(fn)
	signature := original.Type()
	params := make([]reflect.Type, signature.NumIn())
	for i := range params {
		params[i] = signature.In(i)
	}
	word := reflect.TypeFor[uintptr]()
	adapter := reflect.MakeFunc(reflect.FuncOf(params, []reflect.Type{word}, false), func(args []reflect.Value) []reflect.Value {
		var result uintptr
		if values := original.Call(args); len(values) != 0 {
			switch value := values[0]; value.Kind() {
			case reflect.Pointer, reflect.UnsafePointer:
				result = value.Pointer()
			case reflect.Int32:
				result = uintptr(value.Int())
			default:
				panic("nemo_relay: unsupported Windows callback result")
			}
		}
		return []reflect.Value{reflect.ValueOf(result)}
	})
	address := purego.NewCallback(adapter.Interface())
	return *(*unsafe.Pointer)(unsafe.Pointer(&address))
}
