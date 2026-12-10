// Go string to NSString and back. Runs with or without -gc=rc.
package main

import "github.com/willie/goobjc"

func main() {
	goobjc.WithAutoreleasePool(run)
}

func run() {
	length := goobjc.Selector("length")
	for _, s := range []string{"", "ascii", "héllo wörld", "日本語", "emoji 🙂 ok", "nul\x00inside"} {
		ns := goobjc.NSString(s)
		back := goobjc.GoString(ns)
		println(back == s, len(s), int(ns.Send(length)))
	}

	// Strings made by Foundation come back too.
	upper := goobjc.NSString("straße").SendObject(goobjc.Selector("uppercaseString"))
	println(goobjc.GoString(upper))

	println("invalid UTF-8 gives nil:", goobjc.NSString("\xff") == nil)
}
