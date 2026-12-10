# goobjc

An Objective-C bridge for TinyGo on macOS: look up classes and selectors, send
messages, convert strings, and define Objective-C classes whose methods are Go
functions.

```
tinygo run -gc=rc -scheduler=none ./yourprogram
```

Messaging and strings work with any `-gc`; defining classes needs `-gc=rc`.

It needs the TinyGo on the `rc-pass` branch of
[willie/tinygo](https://github.com/willie/tinygo/tree/rc-pass), which has
`-gc=rc`.

## Example

```go
package main

/*
#include <stdint.h>
uintptr_t greeterGreeting(uintptr_t self, uintptr_t cmd);
*/
import "C"

import (
	"unsafe"

	"github.com/willie/goobjc"
)

type greeter struct{ name string }

//export greeterGreeting
func greeterGreeting(self, cmd uintptr) uintptr {
	g := (*greeter)(goobjc.Value(self))
	return goobjc.NSString("hello, " + g.name).RetainAutorelease()
}

func main() {
	class := goobjc.NewClass("Greeter", goobjc.GetClass("NSObject"))
	class.AddMethod(goobjc.Selector("greeting"), unsafe.Pointer(C.greeterGreeting), "@@:")
	class.Register()

	goobjc.WithAutoreleasePool(func() {
		g := class.New(unsafe.Pointer(&greeter{"gopher"}))
		s := g.SendObject(goobjc.Selector("greeting"))
		upper := s.SendObject(goobjc.Selector("uppercaseString"))
		println(goobjc.GoString(upper), int(upper.Send(goobjc.Selector("length"))))
	})
}
```

## Ownership

- Raw object pointers are `uintptr`. Nothing counts them.
- An `*Object` owns one reference to its Objective-C object and releases it
  when the last `*Object` reference goes away.
- `Retain(id)` wraps an object the caller does not own (the result of most
  methods, an argument to a Go method). `Own(id)` wraps one the caller owns:
  the result of `alloc`, `new`, `copy`, `mutableCopy`, or `init` after
  `alloc`. `NSString` and `Class.New` return owned objects; `SendObject`
  retains its result.
- A Go method returns an object with `o.RetainAutorelease()`. An `alloc`,
  `new`, `copy` or `mutableCopy` method returns an owned one:
  `goobjc.Send(o.ID(), goobjc.Selector("retain"))`. An `init` method returns
  `self` as it is.
- Run everything on one thread, including the last release of an instance
  of a Go class.
- Methods that return autoreleased objects need an autorelease pool:
  `WithAutoreleasePool`.
- An instance of a Go class keeps its Go value alive until it is
  deallocated. The value is there for Go methods called from the
  superclass's `init` and `dealloc`. Go classes must not define `dealloc`. A Go value that refers
  back to its own instance is a cycle and is never freed.
- Under `-gc=rc` a reference held by a local variable is dropped when the
  function returns, not when the variable is overwritten.

## Tests

`tinygo test` starts goroutines, which `-gc=rc` does not have, so the tests
are programs under `testdata/` with expected output, run by a standard Go test:

```
TINYGO=/path/to/tinygo go test .
```
