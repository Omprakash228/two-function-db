package main

import (
	"bytes"
	"os"
)

func dbGetReversed(key string) (string, error) {
	f, err := os.Open(file)
	if err != nil {
		return "", nil
	}

	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return "", nil
	}

	const chunkSize = 64 * 1024
	prefix := []byte(key + ",")
	var rest []byte

	for pos := info.Size(); pos > 0; {
		size := min(int64(chunkSize), pos)
		pos -= size

		// read 64kb chunk
		chunk := make([]byte, size)
		if _, err := f.ReadAt(chunk, pos); err != nil {
			return "", err
		}

		// add chunk to whatever was not processed in the previous run
		data := append(chunk, rest...)

		for {
			i := bytes.LastIndexByte(data, '\n')
			if i < 0 {
				break
			}

			if value, ok := bytes.CutPrefix(data[i+1:], prefix); ok {
				return string(value), nil
			}

			data = data[:i]
		}
		rest = data
	}

	// The first line in the file has no newline before it
	if value, ok := bytes.CutPrefix(rest, prefix); ok {
		return string(value), nil
	}

	return "", nil
}
