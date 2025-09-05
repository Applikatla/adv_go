## Buff offset and lastread

### 1) offset:
- This tells the buffer where the next read should start.
- When you write into a bytes.Buffer, data goes to the end.
- When you read from it, Go doesn’t copy or delete bytes—it just moves the off pointer forward.

Behind the scenes:

- At start: off = 0 → read from beginning.
- After reading "ab": off = 2 → now reads start from 3rd byte.
- That’s why buf.String() prints "cd".

Use: Efficient streaming — avoids shifting slices around.

### 2) lastRead (last operation flag)

- This is an internal bookkeeping flag.
- It records the last type of read operation (Read, ReadByte, ReadRune, etc.).
- Why? Because methods like UnreadByte() or UnreadRune() need to know if it’s legal to “step back.”

Here lastRead remembers: “Hey, the last op was ReadByte, so it’s safe to step back one byte.”

Use: Implements undo-like behavior for parsing. (Very handy when writing lexers or protocol parsers.)

## io.reader and io.writer

### 1) io.reader:

It’s an interface:

```go
type Reader interface {
    Read(p []byte) (n int, err error)
}
```
👉 Any type that has a Read method like this is a Reader.
It fills the given byte slice p with data, returns how many bytes were read (n), and an error (io.EOF means “no more data”).

### 2) io.writer

It’s another interface:

```go
type Writer interface {
    Write(p []byte) (n int, err error)
}
```
👉 Any type with a Write method like this is a Writer.
It takes a byte slice and writes it somewhere (console, file, network, buffer).

## Goroutines & Channels (Fan-out Worker Pool)

### 1) What is a channel?
- A channel is like a pipe/conveyor belt that lets goroutines talk to each other.
- You can send (ch <- value) and receive (v := <-ch) values.
- Only one type goes through a channel (e.g., chan int, chan string).

### 2) Types of channels

a) Unbuffered channel

```go
ch := make(chan int) // no buffer

go func() {
    ch <- 10 // will block until someone receives
}()

fmt.Println(<-ch) // receives value, prints 10
```
👉 Send waits until receive happens.

b) Buffered channel

```go
ch := make(chan int, 2) // buffer size 2

ch <- 1 // doesn't block
ch <- 2 // doesn't block
// ch <- 3 // would block (buffer full)

fmt.Println(<-ch) // 1
fmt.Println(<-ch) // 2
```

👉 Can hold up to N items before blocking.

c) Directional channels

You can restrict how a goroutine uses a channel:

- <-chan int → receive-only
- chan<- int → send-only

```go
func worker(id int, jobs <-chan int, results chan<- int) {
	for j := range jobs { // keep reading jobs until jobs channel is closed
		time.Sleep(time.Millisecond * time.Duration(rand.Intn(200))) // simulate work
		results <- j * 2
	}
}

```
👉 Here jobs is read-only, results is write-only.

- Worker is waiting for jobs (<-jobs).
- It processes job j, then sends result (results <- j*2).
- When jobs is closed, loop ends.

```go
jobs := make(chan int, 5)     // buffered queue for jobs
results := make(chan int, 5)  // buffered queue for results
```
Step 1: Start workers

```go
for w := 1; w <= 3; w++ {
	go worker(w, jobs, results)
}
```

👉 Start 3 goroutines that all listen to the same jobs channel.
This is called fan-out: one producer (main) → many consumers (workers).

Step 2: Send jobs

```go
for j := 1; j <= 5; j++ {
	jobs <- j
}
close(jobs)
```

👉 puts 5 jobs into the channel, then closes it (workers know no more jobs are coming).

Step 3: Collect results

```go
for a := 1; a <= 5; a++ {
	fmt.Println("Result:", <-results)
}
```
👉 receives 5 results from workers.

final code:

```go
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

```

