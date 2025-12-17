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
		var listCommand = handleWithDoubleQuote(nomalizeCommand)
		var mainCommand = listCommand[0]
		switch mainCommand {
		case EXIT:
			{
				close()
				break
			}
		case ECHO:
			{
				fmt.Println(strings.Join(listCommand[1:], " "))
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
				externalCommand(listCommand)
			}
		}
	}
}

func isDoubleQuoteEscapable(r rune) bool {
	return r == '\\' || r == '"' || r == '$' || r == '`' || r == '\n'
}

func handleWithDoubleQuote(command string) []string {
	type Mode int

	const (
		NORMAL Mode = iota
		DOUBLE
		SINGLE
	)

	if strings.TrimSpace(command) == "" {
		return nil
	}

	var result []string
	var currentToken string
	MODE := NORMAL
	isEscaped := false

	for _, char := range command {

		if isEscaped {
			if MODE == DOUBLE && !isDoubleQuoteEscapable(char) {
				// backslash was literal
				currentToken += "\\"
			}
			currentToken += string(char)
			isEscaped = false
			continue
		}

		switch {
		case char == '"':
			{
				if MODE == NORMAL {
					MODE = DOUBLE
				} else if MODE == DOUBLE {
					MODE = NORMAL
				} else {
					currentToken += `"`

				}
			}
		case char == '\'':
			{
				if MODE == NORMAL {
					MODE = SINGLE
				} else if MODE == SINGLE {
					MODE = NORMAL
				} else {
					currentToken += "'"
				}

			}
		case char == '\\':
			{
				if MODE == SINGLE {
					currentToken += `\`
				} else {
					isEscaped = true

				}
			}
		case char == ' ':
			{
				if MODE == NORMAL {
					if currentToken != "" {
						result = append(result, currentToken)
						currentToken = ""
					}
				} else {
					currentToken += string(char)
				}
			}
		default:
			currentToken += string(char)
		}
	}
	if currentToken != "" {
		result = append(result, currentToken)
	}
	return result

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

func externalCommand(command []string) {

	mainCommand := command[0]
	_, err := exec.LookPath(mainCommand)
	if err == nil {
		cmd := exec.Command(mainCommand, command[1:]...)
		stdoutStderr, err := cmd.CombinedOutput()
		if err != nil {
			fmt.Printf("%s\n", err.Error())
		}
		fmt.Printf("%s", stdoutStderr)
	} else {

		fmt.Println(mainCommand + ": command not found")
	}
}
