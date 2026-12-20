//go:build android && cgo && debug && headlesspoc

package main

/*
#include <jni.h>
#include <stdlib.h>

static const char *probeString(JNIEnv *env, jstring value) {
	return (*env)->GetStringUTFChars(env, value, NULL);
}
static void releaseProbeString(JNIEnv *env, jstring value, const char *chars) {
	(*env)->ReleaseStringUTFChars(env, value, chars);
}
static jstring probeError(JNIEnv *env, const char *value) {
	return (*env)->NewStringUTF(env, value);
}
*/
import "C"

import (
	"context"
	"strings"
	"time"
	"unsafe"

	"TDrive/internal/headlesspoc"
)

//export Java_com_wails_app_HeadlessProbe_nativeRun
func Java_com_wails_app_HeadlessProbe_nativeRun(env *C.JNIEnv, _ C.jclass, directory, mode C.jstring) C.jstring {
	path := C.probeString(env, directory)
	if path == nil {
		return 0 // The JVM has a pending exception.
	}
	defer C.releaseProbeString(env, directory, path)

	phase := C.probeString(env, mode)
	if phase == nil {
		return 0
	}
	defer C.releaseProbeString(env, mode, phase)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	dir, operation := C.GoString(path), C.GoString(phase)
	run := headlesspoc.Run
	if strings.HasPrefix(operation, "runtime-") {
		run = headlesspoc.RuntimePhase
	}
	if err := run(ctx, dir, operation); err != nil {
		message := C.CString(err.Error())
		defer C.free(unsafe.Pointer(message))
		return C.probeError(env, message)
	}
	return 0
}
