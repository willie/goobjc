//go:build darwin && tinygo && gc.rc

package goobjc

/*
#include <stdint.h>
#include <stdlib.h>

typedef struct objc_object *id;
typedef struct objc_selector *SEL;
typedef struct objc_class *Class;
typedef struct objc_ivar *Ivar;
typedef void (*IMP)(void);

Class objc_allocateClassPair(Class super, const char *name, unsigned long extra);
void objc_registerClassPair(Class cls);
void objc_disposeClassPair(Class cls);
Class object_getClass(id obj);
Class class_getSuperclass(Class cls);
_Bool class_addMethod(Class cls, SEL name, IMP imp, const char *types);
_Bool class_addIvar(Class cls, const char *name, unsigned long size, uint8_t alignLog2, const char *types);
Ivar class_getInstanceVariable(Class cls, const char *name);
long ivar_getOffset(Ivar v);
IMP class_getMethodImplementation(Class cls, SEL name);
SEL sel_registerName(const char *name);
void objc_msgSendSuper(void);

void goobjcDealloc(uintptr_t self, uintptr_t cmd);
void tinygo_release(void *p);

#define GOOBJC_IVAR "goobjcValue"

// goobjc_allocateClass creates a class pair. Below the first Go class in a
// chain it adds the ivar that holds the Go value and the dealloc that clears it.
static uintptr_t goobjc_allocateClass(uintptr_t super, const char *name) {
	Class cls = objc_allocateClassPair((Class)super, name, 0);
	if (!cls) {
		return 0;
	}
	if (!class_getInstanceVariable((Class)super, GOOBJC_IVAR)) {
		if (!class_addIvar(cls, GOOBJC_IVAR, sizeof(void *), 3, "^v") ||
		    !class_addMethod(cls, sel_registerName("dealloc"), (IMP)goobjcDealloc, "v@:")) {
			objc_disposeClassPair(cls);
			return 0;
		}
	}
	return (uintptr_t)cls;
}

// goobjc_slot returns the address of o's Go value, or NULL if o's class was
// not made by NewClass.
static void **goobjc_slot(uintptr_t o) {
	Ivar v = class_getInstanceVariable(object_getClass((id)o), GOOBJC_IVAR);
	if (!v) {
		return 0;
	}
	return (void **)((char *)o + ivar_getOffset(v));
}

struct goobjc_super { id receiver; Class cls; };

// goobjc_superDealloc sends dealloc to the class above the one that
// installed goobjcDealloc, skipping subclasses that override dealloc and
// call super, and Go subclasses that inherit goobjcDealloc.
static void goobjc_superDealloc(uintptr_t o) {
	SEL dealloc = sel_registerName("dealloc");
	Class c = object_getClass((id)o);
	while (class_getMethodImplementation(c, dealloc) != (IMP)goobjcDealloc) {
		c = class_getSuperclass(c);
	}
	while (class_getMethodImplementation(c, dealloc) == (IMP)goobjcDealloc) {
		c = class_getSuperclass(c);
	}
	struct goobjc_super sup = {(id)o, c};
	((void (*)(struct goobjc_super *, SEL))objc_msgSendSuper)(&sup, dealloc);
}

static _Bool goobjc_addMethod(uintptr_t cls, uintptr_t sel, void *imp, const char *types) {
	return class_addMethod((Class)cls, (SEL)sel, (IMP)imp, types);
}

static void goobjc_register(uintptr_t cls) { objc_registerClassPair((Class)cls); }
*/
import "C"

import "unsafe"

// NewClass creates a class named name with superclass super. Add its methods
// with [Class.AddMethod], then call [Class.Register]. Each instance holds one
// Go pointer, its value (see [Class.New] and [Value]); the class's dealloc
// calls the superclass's dealloc and then releases the value, so a Go class
// must not define dealloc itself. A Go value that refers back to its own instance
// forms a cycle, which -gc=rc never frees. The superclass must not copy its
// instances byte for byte, as NSCell does. The copy would share the value
// without a reference to it, and the value would be released twice. NewClass panics if the class
// cannot be created, for example because the name is taken.
func NewClass(name string, super Class) Class {
	cname := C.CString(name)
	defer C.free(unsafe.Pointer(cname))
	c := Class(C.goobjc_allocateClass(C.uintptr_t(super), cname))
	if c == 0 {
		panic("goobjc: cannot create class " + name)
	}
	return c
}

// AddMethod adds a method to c, which must not be registered yet. imp is the
// address of a C function, usually an exported Go function taking
// (self, _cmd uintptr, args...), such as unsafe.Pointer(C.myMethod). types is
// the method's Objective-C type encoding, such as "q@:@". AddMethod panics if
// c already has a method named sel.
func (c Class) AddMethod(sel Sel, imp unsafe.Pointer, types string) {
	ctypes := C.CString(types)
	defer C.free(unsafe.Pointer(ctypes))
	if !C.goobjc_addMethod(C.uintptr_t(c), C.uintptr_t(sel), imp, ctypes) {
		panic("goobjc: cannot add method")
	}
}

// Register makes c usable. Call it once, after adding methods.
func (c Class) Register() {
	C.goobjc_register(C.uintptr_t(c))
}

// New returns a new instance of c, initialized with init, whose Go value is
// value. The instance keeps value alive until it is deallocated. New panics
// if alloc fails or init returns anything but the instance.
func (c Class) New(value unsafe.Pointer) *Object {
	id := Send(uintptr(c), Selector("alloc"))
	if id == 0 {
		panic("goobjc: alloc returned nil")
	}
	*slot(id) = value // the store retains value, and init can use it
	// Another object would not have the value.
	if Send(id, Selector("init")) != id {
		panic("goobjc: init did not return the instance")
	}
	return Own(id)
}

// Value returns the Go value of self, an instance of a class made by
// [NewClass]. It panics for instances of other classes.
func Value(self uintptr) unsafe.Pointer {
	return *slot(self)
}

func slot(o uintptr) *unsafe.Pointer {
	p := (*unsafe.Pointer)(unsafe.Pointer(C.goobjc_slot(C.uintptr_t(o))))
	if p == nil {
		panic("goobjc: object has no Go value")
	}
	return p
}

//export goobjcDealloc
func goobjcDealloc(self, cmd uintptr) {
	// The superclass's dealloc may still call Go methods, and frees the slot.
	value := *slot(self)
	C.goobjc_superDealloc(C.uintptr_t(self))
	C.tinygo_release(value) // the reference the slot held
}
