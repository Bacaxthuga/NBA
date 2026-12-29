//go:build android && cgo

package main

/*
#include <jni.h>
#include <stdlib.h>
static const char* q_abre(JNIEnv* e, jstring s) { return s ? (*e)->GetStringUTFChars(e, s, 0) : 0; }
static void q_solta(JNIEnv* e, jstring s, const char* c) { if (c) (*e)->ReleaseStringUTFChars(e, s, c); }
static jstring q_nova(JNIEnv* e, const char* c) { return (*e)->NewStringUTF(e, c); }
*/
import "C"

import "unsafe"

func texto(e *C.JNIEnv, s C.jstring) string {
	c := C.q_abre(e, s)
	defer C.q_solta(e, s, c)
	return C.GoString(c)
}

//export Java_br_quadranba_app_Nucleo_iniciar
func Java_br_quadranba_app_Nucleo_iniciar(e *C.JNIEnv, c C.jclass, apk, pasta, saida, fuso C.jstring) C.jstring {
	r := C.CString(iniciar("android", texto(e, apk), "assets/dados/", texto(e, pasta), texto(e, saida), texto(e, fuso)))
	defer C.free(unsafe.Pointer(r))
	return C.q_nova(e, r)
}

//export Java_br_quadranba_app_Nucleo_situacao
func Java_br_quadranba_app_Nucleo_situacao(e *C.JNIEnv, c C.jclass, redeMedida, foraDaTela C.jboolean) {
	medida.Store(redeMedida != 0)
	oculto.Store(foraDaTela != 0)
}
