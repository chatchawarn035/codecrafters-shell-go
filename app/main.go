package main

import (
	"bufio"
	"fmt"
	"os"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

func main() {
	for true {
		// TODO: Uncomment the code below to pass the first stage
		fmt.Print("$ ")

		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Println("Command not found")
		}
		var mainCommand = command[:len(command)-1]
		if mainCommand == "exit" {
			os.Exit(0)
		}
		fmt.Println(mainCommand + ": command not found")
	}
}
