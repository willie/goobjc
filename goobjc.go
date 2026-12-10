//go:build darwin && tinygo

// Package goobjc calls Objective-C from TinyGo on macOS.
//
// Raw Objective-C object pointers are uintptr values, which no Go memory
// manager counts. An [*Object] is a counted Go reference: the Objective-C
// object it wraps is released when the last *Object reference goes away.
// Build with -gc=rc so that happens at once; other collectors release it
// whenever they run finalizers. Defining classes with Go methods
// ([NewClass]) needs -gc=rc.
//
// [Send] passes up to six word-sized arguments: pointers, integers of any
// width, and BOOL. On darwin/arm64 and darwin/amd64 each of these takes one
// general register or one stack word, so one function covers every such
// method signature.
// Convert the result to the method's return type: uint8(r) != 0 for BOOL,
// int32(r) for int, and so on. Methods with floating point or struct
// arguments, struct results, or variadic arguments need a C shim of their
// own.
//
// TinyGo without a scheduler is not safe for use by more than one thread at
// a time. The caller must make all calls into this package, all Go methods,
// and the last release of any instance of a Go class happen on one thread.
package goobjc

/*
#cgo LDFLAGS: -lobjc -framework Foundation
#include <stdint.h>
#include <stdlib.h>

typedef struct objc_object *id;
typedef struct objc_selector *SEL;
typedef struct objc_class *Class;
typedef struct { unsigned long location, length; } NSRange;

Class objc_getClass(const char *name);
SEL sel_registerName(const char *name);
void objc_msgSend(void);
id objc_retain(id);
void objc_release(id);
id objc_retainAutorelease(id);
void *objc_autoreleasePoolPush(void);
void objc_autoreleasePoolPop(void *pool);

static uintptr_t goobjc_send(uintptr_t o, uintptr_t s, uintptr_t a0, uintptr_t a1, uintptr_t a2, uintptr_t a3, uintptr_t a4, uintptr_t a5) {
	return ((uintptr_t (*)(id, SEL, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t))objc_msgSend)((id)o, (SEL)s, a0, a1, a2, a3, a4, a5);
}

static double goobjc_sendFloat64(uintptr_t o, uintptr_t s, uintptr_t a0, uintptr_t a1, uintptr_t a2, uintptr_t a3, uintptr_t a4, uintptr_t a5) {
	return ((double (*)(id, SEL, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t, uintptr_t))objc_msgSend)((id)o, (SEL)s, a0, a1, a2, a3, a4, a5);
}

static void goobjc_retain(uintptr_t o) { objc_retain((id)o); }
static void goobjc_release(uintptr_t o) { objc_release((id)o); }
static uintptr_t goobjc_retainAutorelease(uintptr_t o) { return (uintptr_t)objc_retainAutorelease((id)o); }

// NSUTF8StringEncoding
enum { goobjc_utf8 = 4 };

static unsigned long goobjc_utf8Length(uintptr_t s) {
	return ((unsigned long (*)(id, SEL, unsigned long))objc_msgSend)((id)s, sel_registerName("lengthOfBytesUsingEncoding:"), goobjc_utf8);
}

// goobjc_getUTF8 copies all of s as UTF-8 into buf. Unlike UTF8String it
// keeps NUL characters and autoreleases nothing.
static void goobjc_getUTF8(uintptr_t s, void *buf, unsigned long size) {
	unsigned long n = ((unsigned long (*)(id, SEL))objc_msgSend)((id)s, sel_registerName("length"));
	NSRange all = {0, n};
	((_Bool (*)(id, SEL, void *, unsigned long, unsigned long *, unsigned long, unsigned long, NSRange, NSRange *))objc_msgSend)(
		(id)s, sel_registerName("getBytes:maxLength:usedLength:encoding:options:range:remainingRange:"),
		buf, size, 0, goobjc_utf8, 0, all, 0);
}

static uintptr_t goobjc_newString(const void *p, unsigned long n) {
	id s = ((id (*)(id, SEL))objc_msgSend)((id)objc_getClass("NSString"), sel_registerName("alloc"));
	return (uintptr_t)((id (*)(id, SEL, const void *, unsigned long, unsigned long))objc_msgSend)(
		s, sel_registerName("initWithBytes:length:encoding:"), p, n, goobjc_utf8);
}
*/
import "C"

import (
	"runtime"
	"unsafe"
)

// A Class is an Objective-C class pointer.
type Class uintptr

// A Sel is a registered Objective-C selector.
type Sel uintptr

// GetClass returns the class with the given name. It panics if there is none.
func GetClass(name string) Class {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	c := Class(uintptr(unsafe.Pointer(C.objc_getClass(cname))))
	if c == 0 {
		panic("goobjc: no class named " + name)
	}
	return c
}

// Selector registers and returns the selector with the given name, such as
// "length" or "objectAtIndex:".
func Selector(name string) Sel {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	return Sel(uintptr(unsafe.Pointer(C.sel_registerName(cname))))
}

// maxArgs is the number of arguments after self and _cmd that Send passes.
const maxArgs = 6

// Send sends the message sel to receiver with word-sized args and returns
// the result as a word. Sending to 0 returns 0, as in Objective-C.
func Send(receiver uintptr, sel Sel, args ...uintptr) uintptr {
	a := words(args)
	return uintptr(C.goobjc_send(C.uintptr_t(receiver), C.uintptr_t(sel),
		C.uintptr_t(a[0]), C.uintptr_t(a[1]), C.uintptr_t(a[2]), C.uintptr_t(a[3]), C.uintptr_t(a[4]), C.uintptr_t(a[5])))
}

// SendFloat64 is like [Send] for methods that return double.
func SendFloat64(receiver uintptr, sel Sel, args ...uintptr) float64 {
	a := words(args)
	return float64(C.goobjc_sendFloat64(C.uintptr_t(receiver), C.uintptr_t(sel),
		C.uintptr_t(a[0]), C.uintptr_t(a[1]), C.uintptr_t(a[2]), C.uintptr_t(a[3]), C.uintptr_t(a[4]), C.uintptr_t(a[5])))
}

func words(args []uintptr) [maxArgs]uintptr {
	var a [maxArgs]uintptr
	if len(args) > maxArgs {
		panic("goobjc: more than 6 message arguments")
	}
	copy(a[:], args)
	return a
}

// An Object is a Go reference to an Objective-C object. The object is
// released when the last reference to the *Object goes away. A nil *Object
// stands for nil.
type Object struct {
	id uintptr
}

// Retain returns a reference to id, retaining it. Use it for objects the
// caller does not own: the results of most methods, and arguments received
// by a Go method. Retain(0) returns nil.
func Retain(id uintptr) *Object {
	if id == 0 {
		return nil
	}
	C.goobjc_retain(C.uintptr_t(id))
	return wrap(id)
}

// Own returns a reference to id, taking over the caller's ownership of it.
// Use it for the results of methods named alloc, new, copy, or mutableCopy,
// and of init methods sent to the result of alloc. Own(0) returns nil.
func Own(id uintptr) *Object {
	if id == 0 {
		return nil
	}
	return wrap(id)
}

func wrap(id uintptr) *Object {
	o := &Object{id}
	runtime.SetFinalizer(o, func(o *Object) { C.goobjc_release(C.uintptr_t(o.id)) })
	return o
}

// ID returns the object pointer, or 0 for nil. The caller must keep o alive
// while it uses the result.
func (o *Object) ID() uintptr {
	if o == nil {
		return 0
	}
	return o.id
}

// Send is [Send] with o as the receiver.
func (o *Object) Send(sel Sel, args ...uintptr) uintptr {
	r := Send(o.ID(), sel, args...)
	runtime.KeepAlive(o)
	return r
}

// SendFloat64 is [SendFloat64] with o as the receiver.
func (o *Object) SendFloat64(sel Sel, args ...uintptr) float64 {
	r := SendFloat64(o.ID(), sel, args...)
	runtime.KeepAlive(o)
	return r
}

// SendObject sends a message whose arguments and result are all objects
// and returns the result retained, so it suits methods whose result the
// caller does not own.
func (o *Object) SendObject(sel Sel, args ...*Object) *Object {
	if len(args) > maxArgs {
		panic("goobjc: more than 6 message arguments")
	}
	var ids [maxArgs]uintptr
	for i, a := range args {
		ids[i] = a.ID()
	}
	r := Retain(o.Send(sel, ids[:len(args)]...))
	runtime.KeepAlive(args)
	return r
}

// RetainAutorelease returns o's pointer with one more reference, owned by
// the current autorelease pool. A Go method returns an object this way,
// unless it is an alloc, new, copy or mutableCopy method, whose caller owns
// the result: that one returns Send(o.ID(), Selector("retain")). An init method
// returns self as it is.
func (o *Object) RetainAutorelease() uintptr {
	r := uintptr(C.goobjc_retainAutorelease(C.uintptr_t(o.ID())))
	runtime.KeepAlive(o)
	return r
}

// NSString returns a new NSString holding s. It returns nil if s is not
// valid UTF-8.
func NSString(s string) *Object {
	return Own(uintptr(C.goobjc_newString(unsafe.Pointer(unsafe.StringData(s)), C.ulong(len(s)))))
}

// GoString returns the contents of the NSString o, or "" for nil and for a
// string that is not valid UTF-16, such as one with half a surrogate pair.
func GoString(o *Object) string {
	if o == nil {
		return ""
	}
	n := C.goobjc_utf8Length(C.uintptr_t(o.id))
	if n == 0 {
		return ""
	}
	buf := make([]byte, n)
	C.goobjc_getUTF8(C.uintptr_t(o.id), unsafe.Pointer(&buf[0]), n)
	runtime.KeepAlive(o)
	return string(buf)
}

// WithAutoreleasePool runs f inside a new autorelease pool and drains the
// pool when f returns.
func WithAutoreleasePool(f func()) {
	pool := C.objc_autoreleasePoolPush()
	defer C.objc_autoreleasePoolPop(pool)
	f()
}
