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
void lifetimeHook(uintptr_t self, uintptr_t cmd);

typedef struct objc_object *id;
typedef struct objc_selector *SEL;
typedef struct objc_class *Class;
typedef void (*IMP)(void);
struct super { id receiver; Class cls; };
Class objc_getClass(const char *name);
SEL sel_registerName(const char *name);
void objc_msgSend(void);
void objc_msgSendSuper(void);
Class objc_allocateClassPair(Class super, const char *name, unsigned long extra);
_Bool class_addMethod(Class cls, SEL name, IMP imp, const char *types);
void objc_registerClassPair(Class cls);

// A class written in C whose init and dealloc call the hook method, which a
// Go subclass defines.
static id baseInit(id self, SEL cmd) {
	struct super sup = {self, objc_getClass("NSObject")};
	self = ((id (*)(struct super *, SEL))objc_msgSendSuper)(&sup, cmd);
	((void (*)(id, SEL))objc_msgSend)(self, sel_registerName("hook"));
	return self;
}

static void baseDealloc(id self, SEL cmd) {
	((void (*)(id, SEL))objc_msgSend)(self, sel_registerName("hook"));
	struct super sup = {self, objc_getClass("NSObject")};
	((void (*)(struct super *, SEL))objc_msgSendSuper)(&sup, cmd);
}

static uintptr_t makeBase(void) {
	Class c = objc_allocateClassPair(objc_getClass("NSObject"), "LifetimeBase", 0);
	class_addMethod(c, sel_registerName("init"), (IMP)baseInit, "@@:");
	class_addMethod(c, sel_registerName("dealloc"), (IMP)baseDealloc, "v@:");
	objc_registerClassPair(c);
	return (uintptr_t)c;
}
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

//export lifetimeHook
func lifetimeHook(self, cmd uintptr) {
	println("  hook", (*tracked)(goobjc.Value(self)).name)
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
	local(r.class, "d")
	println("  returned")

	println("Go methods called by the superclass's init and dealloc")
	hooked := goobjc.NewClass("LifetimeHooked", goobjc.Class(C.makeBase()))
	hooked.AddMethod(goobjc.Selector("hook"), unsafe.Pointer(C.lifetimeHook), "v@:")
	hooked.Register()
	local(hooked, "e")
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
func local(class goobjc.Class, name string) {
	o := class.New(newTracked(name))
	println("  made", o != nil)
}
