// A class with Go methods, called by Foundation: description from
// componentsJoinedByString:, compare: from sortedArrayUsingSelector:, isEqual:
// and hash from containsObject:. The Go values are freed when Foundation
// lets go of the instances. Needs -gc=rc.
package main

/*
#include <stdint.h>
uintptr_t wordDescription(uintptr_t self, uintptr_t cmd);
long long wordCompare(uintptr_t self, uintptr_t cmd, uintptr_t other);
unsigned char wordIsEqual(uintptr_t self, uintptr_t cmd, uintptr_t other);
uintptr_t wordHash(uintptr_t self, uintptr_t cmd);
long long wordSum(uintptr_t self, uintptr_t cmd, long long a, long long b, long long c, long long d, long long e, long long f);
*/
import "C"

import (
	"hash/fnv"
	"runtime"
	"unsafe"

	"github.com/willie/goobjc"
)

var sel = goobjc.Selector

type word struct {
	text string
	rank int
}

func newWord(class goobjc.Class, text string, rank int) *goobjc.Object {
	w := &word{text, rank}
	runtime.SetFinalizer(w, func(w *word) { println("  freed", w.text) })
	return class.New(unsafe.Pointer(w))
}

func value(self uintptr) *word { return (*word)(goobjc.Value(self)) }

//export wordDescription
func wordDescription(self, cmd uintptr) uintptr {
	return goobjc.NSString(value(self).text).RetainAutorelease()
}

//export wordCompare
func wordCompare(self, cmd, other uintptr) int {
	return compare(value(self).rank, value(other).rank) // NSOrderedAscending is -1
}

func compare(a, b int) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

//export wordIsEqual
func wordIsEqual(self, cmd, other uintptr) bool {
	if uint8(goobjc.Send(other, sel("isKindOfClass:"), goobjc.Send(self, sel("class")))) == 0 {
		return false
	}
	return value(self).text == value(other).text
}

//export wordHash
func wordHash(self, cmd uintptr) uintptr {
	h := fnv.New64a()
	h.Write([]byte(value(self).text))
	return uintptr(h.Sum64())
}

//export wordSum
func wordSum(self, cmd uintptr, a, b, c, d, e, f int) int {
	return a + b + c + d + e + f
}

type state struct {
	class goobjc.Class
	array *goobjc.Object
	set   *goobjc.Object
}

func main() {
	s := new(state)
	s.class = goobjc.NewClass("GoWord", goobjc.GetClass("NSObject"))
	s.class.AddMethod(sel("description"), unsafe.Pointer(C.wordDescription), "@@:")
	s.class.AddMethod(sel("compare:"), unsafe.Pointer(C.wordCompare), "q@:@")
	s.class.AddMethod(sel("isEqual:"), unsafe.Pointer(C.wordIsEqual), "B@:@")
	s.class.AddMethod(sel("hash"), unsafe.Pointer(C.wordHash), "Q@:")
	s.class.AddMethod(sel("sum:b:c:d:e:f:"), unsafe.Pointer(C.wordSum), "q@:qqqqqq")
	s.class.Register()

	goobjc.WithAutoreleasePool(func() { fill(s) })
	println("filled")
	goobjc.WithAutoreleasePool(func() { use(s) })
	println("used")
	s.set = nil
	println("dropped the set")
	s.array = nil
	println("dropped the array")
}

//go:noinline
func fill(s *state) {
	s.array = goobjc.Own(goobjc.Send(uintptr(goobjc.GetClass("NSMutableArray")), sel("new")))
	for i, text := range []string{"gamma", "alpha", "beta"} {
		s.array.Send(sel("addObject:"), newWord(s.class, text, []int{3, 1, 2}[i]).ID())
	}
	s.set = goobjc.Retain(goobjc.Send(uintptr(goobjc.GetClass("NSSet")), sel("setWithArray:"), s.array.ID()))
}

//go:noinline
func use(s *state) {
	comma := goobjc.NSString(",")
	println("description:", goobjc.GoString(s.array.SendObject(sel("componentsJoinedByString:"), comma)))

	sorted := goobjc.Retain(s.array.Send(sel("sortedArrayUsingSelector:"), uintptr(sel("compare:"))))
	println("sorted:", goobjc.GoString(sorted.SendObject(sel("componentsJoinedByString:"), comma)))

	beta := newWord(s.class, "beta", 0)
	delta := newWord(s.class, "delta", 0)
	contains := sel("containsObject:")
	println("array containsObject: beta", uint8(s.array.Send(contains, beta.ID())) != 0)
	println("array containsObject: delta", uint8(s.array.Send(contains, delta.ID())) != 0)
	println("set containsObject: beta", uint8(s.set.Send(contains, beta.ID())) != 0)
	println("set containsObject: delta", uint8(s.set.Send(contains, delta.ID())) != 0)
	println("array containsObject: string", uint8(s.array.Send(contains, comma.ID())) != 0)

	println("sum:b:c:d:e:f:", int(beta.Send(sel("sum:b:c:d:e:f:"), 1, 2, 3, 4, 5, 6)))
}
