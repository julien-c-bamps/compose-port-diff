package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	ts := time.Now().UTC().Format(time.RFC3339)
	prev := os.Getenv("PREV_PORT")
	next := os.Getenv("NEXT_PORT")
	fmt.Printf("--- prev\t%s\n+++ next\t%s\n@@ -1 +1 @@\n-%s\n+%s\n", ts, ts, prev, next)
}