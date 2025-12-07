package main

import (
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
)

// Ensures gofmt doesn't remove the "fmt" import in stage 1 (feel free to remove this!)
var _ = fmt.Print

const EXIT = "exit"
const ECHO = "echo"
const TYPE = "type"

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

		switch mainCommand {
		case EXIT:
			{
				close()
				break
			}
		case ECHO:
			{
				command = command[len(ECHO)+1:]
				fmt.Print(command)
				break
			}
		case TYPE:
			{
				listMainCommand := [3]string{EXIT, ECHO, TYPE}
				command := listCommand[1]
				path, err := exec.LookPath(command)
				if slices.Contains(listMainCommand[:], command) {
					fmt.Println(command + " is a shell builtin")
				} else if err == nil {
					fmt.Println(command + " is " + path)
				} else {
					fmt.Println(command + ": not found")
				}
				break
			}
		default:
			{
				fmt.Println(mainCommand + ": command not found")
			}
		}
	}
}

func close() {
	os.Exit(0)
}
