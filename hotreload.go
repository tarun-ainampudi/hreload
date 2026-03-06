package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"runtime"
)

func parsePath(path string) string {
	if strings.Contains(path, ".") {
		currentDir, err := os.Getwd()
		if err != nil {
			fmt.Printf("\nError getting current directory: %v\n", err)
			return path
		}
		path = strings.Replace(path, ".", currentDir, 1)
	}
	path = strings.ReplaceAll(path, "\\", "/")
	return path
}

func commandHandler(command string,project_path string) {
	fmt.Printf("\nExecuting command: %s\n", command)
	execCmd := exec.Command("cmd", "/C", command)
	execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr
	execCmd.Dir = project_path
	err := execCmd.Run()
	if err != nil {
		fmt.Printf("\nError executing command: %v\n", err)
	}else{
	fmt.Printf("\nCommand executed successfully\n")
	}
}

func main() {

	root := flag.String("root", "", "path to the project folder")
	build := flag.String("build", "", "command to build the project")
	execCmd := flag.String("exec", "", "command to execute the project")
	flag.Parse()

	if *root == "" || *build == "" || *execCmd == "" {
	fmt.Printf("\nInclude .exe for output file in build command and for exec command if windows\n")
	flag.Usage()
	fmt.Printf("\n")
	return
	}else{
	//Write all the print statements in to a log file
	fmt.Printf("\nHotreload is running with root: %s, build command: %s, exec command: %s\n", *root, *build, *execCmd)
	fmt.Printf("\nRoot path: %s\n", *root)
	project_path := parsePath(*root)
	fmt.Printf("\nParsed root path: %s\n", project_path)
	commandHandler(*build, project_path)
	if runtime.GOOS == "windows" {
		*execCmd = strings.ReplaceAll(*execCmd, "/", "\\")
	}
	commandHandler(*execCmd, project_path)
	}
}