package main

import (
	"testing"
	"os"
	"path/filepath"
	"strings"
)

func TestVerifyMatch(t *testing.T) {

	var exactMatch int = 0
	var containsMatch int = 1
	var noMatch int = 2
	var suffixMatch int = 3

	var ignoreList []string = []string{"vendor", "node_modules", ".git", "bin", "obj", "dist", "build",".vscode",".idea","New folder"}
	var watchList []string = []string{"C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\cmd\\server", "C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\cmd\\server\\test"}

	tests := []struct{
		list []string
		path string
		expected int
	}{
		{ignoreList, "C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\bin", suffixMatch},
		{ignoreList, "C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\node_modules", suffixMatch},
		{ignoreList, "C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\.git", suffixMatch},
		{ignoreList, "C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\src", noMatch},
		{watchList, "C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\cmd\\server", exactMatch},
		{ignoreList, "C:\\Users\\tarun\\Desktop\\repos\\hreload\\project\\bin\\server.exe", containsMatch},
	}

	for _, test := range tests {
		result := verifyMatch(test.list, test.path)
		if result != test.expected {
			t.Errorf("verifyMatch(%v, %s) = %d; want %d", test.list, test.path, result, test.expected)
		}
	}
}

func TestWatchHandler(t *testing.T) {

	watcher = nil
	root := t.TempDir()

	defer func() {
		if watcher != nil {
			watcher.Close()
		}
	}()

	ignored := filepath.Join(root, "node_modules")
	os.Mkdir(ignored, 0755)

	result := watchHandler(root)

	if strings.Contains(result, ignored) {
		t.Errorf("watchHandler should not include ignored directories in watch list")
	}

	file, err := os.Create(filepath.Join(root, "main.go"))
	if err != nil {
		t.Fatalf("Failed to create test file: %v", err)
	}
	file.Close()

	new_result := watchHandler(filepath.Join(root, "main.go"))

	if new_result != result {
		t.Errorf("watchHandler did not return the same watch list after adding a new file")
	}
}