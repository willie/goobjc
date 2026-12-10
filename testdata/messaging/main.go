// Messaging with pointer, integer, BOOL, and float64-result signatures
// against Foundation. Runs with or without -gc=rc.
package main

import (
	"unsafe"

	"github.com/willie/goobjc"
)

var sel = goobjc.Selector

func main() {
	goobjc.WithAutoreleasePool(run)
}

func run() {
	s := goobjc.NSString("héllo, world")
	println("length", int(s.Send(sel("length"))))
	println("characterAtIndex: 1", uint16(s.Send(sel("characterAtIndex:"), 1)))

	hasPrefix := sel("hasPrefix:")
	println("hasPrefix: hé", uint8(s.Send(hasPrefix, goobjc.NSString("hé").ID())) != 0)
	println("hasPrefix: x", uint8(s.Send(hasPrefix, goobjc.NSString("x").ID())) != 0)

	// NSComparisonResult is NSInteger; a negative result must survive.
	println("compare:options:", int(s.Send(sel("compare:options:"), goobjc.NSString("zzz").ID(), 1)))

	// char * argument and a three-argument method mixing objects and integers.
	cstr := []byte("abc\x00")
	abc := goobjc.Retain(goobjc.Send(uintptr(goobjc.GetClass("NSString")), sel("stringWithUTF8String:"), uintptr(unsafe.Pointer(&cstr[0]))))
	padded := goobjc.Retain(abc.Send(sel("stringByPaddingToLength:withString:startingAtIndex:"), 7, goobjc.NSString("-+").ID(), 1))
	println("padded", goobjc.GoString(padded))

	// char * output argument with BOOL result.
	var buf [16]byte
	ok := uint8(abc.Send(sel("getCString:maxLength:encoding:"), uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)), 4)) != 0
	println("getCString:", ok, string(buf[:3]))

	println("doubleValue", goobjc.NSString("3.25").SendFloat64(sel("doubleValue")))

	// Converting a negative integer variable to uintptr sign-extends it.
	i32, i16 := int32(-7), int16(-2)
	number := goobjc.GetClass("NSNumber")
	minus7 := goobjc.Retain(goobjc.Send(uintptr(number), sel("numberWithInt:"), uintptr(i32)))
	println("numberWithInt: -7 intValue", int32(minus7.Send(sel("intValue"))))
	println("numberWithInt: -7 longLongValue", int64(minus7.Send(sel("longLongValue"))))
	println("numberWithInt: -7 doubleValue", minus7.SendFloat64(sel("doubleValue")))
	short := goobjc.Retain(goobjc.Send(uintptr(number), sel("numberWithShort:"), uintptr(i16)))
	println("numberWithShort: -2 shortValue", int16(short.Send(sel("shortValue"))))
	yes := goobjc.Retain(goobjc.Send(uintptr(number), sel("numberWithBool:"), 1))
	println("numberWithBool: YES boolValue", uint8(yes.Send(sel("boolValue"))) != 0)
	no := goobjc.Retain(goobjc.Send(uintptr(number), sel("numberWithBool:"), 0))
	println("numberWithBool: NO boolValue", uint8(no.Send(sel("boolValue"))) != 0)

	array := goobjc.Own(goobjc.Send(uintptr(goobjc.GetClass("NSMutableArray")), sel("new")))
	array.Send(sel("addObject:"), s.ID())
	array.Send(sel("addObject:"), minus7.ID())
	println("count", int(array.Send(sel("count"))))
	first := goobjc.Retain(array.Send(sel("objectAtIndex:"), 0))
	println("objectAtIndex: 0", goobjc.GoString(first), first.ID() == s.ID())
	println("isEqual:", uint8(first.Send(sel("isEqual:"), s.ID())) != 0)
	println("containsObject:", uint8(array.Send(sel("containsObject:"), goobjc.NSString("héllo, world").ID())) != 0)

	joined := array.SendObject(sel("componentsJoinedByString:"), goobjc.NSString(" | "))
	println("componentsJoinedByString:", goobjc.GoString(joined))

	// Five arguments: three NSIntegers, an object, and an option word.
	calendar := goobjc.Retain(goobjc.Send(uintptr(goobjc.GetClass("NSCalendar")), sel("currentCalendar")))
	now := goobjc.Own(goobjc.Send(uintptr(goobjc.GetClass("NSDate")), sel("new")))
	date := goobjc.Retain(calendar.Send(sel("dateBySettingHour:minute:second:ofDate:options:"), 13, 45, 30, now.ID(), 0))
	const hour, minute, second = 1 << 5, 1 << 6, 1 << 7 // NSCalendarUnit
	println("calendar",
		int(calendar.Send(sel("component:fromDate:"), hour, date.ID())),
		int(calendar.Send(sel("component:fromDate:"), minute, date.ID())),
		int(calendar.Send(sel("component:fromDate:"), second, date.ID())))

	var nothing *goobjc.Object
	println("nil receiver", int(nothing.Send(sel("length"))), goobjc.GoString(nothing) == "")
}
