package main

import (
	"fmt"
	"net/http"
	"time"
)


func goroutine() {

	// this is a anonymous goroutine
	// here we are defining a function and then calling it as a goroutine
	// no arguments are passed to the function
	go func() {
		fmt.Println("Inside anonymous goroutine!")
	}()
}


func fetch(url string) {
	start := time.Now()
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error fetching:", url, err)
		return
	}
	defer resp.Body.Close()
	fmt.Printf("%s took %v\n", url, time.Since(start))
}


// here we are fetching the data from the url using a goroutine
//here we are using an already defined function fetch to fetch the data from the url
//we are passing the url to the function fetch as a parameter
func goroutine_with_fetch() {
	urls := []string{
		"https://www.google.com",
		"https://www.youtube.com",
		"https://www.facebook.com",
	}
	for _, url := range urls {
		go fetch(url)
	}
	time.Sleep(time.Second * 10)
}