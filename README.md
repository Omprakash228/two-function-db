# two-function-db

A tiny key-value store in Go with just a set and a get. I made it to understand how databases find things, after reading about the idea in Designing Data-Intensive Applications.

It saves short codes and URLs to a text file, one per line. When a key is saved again, the new value goes on a new line, and the last one wins.

This is a learning experiment, not something to use in production.

Blog post: [Could my URL shortener run on two functions?](https://www.omprakash-l.dev/blog/ddia/03-two-function-db/)

## Three ways to get a value

| File | How it works |
|---|---|
| `scan.go` | Reads the whole file from the top and returns the last match |
| `reverse.go` | Reads from the bottom and stops at the first match |
| `indexed.go` | Keeps each key's position in a map and jumps straight to it |

## Run it

You need Go 1.27 or newer.

```
go run .
```

This creates `links.db` with a million links, then times all three.

## Results

Average times on my Windows PC, with the file already in memory:

| Key | Top | Bottom | Map |
|---|---|---|---|
| Newest link | 148 ms | 0.11 ms | 0.07 ms |
| Updated link | 143 ms | 11 ms | 0.06 ms |
| Middle of the file | 147 ms | 39 ms | 0.06 ms |
| Oldest link | 144 ms | 73 ms | 0.06 ms |
| Doesn't exist | 144 ms | 75 ms | too fast to measure |

Building the map took 1.1 seconds.

## What it doesn't do

- Delete keys
- Clean up old values, so the file only grows
- Save the map, so it has to be rebuilt after a restart
- Handle keys with commas, or keys and values with line breaks