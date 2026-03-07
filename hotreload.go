package main

import (
	"flag"
	"fmt"
	"time"
	"os"
	"os/exec"
	"strings"
	"runtime"
	"io"
	"github.com/fsnotify/fsnotify"
)

//./hotreload --root ./project --build "go build -buildvcs=false -o ./bin/server ./cmd/server" --exec ./bin/server
//hotreload --root ./project --build "go build -o ./bin/server.exe ./cmd/server" --exec "./bin/server.exe"

var execCmd *exec.Cmd
var logFile *os.File

func logHandler(message string) {
	fmt.Printf("%s\n", message)
	if logFile == nil {
		var err error
		logFile, err = os.OpenFile("hotreload.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			fmt.Printf("\nError creating log file: %v\n", err)
			return
		}
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	logFile.WriteString(fmt.Sprintf("[%s] %s\n", timestamp, message))
}

func parsePath(path string) string {
	if strings.Contains(path, ".") {
		currentDir, err := os.Getwd()
		if err != nil {
			logHandler(fmt.Sprintf("Error getting current directory: %v", err))
			return path
		}
		path = strings.Replace(path, ".", currentDir, 1)
	}
	path = strings.ReplaceAll(path, "\\", "/")
	return path
}

func commandHandler(command string,project_path string) {
	logHandler(fmt.Sprintf("Executing command: %s", command))
	if runtime.GOOS == "windows" {
		execCmd = exec.Command("cmd","/c",command)
	}else{
		execCmd = exec.Command("sh","-c",command)
		setProcessGroup(execCmd)
	}
	writer := io.MultiWriter(os.Stdout, logFile)
	execCmd.Stdout = writer
	execCmd.Stderr = writer
	execCmd.Dir = project_path
	err := execCmd.Start()
	if err != nil {
		logHandler(fmt.Sprintf("Error executing command: %v", err))
	}else{
		logHandler("Command executed successfully")
	}
}

func main() {

	root := flag.String("root", "", "path to the project folder")
	build := flag.String("build", "", "command to build the project")
	var_exec := flag.String("exec", "", "command to execute the project")
	flag.Parse()

	if *root == "" || *build == "" || *var_exec == "" {
	fmt.Printf("\nInclude .exe for output file in build command and for exec command if windows\n")
	flag.Usage()
	fmt.Printf("\n")
	return
	}else{
		logHandler("--------Hotreload process Starts--------")
		logHandler(fmt.Sprintf("Hotreload is running with root: %s, build command: %s, exec command: %s", *root, *build, *var_exec))
		logHandler(fmt.Sprintf("Root path: %s", *root))
		var project_path string = parsePath(*root)
		logHandler(fmt.Sprintf("Parsed root path: %s", project_path))
		commandHandler(*build, project_path)
		if runtime.GOOS == "windows" {
			*var_exec = strings.ReplaceAll(*var_exec, "/", "\\")
		}
		time.Sleep(1000 * time.Millisecond)//to avoid file not exist error
		commandHandler(*var_exec, project_path)
		
		watcher, err := fsnotify.NewWatcher()
		defer logHandler("Watcher closed")
		defer watcher.Close()
		if err != nil {
			logHandler(fmt.Sprintf("Error creating watcher: %v", err))
			return
		}
		build_parts := strings.Split(*build, " ")
		if len(build_parts) == 0 {
			logHandler("Invalid build command")
			return
		}
		watch_path := build_parts[len(build_parts)-1]
		watch_path = strings.Replace(watch_path, ".", "",1)
		logHandler(fmt.Sprintf("Adding %s to watcher", project_path+watch_path))
		watcher.Add(project_path+watch_path)
		logHandler(fmt.Sprintf("Process ID: %d", execCmd.Process.Pid))

		// watcher.WatchList()
		// for i := 0; i < len(watcher.WatchList()); i++ {
		// 	fmt.Printf("\nWatching: %s\n", watcher.WatchList()[i])
		// }

		for {
		select {
		case event := <-watcher.Events:
			logHandler(fmt.Sprintf("File event detected: %s", event))
			if event.Has(fsnotify.Write) {
				logHandler(fmt.Sprintf("File modified: %s", event.Name))
                logHandler("Killing the running process")
				logHandler(fmt.Sprintf("Process ID: %d", execCmd.Process.Pid))
				pid := execCmd.Process.Pid
				killProcess(pid)
				time.Sleep(900 * time.Millisecond)//to avoid file not exist error
				commandHandler(*build, project_path)
				time.Sleep(900 * time.Millisecond)//to avoid file not exist error
				commandHandler(*var_exec, project_path)
			}
		case err := <-watcher.Errors:
			logHandler(fmt.Sprintf("File watch Error detected: %v", err))
			}
		}
		logHandler("--------Hotreload process Ends--------")
	}
}