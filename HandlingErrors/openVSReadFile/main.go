package main

import (
	"fmt"
	//	"io"
	"os"
)

func main() {
	/*
		file, err := os.Open("test_data_5mb.json")

		if err != nil {
			fmt.Println("Error can not open json: ", err)
		}

		defer file.Close()

		fileData := make([]byte, 1024)

		for {
			fd, err := file.Read(fileData)

			if err == io.EOF {
				break
			}

			if err != nil {
				fmt.Println("Error can not read the file: ", err)
			}

			fmt.Println(string(fileData[:fd]))
		}
	*/

	fileR, err := os.ReadFile("test_data_5mb.json")

	if err != nil {
		fmt.Println("Error can not read the json file: ", err)
	}

	fmt.Println(string(fileR))
}
