package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"runtime"
	"github.com/fsnotify/fsnotify"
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
	var execCmd *exec.Cmd
	if runtime.GOOS == "windows" {
		execCmd = exec.Command("cmd","/c",command)
	}else{
		execCmd = exec.Command("sh","-c",command)
		// execCmd.SysProcAttr = &syscall.SysProcAttr{
		// 	Setpgid: true,
		// }
	}
	//execCmd.Stdout = os.Stdout
	execCmd.Stderr = os.Stderr
	execCmd.Dir = project_path
	err := execCmd.Start()
	if err != nil {
		fmt.Printf("\nError executing command: %v\n", err)
	}else{
		fmt.Printf("\nCommand executed successfully\n")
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
		//Write all the print statements in to a log file
		fmt.Printf("\nHotreload is running with root: %s, build command: %s, exec command: %s\n", *root, *build, *var_exec)
		fmt.Printf("\nRoot path: %s\n", *root)
		var project_path string = parsePath(*root)
		fmt.Printf("\nParsed root path: %s\n", project_path)
		commandHandler(*build, project_path)
		if runtime.GOOS == "windows" {
			*var_exec = strings.ReplaceAll(*var_exec, "/", "\\")
		}
		commandHandler(*var_exec, project_path)
		
		watcher, err := fsnotify.NewWatcher()
		defer fmt.Printf("\nWatcher closed\n")
		defer watcher.Close()
		if err != nil {
			fmt.Printf("\nError creating watcher: %v\n", err)
			return
		}
		build_parts := strings.Split(*build, " ")
		if len(build_parts) == 0 {
			fmt.Printf("\nInvalid build command\n")
			return
		}
		watch_path := build_parts[len(build_parts)-1]
		watch_path = strings.Replace(watch_path, ".", "",1)
		fmt.Printf("\nAdding %s to watcher\n", project_path+watch_path)
		watcher.Add(project_path+watch_path)
		// watcher.WatchList()
		// for i := 0; i < len(watcher.WatchList()); i++ {
		// 	fmt.Printf("\nWatching: %s\n", watcher.WatchList()[i])
		// }
		for {
		select {
		case event := <-watcher.Events:
			fmt.Printf("\nFile event detected: %s\n", event)
			if event.Has(fsnotify.Write) {
				fmt.Printf("\nFile modified: %s\n", event.Name)

				// fmt.Printf("\nKilling the running process\n")
				// pid := execCmd.Process.Pid
				// if runtime.GOOS == "windows" {
				// 	exec.Command("taskkill", "/T", "/F", "/PID", strconv.Itoa(pid)).Run()
				// } else {
				// 	syscall.Kill(-pid, syscall.SIGKILL)
				// }

				commandHandler(*build, project_path)
				commandHandler(*var_exec, project_path)
			}
		case err := <-watcher.Errors:
			fmt.Printf("\nFile watch Error detected: %v\n", err)
			}
		}
		fmt.Printf("\n--------Hotreload process Ends--------\n")
	}
}