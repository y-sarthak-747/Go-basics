package main

import "fmt"

func structs() {
	var p1 Person
	p1.Name = "Alice"
	p1.Age = 25
	p1.City = "Delhi"

	p2 := Person{"Bob", 30, "Mumbai"}

	p3 := Person{
		Name: "Charlie",
		Age:  28,
		City: "Pune",
	}

	fmt.Println(p1, p2, p3)

	fmt.Println(p3.Name)
	p3.Age++

	example();
	chainingMethods();


}

type Person struct {
    Name string
    Age  int
    City string
}

/*
func (receiver ReceiverType) methodName(params...) returnType {
    // method body
}


💡 Practical Rule of Thumb
	Use pointer receivers when:
		The method modifies the struct
		The struct is large (performance)
	Use value receivers when:
		The method only reads data
		You want immutable behavior (e.g., utility methods)

*/


func (p Person) greet() {
    fmt.Println("Hello, my name is", p.Name)
}

func (p Person) haveBirthday() {
    p.Age++
    fmt.Println("Inside:", p.Age) // 26
}

func (p *Person) haveBirthdayPtr() {
    p.Age++
    fmt.Println("Inside:", p.Age) // 26
}

func example() {
	p := Person{Name: "Alice", Age: 25}
	p.greet()
	p.haveBirthday()
	fmt.Println(p.Age) // 25

	p.haveBirthdayPtr()
	fmt.Println(p.Age) // 26
}


// Chaining methods
type Counter struct {
    Value int
}

func (c *Counter) Add(v int) *Counter {
    c.Value += v
    return c
}

func (c *Counter) Multiply(v int) *Counter {
    c.Value *= v
    return c
}

func chainingMethods() {
    c := &Counter{}
    c.Add(5).Multiply(3)
    fmt.Println("Result:", c.Value)
}
