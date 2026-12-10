// An Objective-C object lives exactly as long as its last reference, Go or
// Objective-C. A Go value's finalizer shows when its instance is deallocated.
// Needs -gc=rc.
//
// -gc=rc holds every pointer a function computes until the function returns
// or computes it again, so references are made and read in small functions
// and dropped by storing nil into struct fields.
package main

/*
#include <stdint.h>
uintptr_t lifetimeName(uintptr_t self, uintptr_t cmd);
*/
import "C"

import (
	"runtime"
	"unsafe"

	"github.com/willie/goobjc"
)

type tracked struct{ name string }

func newTracked(name string) unsafe.Pointer {
	t := &tracked{name}
	runtime.SetFinalizer(t, func(t *tracked) { println("  dealloc", t.name) })
	return unsafe.Pointer(t)
}

//export lifetimeName
func lifetimeName(self, cmd uintptr) uintptr {
	return goobjc.NSString((*tracked)(goobjc.Value(self)).name).RetainAutorelease()
}

type refs struct {
	class, sub goobjc.Class
	a, b       *goobjc.Object
	array      *goobjc.Object
}

func main() {
	r := new(refs)
	r.class = goobjc.NewClass("LifetimeTracked", goobjc.GetClass("NSObject"))
	r.class.AddMethod(goobjc.Selector("name"), unsafe.Pointer(C.lifetimeName), "@@:")
	r.class.Register()
	r.sub = goobjc.NewClass("LifetimeTrackedSub", r.class)
	r.sub.Register()

	println("two Go references")
	twoReferences(r)
	r.a = nil
	println("  dropped one")
	r.b = nil
	println("  dropped both")

	println("a Go reference and an NSMutableArray")
	inArray(r)
	r.a = nil
	println("  dropped the Go reference")
	emptyArray(r)
	println("  emptied the array")

	println("subclass of a Go class")
	subclass(r)
	r.a = nil
	println("  dropped it")

	println("local variable")
	local(r.class)
	println("  returned")
}

//go:noinline
func twoReferences(r *refs) {
	r.a = r.class.New(newTracked("a"))
	r.b = r.a
	goobjc.WithAutoreleasePool(func() {
		println("  name", goobjc.GoString(goobjc.Retain(r.a.Send(goobjc.Selector("name")))))
	})
}

//go:noinline
func inArray(r *refs) {
	r.array = goobjc.Own(goobjc.Send(uintptr(goobjc.GetClass("NSMutableArray")), goobjc.Selector("new")))
	r.a = r.class.New(newTracked("b"))
	r.array.Send(goobjc.Selector("addObject:"), r.a.ID())
}

//go:noinline
func emptyArray(r *refs) {
	r.array.Send(goobjc.Selector("removeAllObjects"))
}

//go:noinline
func subclass(r *refs) {
	r.a = r.sub.New(newTracked("c"))
}

//go:noinline
func local(class goobjc.Class) {
	o := class.New(newTracked("d"))
	println("  made", o != nil)
}
