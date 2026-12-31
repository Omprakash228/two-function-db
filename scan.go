package main

import (
	"bufio"
	"bytes"
	"fmt"
	"os"
)

func dbSet(key, value string) error {
	// os.O_APPEND|os.O_CREATE|os.O_WRONLY: Append-only, write-only, create if missing
	// 0644: Owner: read/write (6); Group & Others: read-only (4)
	f, err := os.OpenFile(file, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = fmt.Fprintf(f, "%s,%s\n", key, value)
	return err
}

func dbGet(key string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", err
	}
	defer f.Close()

	prefix := []byte(key + ",")
	var latest []byte
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		if value, ok := bytes.CutPrefix(scanner.Bytes(), prefix); ok {
			latest = append(latest[:0], value...)
		}
	}
	return string(latest), scanner.Err()
}
