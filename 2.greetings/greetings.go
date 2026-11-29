// example of creating a module
package greetings

import "fmt"

// make sure the first letter is Uppercase if you want to export the function
func SayHello(name string) string {
	// string concat
	message := fmt.Sprint("Hello, ", name, "!")
	return message
}