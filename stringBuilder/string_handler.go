package stringbuilder

import (
	"fmt"
	"strings"
)

// With +, Go creates a new string every loop → O(n²).

// With strings.Builder, you reuse the buffer → O(n).

// In cybersecurity projects (like log collectors), strings.Builder avoids bottlenecks.

func StringHandlerUsingStringBuilder() {
	// Naive concatenation → allocates new memory each time
	s := ""
	for i := 0; i < 5; i++ {
		s += "Go "
	}
	fmt.Println("Concat:", s)

	// Efficient with strings.Builder
	var b strings.Builder
	for i := 0; i < 5; i++ {
		b.WriteString("Go ")
	}
	fmt.Println("Builder:", b.String())

	var a strings.Builder
	a.WriteString("Hello ")
	a.WriteString("World")
	fmt.Println(a.String()) // Hello World

	a.Reset() // clears the buffer, but keeps allocated memory
	a.WriteString("GoLang")
	fmt.Println(a.String()) // GoLang

}
