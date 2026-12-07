package main

import "fmt"

func main(){
	var a = "initial"
	fmt.Println(a)

	/*
	Integer Types in Go:

	SIGNED INTEGERS:
	Type    Size      Minimum Value                         Maximum Value
	int8    8 bits    -128                                  127
	int16   16 bits   -32,768                               32,767
	int32   32 bits   -2,147,483,648                        2,147,483,647
	int64   64 bits   -9,223,372,036,854,775,808            9,223,372,036,854,775,807


	UNSIGNED INTEGERS:
	Type    Size      Minimum Value    Maximum Value
	uint8   8 bits    0                255
	uint16  16 bits   0                65,535
	uint32  32 bits   0                4,294,967,295
	uint64  64 bits   0                18,446,744,073,709,551,615


	FORMULAS:

	Signed:
	  Minimum = -2^(n-1)
	  Maximum =  2^(n-1) - 1

	Unsigned:
	  Minimum = 0
	  Maximum = 2^n - 1

	Where n = number of bits.
	*/
	var b, c int = 1, 2
	fmt.Println(b, c)

	var intNum int16 = 32767 
	intNum += 1
	fmt.Println(intNum) // -32768 (integer overflow)


	var d = true
	fmt.Println(d)

	var e int
	fmt.Println(e)

	f := "apple"
	fmt.Println(f)



	/*
	========================================
	FLOATING-POINT NUMBERS
	========================================

	float32:
		Size: 32 bits
		Approximate range: ±1.18e-38 to ±3.40e+38
		Precision: ~6-7 decimal digits

	float64:
		Size: 64 bits
		Approximate range: ±2.23e-308 to ±1.80e+308
		Precision: ~15-16 decimal digits


	========================================
	COMPLEX NUMBERS
	========================================

	complex64:
		Size: 64 bits (32-bit real + 32-bit imaginary)
		Range: Each component follows float32 limits.

	complex128:
		Size: 128 bits (64-bit real + 64-bit imaginary)
		Range: Each component follows float64 limits.


	========================================
	BYTE AND RUNE
	========================================

	byte:
		Alias for uint8
		Size: 8 bits
		Range: 0 to 255

	rune:
		Alias for int32
		Size: 32 bits
		Range: -2,147,483,648 to 2,147,483,647
		Represents a Unicode code point (valid values: U+0000 to U+10FFFF,
		excluding surrogate code points).


	========================================
	ARCHITECTURE-DEPENDENT TYPES
	========================================

	int:
		Size: 32 or 64 bits (architecture-dependent)

	uint:
		Size: 32 or 64 bits (architecture-dependent)

	uintptr:
		Size: 32 or 64 bits (architecture-dependent)
		Holds an unsigned integer large enough to store pointer bits.


	========================================
	SPECIAL VALUES
	========================================

	Floating-point types:
		Positive infinity: +Inf
		Negative infinity: -Inf
		Not a Number: NaN

	Complex types:
		Can contain real and imaginary components.
	*/
}
