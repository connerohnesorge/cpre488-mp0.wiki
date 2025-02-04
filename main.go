// Package main is the main package for the cpre488 tool.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func isPDF(filename string) bool {
	return strings.ToLower(filepath.Ext(filename)) == ".pdf"
}

func processFile(path string) error {
	dir := filepath.Dir(path)
	filename := filepath.Base(path)

	cmd := exec.Command(
		"/home/connerohnesorge/Documents/001Repos/cpre488.wiki/.venv/bin/marker_single",
		filename,
		"--output_dir=.",
		"--google_api_key=AIzaSyBK-_1SwFlriWivpbu0sYg_1SKNa4P0s3s",
		"--use_llm",
	)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Processing %s in directory %s\n", filename, dir)
	err := cmd.Run()
	if err != nil {
		return err
	}
	rmCmd := exec.Command("rm", filename)
	rmCmd.Dir = dir
	rmCmd.Stdout = os.Stdout
	rmCmd.Stderr = os.Stderr
	err = rmCmd.Run()
	if err != nil {
		return err
	}
	return nil
}

func findAndProcessPDFs() error {
	return filepath.Walk("./Tools And Documentation/", func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if !info.IsDir() && isPDF(path) {
			if err := processFile(path); err != nil {
				fmt.Printf("Error processing %s: %v\n", path, err)
			}
		}
		return nil
	})
}

func main() {
	if err := findAndProcessPDFs(); err != nil {
		fmt.Printf("Error walking directory tree: %v\n", err)
		os.Exit(1)
	}
}
