package main

import (
	"errors"
	"fmt"
)

func conditions() {
	var num int
	fmt.Scan(&num);

	if num % 2 == 0 {
		fmt.Println("Even number")
	} else {
		fmt.Println("Odd number")
	}

	fallthrough_example();
}

func largest_number(a, b, c int) {
	if a >= b && a >= c {
		fmt.Println("A is the largest number")
	}
	if b >= a && b >= c {
		fmt.Println("B is the largest number")
	}
	if c >= a && c >= b {
		fmt.Println("C is the largest number")
	}
}

func type_of_character(char string) {
	switch char {
		case "a", "e", "i", "o", "u":
			fmt.Println("Vowel")
		case "1", "2", "3", "4", "5", "6", "7", "8", "9", "0":
			fmt.Println("Digit")
		case "!", "@", "#", "$", "%", "^", "&", "*", "(", ")", "_", "-", "+", "=", "?", "/", ".", ",", ";", ":", "|", "~", "`", "]", "[", "{", "}":
			fmt.Println("Symbol")
		default:
			fmt.Println("Consonant")
	}
}

func if_else_with_fn_call(a, b int) {
	//we can apply condition only the variables we declare on this fn call
	if result, err := divide(10, 2); err == nil {
		fmt.Println("Result:", result)
	} else {
		fmt.Println("Error:", err)
	}
}

func divide(a, b int) (int, error) {
	if b == 0 {
		return 0, errors.New("division by zero")
	}
	return a/b, nil
}

func fallthrough_example() {
	//unlike java there is no break statement in go, here code will break automatically
	//so if we want to execute the code of the next case we use fallthrough keyword
	num := 1

switch num {
case 1:
    fmt.Println("One")
    fallthrough
case 2:
    fmt.Println("Two")
default:
    fmt.Println("Other")
}

}