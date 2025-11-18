package main

import "fmt"

func maps() {
	
}

func declare_map() {
	scores := map[string]int{
		"Alice": 90,
		"Bob":   85,
	}

	scores = make(map[string]int)

	//adding and updating a value in the map
	scores["Charlie"] = 95
	scores["Alice"] = 92 // update existing
	fmt.Println(scores) // {"Alice": 92, "Bob": 85, "Charlie": 95}

	//deleting a value from the map
	delete(scores, "Bob")
	fmt.Println(scores) // {"Alice": 92, "Charlie": 95}

	//checking if a key exists in the map
	value, exists := scores["David"]
	if exists {
		fmt.Println("David's score:", value)
	} else {
		fmt.Println("David not found")
	}

	//size of the map
	fmt.Println(len(scores))
}