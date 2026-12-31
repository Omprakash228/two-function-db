package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

const (
	file  = "links.db"
	links = 1_000_000
	runs  = 10
)

func fill() error {
	f, err := os.Create(file)
	if err != nil {
		return err
	}
	defer f.Close()

	w := bufio.NewWriter(f)
	for i := range links {
		n := strconv.Itoa(i)
		fmt.Fprintf(w, "key%s, https://example.com/value%s\n", n, n)

		// Save the same key again every 100,000 links, like a link being updated.
		if i%100_000 == 0 {
			fmt.Fprintf(w, "updated, https://example.com/version%s\n", n)
		}
	}
	return w.Flush()
}

// average runs get a few times and returns the average time.
func average(get func(string) (string, error), key string, runs int) time.Duration {
	start := time.Now()
	for range runs {
		if _, err := get(key); err != nil {
			log.Fatal(err)
		}
	}
	return time.Since(start) / time.Duration(runs)
}

func main() {
	if err := fill(); err != nil {
		log.Fatal(err)
	}

	// Read the file once first, so every version is timed with it already in memory.
	if _, err := dbGet("key0"); err != nil {
		log.Fatal(err)
	}

	start := time.Now()
	if err := buildIndex(); err != nil {
		log.Fatal(err)
	}
	fmt.Println("build index:", time.Since(start))

	// All three should print the newest value, version900000.
	top, _ := dbGet("updated")
	bottom, _ := dbGetReversed("updated")
	indexed, _ := dbGetIndexed("updated")
	fmt.Println("updated:", top, bottom, indexed)

	for _, key := range []string{"key999999", "updated", "key500000", "key0", "missing"} {
		fmt.Printf("%-10s top: %-12v bottom: %-12v indexed: %v\n",
			key, average(dbGet, key, runs), average(dbGetReversed, key, runs), average(dbGetIndexed, key, 10_000))
	}
}
