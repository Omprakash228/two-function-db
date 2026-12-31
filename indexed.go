package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

// index stores where the newest line for each key starts in the file.
var index = map[string]int64{}

// buildIndex reads the whole file once and fills the index.
func buildIndex() error {
	f, err := os.Open(file)
	if err != nil {
		return err
	}
	defer f.Close()

	clear(index)
	var offset int64
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		key, _, _ := strings.Cut(line, ",")
		index[key] = offset
		offset += int64(len(line)) + 1 // +1 for the line break
	}
	return scanner.Err()
}

func dbSetIndexed(key, value string) error {
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	// The new line will start where the file ends now.
	info, err := f.Stat()
	if err != nil {
		return err
	}

	if _, err := fmt.Fprintf(f, "%s,%s\n", key, value); err != nil {
		return err
	}
	index[key] = info.Size()
	return nil
}

func dbGetIndexed(key string) (string, error) {
	offset, ok := index[key]
	if !ok {
		return "", nil
	}

	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()

	// Jump straight to the line and read only that.
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return "", err
	}
	line, err := bufio.NewReader(f).ReadString('\n')
	if err != nil {
		return "", err
	}
	_, value, _ := strings.Cut(strings.TrimSuffix(line, "\n"), ",")
	return value, nil
}
