package main

import (
	"fmt"
	"io"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		fmt.Println("Error opening file:", err)
		return
	}
	defer file.Close()

	buf := make([]byte, 8)
	str := ""
	for {
		n, err := file.Read(buf)
		if err != nil && err != io.EOF {
			fmt.Println("Error reading file:", err)
			return
		}

		if err == io.EOF {
			return
		}

		str = append(str, buf)
		fmt.Printf("read : %s\n", string(buf[:n]))
	}
}
