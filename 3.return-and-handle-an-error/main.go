package main

// import a multiples packages

import (
	"errors"
	"fmt"
	"log"
)

func sayHello(name string) (string, error) {
	if(name == ""){
		return "", errors.New("empty name")
	}

	return fmt.Sprint("Hello, ", name, "!"), nil
}

func main(){
	log.SetPrefix("greetings: ")
	// log.SetFlags(0)
	log.Println("Hello World!")

	message, err := sayHello("")
	if err != nil {
		// log.Fatal() immediately return os.Exit(1)
		log.Fatal(err)
	}

	log.Print(message)
}
