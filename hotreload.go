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
	"path/filepath"
	"github.com/fsnotify/fsnotify"
)

//./hotreload --root ./project --build "go build -buildvcs=false -o ./bin/server ./cmd/server" --exec ./bin/server
//hotreload --root ./project --build "go build -o ./bin/server.exe ./cmd/server" --exec "./bin/server.exe"

var execCmd *exec.Cmd
var buildCmd *exec.Cmd
var logFile *os.File
var watcher *fsnotify.Watcher

var exactMatch int = 0
var containsMatch int = 1
var noMatch int = 2
var suffixMatch int = 3
var ignoreList []string = []string{"vendor", "node_modules", ".git", "bin", "obj", "dist", "build",".vscode",".idea","New folder"}

func logHandler(message string) string {
	fmt.Printf("%s\n", message)
	if logFile == nil {
		var err error
		logFile, err = os.OpenFile("hotreload.log", os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0666)
		if err != nil {
			fmt.Printf("\nError creating log file: %v\n", err)
			return "LOG_FILE_CREATION_ERROR"
		}
	}
	timestamp := time.Now().Format("2006-01-02 15:04:05.000")
	logFile.WriteString(fmt.Sprintf("[%s] %s\n", timestamp, message))
	return message
}

func executionHandler(exec_command string,project_path string) string {
	var err error
	_, err = os.Stat(filepath.Join(project_path, exec_command))
	if os.IsNotExist(err) {
		logHandler(fmt.Sprintf("Executable not found: %s", exec_command))
		return "EXECUTABLE_NOT_FOUND"
	}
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
	err = execCmd.Start()
	logHandler(fmt.Sprintf("Starting command with Process ID: %d", execCmd.Process.Pid))
	if err != nil {
		logHandler(fmt.Sprintf("Error executing command: %v", err))
		return "COMMAND_EXECUTION_FAILED"
	}else{
		logHandler("Command executed successfully")
		return fmt.Sprintf("%d",execCmd.Process.Pid)
	}
}

func buildNdExec(build_command string, execCmdStr string, project_path string) string {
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
	var res string
	err = buildCmd.Start()
	res = "BUILD_STARTED"
	if err != nil {
		logHandler(fmt.Sprintf("Error building: %v", err))
	}
	logHandler(fmt.Sprintf("Build started PID: %d", buildCmd.Process.Pid))
	go func() {
		err := buildCmd.Wait()

		if err != nil {
			logHandler(fmt.Sprintf("Build failed: %v", err))
			logHandler("Executing previous successful build if exists")
			res = "BUILD_FAILED"
		}else{
			logHandler("Build completed successfully - Executing new build")
			res = "BUILD_COMPLETED"
		}
		executionHandler(execCmdStr, project_path)
	}()
	return res
}

func verifyMatch(list []string, path string) int {
    for _, p := range list {
        if strings.Contains(path, p) {
			if strings.Compare(p, path) == 0 {
				return exactMatch
			}
			if strings.HasSuffix(path, p) || strings.HasSuffix(p, path) {
				return suffixMatch
			}
            return containsMatch
        }
    }
    return noMatch
}

func watchHandler(watch_path string) string {
	logHandler(fmt.Sprintf("WatchHandler is called for path: %s", watch_path))
	var err error
	if watcher == nil {
		watcher, err = fsnotify.NewWatcher()
		if err != nil {
			logHandler(fmt.Sprintf("Error creating watcher: %v", err))
			return "WATCHER_CREATION_FAILED"
		}
	}
	var pathInfo os.FileInfo
	pathInfo, err = os.Stat(watch_path)
	if err != nil {
		logHandler(fmt.Sprintf("Error stating watch path: %v", err))
		return "WATCH_PATH_STAT_ERROR"
	}
	watchList := watcher.WatchList()
	// for i := 0; i < len(watchList); i++ {
	// 	fmt.Printf("\nWatching: %s\n", watchList[i])
	// }
	if pathInfo.IsDir() {
		filepath.WalkDir(watch_path, func(path string, d os.DirEntry, err error) error {
			if err != nil {
				logHandler(fmt.Sprintf("Error stating path during WalkDir: %v", err))
				return err
			}
			if d.IsDir() && verifyMatch(watchList, path) != exactMatch && verifyMatch(ignoreList, path) != suffixMatch {
				logHandler(fmt.Sprintf("Adding directory %s to watcher", path))
				watcher.Add(path)
			}else if d.IsDir() && verifyMatch(ignoreList, path) == suffixMatch {
				logHandler(fmt.Sprintf("Skipping directory coz of suffix match: %s", path))
				return filepath.SkipDir
			}else{
				logHandler(fmt.Sprintf("%s is already being watched or not a directory or in ignore list", path))
			}
			return nil
		})
	}else{
		if verifyMatch(watchList, filepath.Dir(watch_path)) != exactMatch && verifyMatch(ignoreList, filepath.Dir(watch_path)) != suffixMatch && 
		verifyMatch(watchList, watch_path) != exactMatch{
			logHandler(fmt.Sprintf("Adding file %s to watcher", watch_path))
			watcher.Add(watch_path)
		}else{
			logHandler(fmt.Sprintf("Duplicate - file %s or it's directory is already being watched", watch_path))
		}
	}
	return fmt.Sprintf("%v", watcher.WatchList())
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

		if logFile != nil {
			logHandler("Closing log file")
			logHandler("---------Hotreload process Ends---------")
			logFile.Sync()
			logFile.Close()
		}

		if watcher != nil {
			// logHandler("Closing file watcher and exiting")
			watcher.Close()
		}

		close(sigChan)
		os.Exit(0)
	}()
}

func stopProcess(stopCmd *exec.Cmd) string {
	if stopCmd == nil || stopCmd.Process == nil {
		logHandler("stopCmd or Process is nil, cannot stop process")
		return "STOP_PROCESS_FAILED_NIL"
	}

	pid := stopCmd.Process.Pid
	logHandler(fmt.Sprintf("Stopping process PID: %d", pid))

	killProcess(pid)
	var res string = fmt.Sprintf("KILL_PID_%d", pid)
	// wait for process to exit to avoid zombies
	done := make(chan error, 1)
	go func() {
		done <- stopCmd.Wait()
	}()

	select {
	case <-done:
		res = fmt.Sprintf("KILLED_PID_%d", pid)
		logHandler("Process terminated")
	case <-time.After(1 * time.Second):
		res = fmt.Sprintf("KILL_PID_TIMEOUT_%d", pid)
		logHandler("Process termination timeout")
	}
	return res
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
		var project_path string 
		project_path,_= filepath.Abs(*root)
		logHandler(fmt.Sprintf("Parsed root path: %s", project_path))
		buildNdExec(*build, *var_exec, project_path)

		// build_parts := strings.Split(*build, " ")
		// if len(build_parts) == 0 {
		// 	logHandler("Invalid build command")
		// 	return
		// }
		// watch_path := build_parts[len(build_parts)-1]
		// watch_path = filepath.Join(project_path, watch_path)
		watchHandler(project_path)

		var lastEvent fsnotify.Event
		var lastEventTime time.Time
		const debounceDuration = 300 * time.Millisecond

		for {
			select {

				case event, ok := <-watcher.Events:
					if !ok {
						logHandler("Watcher events channel closed")
						return
					}

					logHandler(fmt.Sprintf("File event detected: %s", event))

					if (!event.Has(fsnotify.Chmod)) {

						if event.Name == lastEvent.Name && time.Since(lastEventTime) < debounceDuration {
							logHandler(fmt.Sprintf("Debouncing event for %s", event.Name))
							continue
						}

						lastEvent = event
						lastEventTime = time.Now()

						if event.Has(fsnotify.Create) {
							watchHandler(event.Name)
							tempInfo, err := os.Stat(event.Name)
							if err == nil && tempInfo.IsDir() {
								logHandler(fmt.Sprintf("Ignoring new build since no effect for a empty directory: %s", event.Name))
								continue
							}
						}
						if verifyMatch(ignoreList, event.Name) == suffixMatch {
							logHandler(fmt.Sprintf("Ignoring event for %s due to suffix match in ignore list", event.Name))
							continue
						}
						logHandler(fmt.Sprintf("File modified: %s", event.Name))
						logHandler("Stopping the current execution and build processes if running")
						stopProcess(execCmd)
						stopProcess(buildCmd)
						logHandler("BUILD_AND_EXEC : " + buildNdExec(*build, *var_exec, project_path))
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