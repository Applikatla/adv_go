package buff

import (
	"bytes"
	"fmt"
	"io"
	"strings"
)

func BuffHandler() {
	// ---- bytes.Buffer ----
	var buf bytes.Buffer

	buf.WriteString("abcd") // {[97 98 99 100] 0 0} here 0 0 is offset and lastread
	fmt.Println(buf)

	offset(buf)

	lastRead()
}

func offset(buf bytes.Buffer) {
	fmt.Println("Initial buffer:", buf.String()) // abcd

	// Read 2 bytes
	tmp := make([]byte, 2)
	buf.Read(tmp)
	fmt.Println("Read:", string(tmp))              // ab
	fmt.Println("Remaining buffer:", buf.String()) // cd
}

func lastRead() {
	buf := bytes.NewBufferString("xy")

	b, _ := buf.ReadByte()
	fmt.Println("Read byte:", string(b)) // x

	buf.UnreadByte() // allowed, because last op was ReadByte
	b, _ = buf.ReadByte()
	fmt.Println("Again:", string(b)) // x
}

func IoReader() {
	// ---- io.Reader ----
	reader := strings.NewReader("Cybersecurity in Go")

	data := make([]byte, 8) // buffer of 8 bytes
	for {
		// Read fills data slice with bytes from reader
		n, err := reader.Read(data)
		if err == io.EOF { // end of file
			break
		}
		fmt.Printf("Read %d bytes: %q\n", n, data[:n])
	}
}
