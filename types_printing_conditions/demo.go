package main

import (
	"fmt"
	"strconv"
)

// go looks for entrypoint main
func main() {

	//explicit assignment
	// var x uint8 = 2
	// //implicit assignment, can't change type later
	// //here, instead of int being default, it will be a uint
	// y := uint(0)
	// fmt.Println(x, y)
	// fmt.Printf("%T", y)

	a := -1000
	b := int8(a)
	fmt.Println(a, b)

	v := false
	fmt.Printf("%v", v)

	//rounds up
	t := 7.8762
	fmt.Printf("\"%.2f%%\"", t)

	//Sprintf, creates a string won't print it out
	//create a formatted string and use it later
	// r := fmt.Sprintf("\"%10.2f%%", x)
	// fmt.Println(r)
	// y= "hello", won't work changes type

	first := uint8(8)
	second := 1000
	total := first + uint8(second)
	fmt.Println(total)

	third := "hi"
	fourth := 2
	total_2 := third + string(fourth)
	fmt.Println(total_2)

	random := "1234"
	converted, error := strconv.Atoi(random)
	converted_2, error := strconv.ParseInt(random, 10, 32)
	fmt.Println(converted, error)
	fmt.Println(converted_2, error)

	x := 2
	if x < 3 {
		fmt.Println("run")
	} else if x > 4 {
		fmt.Println("else if")
	} else {
		fmt.Println("else")
	}

	f := -1
	switch {
	case f < 1:
		fmt.Println("1")
		fallthrough
	case f < 2:
		fmt.Println("2")
	default:
		fmt.Println("Not 1 or 2")
	}

	h := "h"
	switch {
	case h == "a", h == "b", h == "h":
		fmt.Println("bang")
	default:
		fmt.Println("no hits")
	}

	for idx := 0; idx < 10; idx++ {
		fmt.Println(idx)

	}

	idx := 0
	for idx < 2 {
		fmt.Println(idx)
		idx += 1
	}

	str := "hello world"

	//this accesses 4 bytes at at ime
	for _, char := range str {
		fmt.Printf("%c", char)
	}

	//this accesses one byte at a time, no good for strings with non-ascii characters
	for idx := 0; idx < len(str); idx++ {
		fmt.Printf("%c", str[idx])
	}
}
