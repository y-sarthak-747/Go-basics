package main

import (
	"fmt"
	"time"
)

func channels() {

	//channel is a way to communicate between goroutines
	//we can send and receive values from the channel
	//it is a blocking operation

	ch := make(chan int)  //here we are creating a channel of type int
	ch <- 10              //sending value to the channel
	val := <-ch           //receiving value from the channel
	fmt.Println(val)
}

func channel_with_goroutine() {
	//first create a channel
	ch := make(chan int)

	//then create a goroutine to send values to the channel
	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i
		}

		//then close the channel to stop sending values
		close(ch)
	}()

	//then receive values from the channel
	for val := range ch {
		fmt.Println(val)
	}

	fmt.Println("Channel closed.")
}

/*
it is true that channel are blocking by nature
but if are using multiple channels and we are waiting on them and we have written conditions like this

msg1 := <-ch1
msg2 := <-ch2
fmt.Println(msg1, msg2)

in this case first program will be blocked and wait for channel_1 value and only after receiving it, it will wait for channel_2
now even if channel_2 is ready, it will not be executed until channel_1 is received
that is why we use select statement to wait on multiple channels, whichever ready first will be executed
*/

func channel_with_select() {
	
	ch1 := make(chan string)
	ch2 := make(chan string)

	go func() {
		time.Sleep(1 * time.Second)
		ch1 <- "Message from ch1"
	}()

	go func() {
		time.Sleep(2 * time.Second)
		ch2 <- "Message from ch2"
	}()

	for i := 0; i < 2; i++ {
		select {
		case msg1 := <-ch1:
			fmt.Println("Received:", msg1)
		case msg2 := <-ch2:
			fmt.Println("Received:", msg2)
		}
	}
}

//we can pass a channel as a parameter to a function
func sendData(ch chan string) {
	ch <- "Hello from sendData!"
}

//we can also restrict the direction of the channel
func sender(ch chan<- int) { // send-only
	for i := 1; i <= 3; i++ {
		ch <- i
	}
	close(ch)
}

func receiver(ch <-chan int) { // receive-only
	for val := range ch {
		fmt.Println("Received:", val)
	}
}

//we can also send channels as return type
func generator() <-chan int {
	ch := make(chan int)

	go func() {
		for i := 1; i <= 3; i++ {
			ch <- i // send value, here if no one is receiving the value, the program will be blocked
		}
		close(ch)
	}()

	return ch
}

func channel_as_return_type() {
	ch := generator()     //here we are receiving the channel as a return type
	for val := range ch { // receive values, here if no one is sending the value, the program will be blocked
		fmt.Println("Got:", val)
	}
}
