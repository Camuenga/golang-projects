package main

import (
	"fmt"
	"strings"
)

func main() {

	c0 := make(chan string)
	c2 := make(chan string)

	go sourceGopher(c0)
	go filterGopher(c0, c2)
	printGopher(c2)

}

func sourceGopher(downstream chan string) {
	for _, item := range []string{"Hello Wolrd", "A bad apple", "Goodbye all"} {
		downstream <- item
	}
	close(downstream)
}

func filterGopher(upstream, downstream chan string) {
	for item := range upstream {
		if !strings.Contains(item, "bad") {
			downstream <- item
		}
	}
	close(downstream)
}

func printGopher(upstream chan string) {
	for item := range upstream {
		fmt.Printf(" %s", item)
	}
}
