package main

import (
	"fmt"
	"os"
)

func main() {
	fmt.Fprintln(os.Stderr, "usage: nightbot-scrape [flags] <public-queue-url>")
	os.Exit(1)
}
