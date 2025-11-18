package main

import "fmt"

func loops() {
	sum_of_even_numbers();
	reverse_number();
}

func for_loop_with_break_and_continue() {
	for i := 1; i <= 10; i++ {
		if i == 5 {
			continue // skip 5
		}
		if i == 8 {
			break // stop the loop completely
		}
		fmt.Println(i)
	}
	
}

func while_loop() {
	count := 0
	for count < 3 {
		fmt.Println("Count:", count)
		count++
	}

}

func loop_over_slice() {
	nums:= []int{10, 20, 30, 40}

	for index, value := range nums {
		fmt.Println("Index:", index, "Value:", value)
	}

	for _, value := range nums {
		fmt.Println("Value:", value)
	}

}

func loop_over_string() {
	name := "John"
	for index, char := range name {
		fmt.Println("Index:", index, "Character:", string(char))
	}
}

func loop_over_map() {
	person := map[string]string{
		"name": "John",
		"age": "20",
		"city": "New York",
	}

	for key, value := range person {
		fmt.Println("Key:", key, "Value:", value)
	}
}

func sum_of_even_numbers() {
	var num int
	fmt.Scan(&num)

	sum:=0

	for i:=0; i<=num; i+=2 {
		sum += i
	}

	fmt.Println("Sum of even numbers:", sum)
}

func reverse_number() {
	var num int
	fmt.Scan(&num)

	reverse:=0

	for num > 0 {
		rem := num %10
		reverse = reverse * 10 + rem
		num /= 10
	}

	fmt.Println("Reverse of the number:", reverse)
}