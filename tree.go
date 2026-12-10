package main

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

func printTree(root string) error {
	fmt.Println(root + "/")
	return walkTree(root, "")
}

func walkTree(dir, prefix string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	// Sort based folders first then files, sorted by name
	slices.SortFunc(entries, func(a, b os.DirEntry) int {
		if a.IsDir() != b.IsDir() {
			if a.IsDir() {
				return -1
			}
			return 1
		}
		return strings.Compare(strings.ToLower(a.Name()), strings.ToLower(b.Name()))
	})

	for i, e := range entries {
		// Check for the last directory
		last := i == len(entries)-1
		branch, next := "├── ", "│   "
		if last {
			branch, next = "└── ", "    "
		}

		name := e.Name()
		if e.IsDir() {
			name += "/"
		}
		fmt.Println(prefix + branch + name)

		// When the directory has more files or folders inside, it will
		// execute `walkTree` on that directory to print the child folders.
		if e.IsDir() {
			if err := walkTree(filepath.Join(dir, e.Name()), prefix+next); err != nil {
				return err
			}
		}
	}
	return nil
}
