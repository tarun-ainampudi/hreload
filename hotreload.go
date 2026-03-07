package main

import (
	"flag"
	"fmt"
	"time"
	"os"
	"os/signal"
	"os/exec"
	"strings"
	"runtime"
	"io"
	"github.com/fsnotify/fsnotify"
)

//./hotreload --root ./project --build "go build -buildvcs=false -o ./bin/server ./cmd/server" --exec ./bin/server
//hotreload --root ./project --build "go build -o ./bin/server.exe ./cmd/server" --exec "./bin/server.exe"

var execCmd *exec.Cmd
var buildCmd *exec.Cmd
var logFile *os.File
var watcher *fsnotify.Watcher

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

func executionHandler(exec_command string,project_path string) {
	logHandler(fmt.Sprintf("Execution command: %s", exec_command))
	if runtime.GOOS == "windows" {
		exec_command = strings.ReplaceAll(exec_command, "/", "\\")
		execCmd = exec.Command("cmd","/c",exec_command)
	}else{
		execCmd = exec.Command("sh","-c",exec_command)
		setProcessGroup(execCmd)
	}
	writer := io.MultiWriter(os.Stdout, logFile)
	execCmd.Stdout = writer
	execCmd.Stderr = writer
	execCmd.Dir = project_path
	var err error
	err = execCmd.Start()
	logHandler(fmt.Sprintf("Starting command with Process ID: %d", execCmd.Process.Pid))
	if err != nil {
		logHandler(fmt.Sprintf("Error executing command: %v", err))
	}else{
		logHandler("Command executed successfully")
	}
}

func buildNdExec(build_command string, execCmdStr string, project_path string) {
	logHandler(fmt.Sprintf("Build command: %s", build_command))
	if runtime.GOOS == "windows" {
		buildCmd = exec.Command("cmd","/c",build_command)
	}else{
		buildCmd = exec.Command("sh","-c",build_command)
		setProcessGroup(buildCmd)
	}
	writer := io.MultiWriter(os.Stdout, logFile)
	buildCmd.Stdout = writer
	buildCmd.Stderr = writer
	buildCmd.Dir = project_path
	var err error
	err = buildCmd.Start()
	if err != nil {
		logHandler(fmt.Sprintf("Error building: %v", err))
	}
	logHandler(fmt.Sprintf("Build started PID: %d", buildCmd.Process.Pid))
	go func() {
		err := buildCmd.Wait()

		if err != nil {
			logHandler(fmt.Sprintf("Build failed: %v", err))
			return
		}

		logHandler("Build completed successfully")

		executionHandler(execCmdStr, project_path)
	}()
}

// handleShutdown sets up a signal handler that listens for interrupt signals (Ctrl+C).
// When an interrupt is received, it performs a graceful shutdown by stopping the current process,
// closing the file watcher if it exists, and closing the log file if it exists before exiting.
func handleShutdown() {
	sigChan := make(chan os.Signal, 1)

	signal.Notify(sigChan, os.Interrupt)

	go func() {
		<-sigChan

		logHandler("Ctrl+C detected. Shutting down...")

		stopProcess(execCmd)
		stopProcess(buildCmd)

		if watcher != nil {
			logHandler("Closing file watcher and exiting")
			watcher.Close()
		}

		if logFile != nil {
			logHandler("Closing log file")
			logHandler("---------Hotreload process Ends---------")
			logFile.Sync()
			logFile.Close()
		}

		close(sigChan)
		os.Exit(0)
	}()
}

func stopProcess(stopCmd *exec.Cmd) {
	if stopCmd == nil || stopCmd.Process == nil {
		logHandler("stopCmd or Process is nil, cannot stop process")
		return
	}

	pid := stopCmd.Process.Pid
	logHandler(fmt.Sprintf("Stopping process PID: %d", pid))

	killProcess(pid)

	// wait for process to exit to avoid zombies
	done := make(chan error, 1)
	go func() {
		done <- stopCmd.Wait()
	}()

	select {
	case <-done:
		logHandler("Process terminated")
	case <-time.After(1 * time.Second):
		logHandler("Process termination timeout")
	}
}

func main() {
	handleShutdown()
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
		buildNdExec(*build, *var_exec, project_path)
		var err error
		watcher, err = fsnotify.NewWatcher()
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

		// watcher.WatchList()
		// for i := 0; i < len(watcher.WatchList()); i++ {
		// 	fmt.Printf("\nWatching: %s\n", watcher.WatchList()[i])
		// }

	for {
		select {

			case event, ok := <-watcher.Events:
				if !ok {
					logHandler("Watcher events channel closed")
					return
				}

				logHandler(fmt.Sprintf("File event detected: %s", event))

				if event.Has(fsnotify.Write) {
					logHandler(fmt.Sprintf("File modified: %s", event.Name))
					stopProcess(execCmd)
					stopProcess(buildCmd)
					buildNdExec(*build, *var_exec, project_path)
				}

			case err, ok := <-watcher.Errors:
				if !ok {
					logHandler("Watcher errors channel closed")
					return
				}

				logHandler(fmt.Sprintf("File watch Error detected: %v", err))
			}
		}
	}
}