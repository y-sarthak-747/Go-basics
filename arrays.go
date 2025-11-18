package main

import "fmt"

func arrays() {
	reverse_slice();
}

func declare_array() {
	nums := [5]int{10, 20, 30, 40, 50}
	fmt.Println(nums)

	//partial declaration
	nums = [5]int{1, 2}
	fmt.Println(nums) // [1 2 0 0 0]
}

func declare_slice() {
	//slices, which are dynamic and flexible.
	//A slice is a lightweight view of an underlying array.
	slice := []int{10, 20, 30, 40}
	fmt.Println(slice)

	//partial declaration
	slice = []int{1, 2}
	fmt.Println(slice) // [1 2]
}

func declaring_slice_from_array() {
	arr := [5]int{10, 20, 30, 40, 50}
	slice := arr[1:4] // from index 1 up to (but not including) 4
	fmt.Println(slice) // [20 30 40]

	//Changing the slice changes the array too!
	slice[0] = 999
	fmt.Println(arr) // [10 999 30 40 50]

}

func declaring_slice_with_make() {
	slice := make([]int, 3) // creates a slice with 3 elements
	fmt.Println(slice) // [0 0 0]

	slice = make([]int, 3, 5) // creates a slice with 3 elements and capacity of 5
	fmt.Println(slice) // [0 0 0]

	slice = make([]int, 0, 5) // creates a slice with 0 elements and capacity of 5
	fmt.Println(slice) // []

	a := []int{1, 2, 3}
	b := make([]int, len(a))
	copy(b, a)
	b[0] = 99

	//basically a deep copy of the array is created
	fmt.Println(a) // [1 2 3]
	fmt.Println(b) // [99 2 3]
}

func append_to_slice() {
	slice := []int{1, 2, 3}
	slice = append(slice, 4, 5, 6)
	fmt.Println(slice) // [1 2 3 4 5 6]

	slice = append(slice, []int{7, 8, 9}...)
	fmt.Println(slice) // [1 2 3 4 5 6 7 8 9]
}

func multi_dimensional_slice() {
	matrix := [][]int{
		{1, 2, 3},
		{4, 5, 6},
		{7, 8, 9},
	}
	fmt.Println(matrix) // [[1 2 3] [4 5 6] [7 8 9]]

	matrix[0][0] = 99
	fmt.Println(matrix) // [[99 2 3] [4 5 6] [7 8 9]]
}

func reverse_slice() {
	var num int;
	fmt.Scan(&num);

	slice := make([]int, num)

	for i:=0; i<num; i++ {
		fmt.Scan(&slice[i])
	}

	//so basically, i, j := 0
	// we can use := only once and same goes for = operator
	for i, j := 0, num-1; i < j; i, j = i+1, j-1 {
		temp := slice[i]
		slice[i] = slice[j]
		slice[j] = temp
	}

	fmt.Println(slice)
 }