package main

import (
	"fmt"
	"reflect"
	"strconv"
)

func basics() {
	var name string
	var age int
	fmt.Println("Hey enter your name and age: ")
	fmt.Scan(&name, &age)

	//this shows that printf can be used for formatting strings but println cant be
	fmt.Printf("Your name is: %s and age is: %d\n", name, age)

	fmt.Println("Your name is: %s and age is: %d", name, age)

	fmt.Println("length of the name is: ", len(name))
	fmt.Println("first character of the name is: ", name[0] - 'a')

	//coversions of string to number and vise versa
	s := "25"
    n, _ := strconv.Atoi(s) // string to int
    fmt.Println(n + 5)

	str := strconv.Itoa(age)
	fmt.Println("My age is " + str)

	priceStr := "19.99"
	price, _ := strconv.ParseFloat(priceStr, 64)
	fmt.Println(price + 10)
	


	//to get the type of the variable
	fmt.Println("type of the name variable is: ", reflect.TypeOf(name))

	//this is used for formatting the strings
	new_string := fmt.Sprintf("Yout name is: %s and age is: %d", name, age)
	fmt.Println(new_string)

	sum, diff, prod, dic, rem := calculator(10, 20)
	fmt.Println(sum, diff, prod, dic, rem)

	area := areaOfCircle(10)
	fmt.Println(area)

	a, b := swap(10, 20)
	fmt.Println(a, b)

}

func calculator(a, b int) (int, int, int, float64, int) {
	return a+b, a-b, a*b, float64(a)/float64(b), a%b
}

func areaOfCircle(radius int) float64 {
	const pi = 3.14
	return pi * float64(radius) * float64(radius)
}

func swap(a, b int) (int, int) {
	return b, a
}