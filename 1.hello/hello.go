package main

import "fmt"

// Run `go mod tidy` to install this package
import "rsc.io/quote/v4"
import "example/greetings"

func main() {
	fmt.Println("Hello World!")
	fmt.Println(quote.Go())
	message := greetings.SayHello("Rai")
	fmt.Println(message)
}
