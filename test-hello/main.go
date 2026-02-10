package main

import (
	"fmt"

	"github.com/jamendieta/greetings"
)

func main() {

	message, err := greetings.Hello("Jimmy")

	if err != nil {
		fmt.Println("error: ", err)
		return
	}
	fmt.Println(message)
}
