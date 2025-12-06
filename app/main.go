package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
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
		var listCommand = strings.Split(command[:len(command)-1], " ")
		var mainCommand = listCommand[0]
		if mainCommand == "exit" {
			os.Exit(0)
		}
		if mainCommand == "echo" {
			command = command[len("echo")+1:]
			fmt.Print(command)
			continue
		} else {
			fmt.Println(mainCommand + ": command not found")
		}
	}
}
