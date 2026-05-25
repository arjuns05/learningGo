package main

import "fmt"

func main() {

	arr := [...][2]int{{1, 2}, {1, 2}}
	//array of 2 ints within an array of 2 which contains 2 arrays
	arr[0] = [2]int{5, 6}
	second_arr := [...]int{3, 4, 5}
	fmt.Println(arr)
	second_arr[0] = 6
	fmt.Printf("%T\n", arr)
	fmt.Println(second_arr)
	fmt.Println(len(second_arr))

	new_arr := [...][2]int{{1, 2}, {2, 2}, {3, 2}}
	test(new_arr)
	fmt.Println(new_arr)
}

func test(arr [3][2]int) {
	arr[0] = [2]int{100, 100}
}
