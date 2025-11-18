package main

import "fmt"

func pointers() {
	
}

func declare_pointer() {
	x := 10
    p := &x // p now holds the address of x

    fmt.Println("x:", x)
    fmt.Println("p:", p)  // prints memory address
    fmt.Println("*p:", *p) // dereference — get the value stored at that address

	*p = 100    // modifies x
	fmt.Println(x) // 100
}

func createPointer() *int {
    x := 5
    return &x
}

func pointer_to_struct() {
    p := Person{Name: "Alice", Age: 25}
    q := &p // pointer to struct

    q.Age = 30 // equivalent to (*q).Age = 30
    fmt.Println(p.Age) // 30
}


/*
👉 Everything in Go is passed by value.

Always.

But…
What’s being “passed” might itself contain a reference (like slices, maps, or pointers).
That’s why sometimes things “seem” to change even without pointers.
*/


func increment(x int) {
    x++
    fmt.Println("inside fn:", x)
}

func incrementPtr(x *int) {
    *x++
    fmt.Println("inside fn:", *x)
}


func increament() {
    num := 10
    increment(num)
    fmt.Println("outside fn:", num) // 10

    incrementPtr(&num)
    fmt.Println("outside fn:", num) // 11
}


// ✅ Arrays are pure values — heavy to copy, which is why Go devs prefer slices.
func changeArray(arr [3]int) {
    arr[0] = 99
    fmt.Println("inside fn:", arr) // [99 2 3]
}

func changeArrayExample() {
    a := [3]int{1, 2, 3}
    changeArray(a)
    fmt.Println("outside fn:", a) // [1 2 3]
}


/*
Slices look like arrays, but they’re actually small descriptors that hold:

struct {
    ptr *array
    len int
    cap int
}

*/

func modifySlice(s []int) {
    s[0] = 99
    fmt.Println("inside fn:", s) // [99 2 3]
}

func modifySliceExample() {
    nums := []int{1, 2, 3}
    modifySlice(nums)
    fmt.Println("outside fn:", nums) // [99 2 3]
}

//Append may allocate a new underlying array.

func appendSlice(s []int) {
    s = append(s, 99)
    fmt.Println("inside fn:", s) // [1 2 3 99]
}

func appendSliceExample() {
    nums := []int{1, 2, 3}
    appendSlice(nums)
    fmt.Println("outside fn:", nums) // [1 2 3]
}

//Maps are passed by reference, but their contents are copied.

func modifyMap(m map[string]int) {
    m["Alice"] = 99
    fmt.Println("inside fn:", m) // {"Alice": 99}
}

func modifyMapExample() {
    m := map[string]int{"Alice": 100}
    modifyMap(m)
    fmt.Println("outside fn:", m) // {"Alice": 99}
}



// Structs behave like arrays — copied on pass.
type User struct {
    name string
    age  int
}

func updateAge(u User) {
    u.age++
    fmt.Println("inside fn:", u) // {Sarthak 26}
}

func updateAgeExample() {
    u := User{"Sarthak", 25}
    updateAge(u)
    fmt.Println("outside fn:", u) // {Sarthak 25}
}



type SkillsUser struct {
    name   string
    skills []string
}

func addSkill(u SkillsUser) {
    u.skills[0] = "Go"        // modify existing
    u.skills = append(u.skills, "Docker") // new slice (new backing array)
    fmt.Println("inside fn:", u.skills) // [Go Python Docker]
}

func addSkillExample() {
    u := SkillsUser{"Sarthak", []string{"Java", "Python"}}
    addSkill(u)
    fmt.Println("outside fn:", u.skills) // [Go Python]
}
