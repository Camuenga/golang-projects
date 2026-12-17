package main

import (
	"fmt"
	"log"
	"os"
)

func main() {

	fmt.Println("Reading file....")

	fileContent, err := os.Open("test.txt")

	if err != nil {
		log.Fatal("Failure to open: ", err)
	}

	defer fileContent.Close()

	var text string
	_, err = fmt.Fscan(fileContent, &text)

	if len(text) > 0 {
		fmt.Printf("Content: %s", text)
	}
	if err != nil {
		panic("program can not write the content from file.txt")
	}

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Recover from the panic")
		}
	}()

}
