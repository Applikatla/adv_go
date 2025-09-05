package iohandler

import (
	"fmt"
	"io"
	"os"
	"strings"
)

func IoReader() {
	r := strings.NewReader("Hello, Go!") // implements io.Reader

	buf := make([]byte, 4) // read in chunks of 4 bytes
	for {
		n, err := r.Read(buf)
		if err == io.EOF {
			break
		}
		fmt.Printf("Read %d bytes: %q\n", n, buf[:n])
	}
}

func IoWriter() {
	msg := []byte("Hello Writer!\n")

	n, err := os.Stdout.Write(msg) // os.Stdout is an io.Writer
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("Wrote %d bytes\n", n)
}
