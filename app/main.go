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
const PWD = "pwd"
const CD = "cd"

func main() {
	for true {
		// TODO: Uncomment the code below to pass the first stage
		fmt.Print("$ ")

		command, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil {
			fmt.Println("Command not found")
		}

		var nomalizeCommand = strings.ReplaceAll(command, "\n", "")
		var listCommand = strings.Split(nomalizeCommand, " ")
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
				fmt.Print(handleSpecialCharacters(command))
				break
			}
		case PWD:
			{
				dir, err := os.Getwd()
				if err != nil {
					fmt.Println(err) // Handle error if unable to get the directory
				}
				fmt.Println(dir)
				break
			}
		case TYPE:
			{
				printType(listCommand)
				break
			}
		case CD:
			{
				changeDirectory(listCommand[1:])
				break
			}
		default:
			{
				externalCommand(nomalizeCommand)
			}
		}
	}
}

func handleSpecialCharacters(command string) string {
	if strings.TrimSpace(command) == "" {
		return ""
	}

	inQuote := false

	var cleanTokens []string

	for _, char := range command {
		switch char {
		case '\'':
			{
				inQuote = !inQuote

			}
		case ' ':
			{
				if inQuote {
					cleanTokens = append(cleanTokens, string(char))
				} else {
					txt := strings.Join(cleanTokens, "")
					if len(cleanTokens) > 0 && !strings.HasSuffix(txt, " ") {
						cleanTokens = append(cleanTokens, string(char))
					}
				}
			}
		default:
			cleanTokens = append(cleanTokens, string(char))
		}
	}
	return strings.Join(cleanTokens, "")

}

func printType(listCommand []string) {
	listMainCommand := []string{EXIT, ECHO, TYPE, PWD, CD}
	command := listCommand[1]
	path, err := exec.LookPath(command)
	if slices.Contains(listMainCommand[:], command) {
		fmt.Println(command + " is a shell builtin")
	} else if err == nil {
		fmt.Println(command + " is " + path)
	} else {
		fmt.Println(command + ": not found")
	}
}

func changeDirectory(listCommand []string) {
	var path string
	if listCommand[0] == "~" {
		path = os.Getenv("HOME")
	} else {
		path = strings.Join(listCommand, "")

	}
	err := os.Chdir(path)
	if err != nil {
		fmt.Println("cd: " + path + ": No such file or directory")
	}
}

func close() {
	os.Exit(0)
}

func externalCommand(command string) {
	nomalizeCommand := handleSpecialCharacters(command)
	var listCommand = strings.Split(nomalizeCommand, " ")
	mainCommand := listCommand[0]
	_, err := exec.LookPath(mainCommand)
	if err == nil {
		cmd := exec.Command(mainCommand, listCommand[1:]...)
		stdoutStderr, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("%s\n", err.Error())
		}
		fmt.Printf("%s", stdoutStderr)
	} else {

		fmt.Println(mainCommand + ": command not found")
	}
}
