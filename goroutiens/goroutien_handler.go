package goroutiens

import (
	"fmt"
	"math/rand"
	"time"
)

func Workers(id int, job <-chan int, result chan<- int) {
	for j := range job {
		time.Sleep(time.Microsecond * time.Duration(rand.Intn(200)))

		result <- j * 2
	}
}

func FanOut() {
	jobs := make(chan int, 5)   // buffered channel of buffer 5.
	result := make(chan int, 5) // buffered channel of buffer 5.

	// fan-out

	for w := 1; w <= 3; w++ {
		go Workers(w, jobs, result)
	}

	for j := 1; j <= 5; j++ {
		jobs <- j
	}
	close(jobs)

	for i := 1; i <= 5; i++ {
		fmt.Println(<-result, "<-result")
	}

}
