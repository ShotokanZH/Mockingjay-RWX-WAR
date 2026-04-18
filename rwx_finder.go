package main

import (
	"debug/pe"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

const (
	IMAGE_SCN_MEM_EXECUTE = 0x20000000
	IMAGE_SCN_MEM_READ    = 0x40000000
	IMAGE_SCN_MEM_WRITE   = 0x80000000
)

type ScanResult struct {
	FilePath string
	Sections []string
}

func isRWE(characteristics uint32) bool {
	return (characteristics&IMAGE_SCN_MEM_READ != 0) &&
		(characteristics&IMAGE_SCN_MEM_WRITE != 0) &&
		(characteristics&IMAGE_SCN_MEM_EXECUTE != 0)
}

func processFile(filePath string) *ScanResult {
	peFile, err := pe.Open(filePath)
	if err != nil {
		return nil
	}
	defer peFile.Close()

	var rweSections []string
	for _, section := range peFile.Sections {
		if isRWE(section.Characteristics) {
			cleanName := strings.TrimRight(section.Name, "\x00")
			rweSections = append(rweSections, cleanName)
		}
	}

	if len(rweSections) > 0 {
		return &ScanResult{
			FilePath: filePath,
			Sections: rweSections,
		}
	}
	return nil
}

func worker(jobs <-chan string, results chan<- *ScanResult, wg *sync.WaitGroup) {
	defer wg.Done()
	for path := range jobs {
		if res := processFile(path); res != nil {
			results <- res
		}
	}
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Scan directories for DLLs with RWX sections.\n")
		fmt.Fprintf(os.Stderr, "[i] Usage: %s directory_path\n", os.Args[0])
	}
	flag.Parse()

	args := flag.Args()
	if len(args) < 1 {
		flag.Usage()
		os.Exit(1)
	}
	directoryPath := args[0]

	info, err := os.Stat(directoryPath)
	if err != nil || !info.IsDir() {
		fmt.Printf("[!] Error: '%s' is not a valid directory.\n", directoryPath)
		os.Exit(1)
	}

	fmt.Println("[i] Creating the list of .dll files...")
	var dllFiles []string
	
	err = filepath.Walk(directoryPath, func(path string, info os.FileInfo, err error) error {
		if err == nil && !info.IsDir() && strings.HasSuffix(strings.ToLower(info.Name()), ".dll") {
			dllFiles = append(dllFiles, path)
		}
		return nil
	})
	
	if err != nil {
		fmt.Printf("[!] Error walking directory: %v\n", err)
		os.Exit(1)
	}

	totalFiles := len(dllFiles)
	fmt.Printf("[i] Found %d DLLs. Starting parallel scan...\n", totalFiles)

	jobs := make(chan string, totalFiles)
	results := make(chan *ScanResult, totalFiles)
	var wg sync.WaitGroup

	numWorkers := runtime.NumCPU()
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	for _, file := range dllFiles {
		jobs <- file
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	for res := range results {
		fmt.Printf("\033[1;32m[i] Found RWX Sections in %s \033[0m\n", res.FilePath)
		for _, sec := range res.Sections {
			fmt.Printf("    [>] Section: %s\n", sec)
		}
		fmt.Println()
	}

	fmt.Println("[i] Scan Finished!")
}