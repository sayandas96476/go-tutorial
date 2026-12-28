# Go Programming Language Tutorial

Welcome to this concise tutorial that will get you started with the Go programming language (also known as Golang). This guide covers the basics:

1. **Installation**
2. **Hello World**
3. **Variables & Types**
4. **Control Structures**
5. **Functions**
6. **Arrays, Slices, and Maps**
7. **Structs and Methods**
8. **Packages and Modules**
9. **Error Handling**
10. **Concurrency with Goroutines and Channels**

---

## 1. Installation

Go can be installed from the official website.
```bash
# Windows (PowerShell)
winget install GoLang.Go
# macOS (Homebrew)
brew install go
# Linux (Debian/Ubuntu)
sudo apt-get install -y golang
```
After installation, verify:
```bash
go version
```
You should see something like `go version go1.22.2 windows/amd64`.

---

## 2. Hello World
Create a file named `main.go`:
```go
package main

import "fmt"

func main() {
    fmt.Println("Hello, World!")
}
```
Run it:
```bash
go run main.go
```
You should see `Hello, World!` printed.

---

## 3. Variables & Types
```go
var a int = 10          // explicit type
b := 20                 // type inferred (int)
const pi = 3.14         // constant, type inferred as untyped float
var s string = "go"   // string
```
Common types: `int`, `int64`, `float64`, `bool`, `string`, `byte`, `rune`.

---

## 4. Control Structures
### If / Else
```go
if a > b {
    fmt.Println("a is larger")
} else {
    fmt.Println("b is larger or equal")
}
```
### Switch
```go
switch day := "Monday"; day {
case "Saturday", "Sunday":
    fmt.Println("Weekend")
default:
    fmt.Println("Weekday")
}
```
### For Loops
```go
// Classic for
for i := 0; i < 5; i++ {
    fmt.Println(i)
}

// While‑style loop
i := 0
for i < 5 {
    fmt.Println(i)
    i++
}
```
---

## 5. Functions
```go
// Simple function
func add(x, y int) int {
    return x + y
}

// Multiple return values
func divmod(a, b int) (quotient, remainder int) {
    return a / b, a % b
}
```
Call them:
```go
sum := add(3, 4)
q, r := divmod(10, 3)
```
---

## 6. Arrays, Slices, and Maps
### Arrays (fixed size)
```go
var arr [3]int = [3]int{1, 2, 3}
```
### Slices (dynamic)
```go
s := []int{1, 2, 3}
s = append(s, 4) // s is now []int{1,2,3,4}
```
### Maps (hash tables)
```go
m := map[string]int{"apple": 5, "orange": 3}
fmt.Println(m["apple"]) // 5
m["banana"] = 7
```
---

## 7. Structs and Methods
```go
type Person struct {
    Name string
    Age  int
}

func (p Person) Greet() string {
    return "Hello, " + p.Name
}

func main() {
    alice := Person{Name: "Alice", Age: 30}
    fmt.Println(alice.Greet()) // Hello, Alice
}
```
---

## 8. Packages and Modules
### Creating a module
```bash
mkdir myapp && cd myapp
go mod init github.com/yourname/myapp
```
This creates a `go.mod` file.
### Importing other packages
```go
import (
    "fmt"
    "net/http"
)
```
---

## 9. Error Handling
Go uses explicit error returns.
```go
func readFile(path string) ([]byte, error) {
    data, err := os.ReadFile(path)
    if err != nil {
        return nil, err
    }
    return data, nil
}

func main() {
    if data, err := readFile("config.json"); err != nil {
        fmt.Println("error:", err)
    } else {
        fmt.Println(string(data))
    }
}
```
---

## 10. Concurrency – Goroutines & Channels

A **goroutine** is a lightweight thread managed by the Go runtime. You start one by prefixing a function call with the `go` keyword.

### Basic Goroutine
If `main()` returns, the entire program exits immediately—even if goroutines are still running. Here is a complete example using `time.Sleep` just to observe it (in real code, use `sync.WaitGroup` or channels):

```go
package main

import (
    "fmt"
    "time"
)

func printMessage(msg string) {
    for i := 1; i <= 3; i++ {
        fmt.Printf("%s (%d)\n", msg, i)
        time.Sleep(100 * time.Millisecond)
    }
}

func main() {
    go printMessage("from goroutine") // runs concurrently
    printMessage("from main")         // runs in the main goroutine
    time.Sleep(200 * time.Millisecond)
}
```

You can also launch an anonymous function as a goroutine:
```go
go func(name string) {
    fmt.Println("Hello,", name)
}("Gopher")
```

### Coordinating with `sync.WaitGroup`
Instead of guessing with `time.Sleep`, use `sync.WaitGroup` to wait until all goroutines finish:

```go
package main

import (
    "fmt"
    "sync"
)

func worker(id int, wg *sync.WaitGroup) {
    defer wg.Done() // decrements counter when the function returns
    fmt.Printf("Worker %d done\n", id)
}

func main() {
    var wg sync.WaitGroup

    for i := 1; i <= 3; i++ {
        wg.Add(1)
        go worker(i, &wg)
    }

    wg.Wait() // blocks until counter reaches 0
    fmt.Println("All workers finished")
}
```

### Channels for Communication
Channels let goroutines safely pass values to each other without explicit locks.

```go
ch := make(chan int) // unbuffered channel

// Sender goroutine
go func() {
    ch <- 42 // blocks until a receiver is ready
}()

// Receiver
value := <-ch // blocks until a value is sent
fmt.Println(value) // 42
```

**Buffered channels** allow sending up to a fixed capacity before blocking:
```go
jobs := make(chan string, 2)
jobs <- "task 1"
jobs <- "task 2"
close(jobs) // signal that no more values will be sent

for job := range jobs {
    fmt.Println("Processing:", job)
}
```

### Multiplexing with `select`
`select` waits on multiple channel operations and runs whichever becomes ready first:

```go
ch := make(chan string)

go func() {
    time.Sleep(2 * time.Second)
    ch <- "result"
}()

select {
case res := <-ch:
    fmt.Println("Received:", res)
case <-time.After(1 * time.Second):
    fmt.Println("Timed out")
}
```

### Protecting Shared State with `sync.Mutex`
When multiple goroutines must modify the same variable, use a mutex to prevent data races:

```go
var (
    counter int
    mu      sync.Mutex
    wg      sync.WaitGroup
)

for i := 0; i < 1000; i++ {
    wg.Add(1)
    go func() {
        defer wg.Done()
        mu.Lock()
        counter++
        mu.Unlock()
    }()
}

wg.Wait()
fmt.Println("Counter:", counter) // always 1000
```

### In Simple Words: The Restaurant Kitchen

Think of a **restaurant kitchen**.

- **Goroutine:** a cook. `go makeTea()` tells another cook to make tea while you do something else.
- **WaitGroup:** waiting until all the cooks say "done" before you close the kitchen.
- **Channel:** the serving window. One cook puts a dish in, another person takes it out.
- **Mutex:** one shared knife. Only one cook can use it at a time.

#### Goroutines

Start with just the first one:

```go
package main

import (
    "fmt"
    "time"
)

func makeTea() {
    fmt.Println("Tea is ready")
}

func main() {
    go makeTea() // another cook makes the tea
    fmt.Println("I am making toast")
    time.Sleep(time.Second) // wait for the tea
}
```

The word `go` means **"do this at the same time, don't wait for it"**. The `Sleep` is there so the program doesn't end before the tea is made.

#### With and Without `go`

**Without `go`**, lines run one after another. `makeTea()` must finish before the next line starts:

```go
makeTea()                          // 1. runs completely
fmt.Println("I am making toast")   // 2. runs after that
```

Output, every time:

```
Tea is ready
I am making toast
```

**With `go`**, `main` starts the tea task and goes straight to the next line:

```go
go makeTea()                       // start it, don't wait
fmt.Println("I am making toast")   // carry on immediately
```

Output, usually:

```
I am making toast
Tea is ready
```

The one detail is that "start" means **"ready to run"**. The Go runtime decides exactly when it runs, so don't rely on either line coming first.

#### What If the Second Print Also Uses `go`?

Then `main` starts **both** tasks and waits for neither:

```go
go makeTea()
go fmt.Println("I am making toast")
time.Sleep(time.Second)
```

Now **either line can print first**:

```
Tea is ready
I am making toast
```

or

```
I am making toast
Tea is ready
```

Writing `makeTea` first doesn't guarantee that it runs first.

The `Sleep` matters even more here. Without it, `main` would probably end straight away and you might see **nothing at all**.

#### Channels

**Channels** are the serving window. One goroutine puts a value in, and another takes it out.

```go
package main

import "fmt"

func makeTea(window chan string) {
    window <- "tea" // put the tea in the window
}

func main() {
    window := make(chan string) // create the window

    go makeTea(window)

    drink := <-window // wait here until something arrives
    fmt.Println("I got", drink)
}
```

Output, every time:

```
I got tea
```

There are only three things to learn:

- `make(chan string)` creates a channel that carries text.
- `window <- "tea"` **sends** a value into it.
- `<-window` **receives** a value from it.

Notice there's **no `Sleep`**. `main` waits at `<-window` until the tea arrives, so the program can't end too early.

**Question:** Does a channel receive (`<-window`) make the program wait until a value arrives? And if there's another `go` statement after it, will that goroutine start only once the value has been received?

**Answer:** Yes, if the `go` statement is written **after** the receive in the same function.

```go
go makeTea(window)
drink := <-window              // main waits here
fmt.Println("I got", drink)
go makeToast()                 // starts only after the tea has arrived
```

If you write it **before** the receive, it doesn't wait:

```go
go makeTea(window)
go makeToast()                 // runs alongside makeTea
drink := <-window              // only main waits here
fmt.Println("I got", drink)
```

The channel pauses **only the goroutine that's sending or receiving**, here `main`. Other goroutines that have already started keep running.

One refinement: a channel waits for **a value**, not for the whole goroutine to finish. `makeTea` could send the tea and still have more work to do.

(In both snippets, `main` would also need to wait for `makeToast`, or the program might end before it runs.)

#### WaitGroup

**WaitGroup** replaces the `Sleep` guesswork. It counts unfinished tasks and waits until they're all done.

```go
package main

import (
    "fmt"
    "sync"
)

func main() {
    var wg sync.WaitGroup

    wg.Add(2) // two tasks to wait for

    go func() {
        defer wg.Done() // runs when this task ends
        fmt.Println("Tea is ready")
    }()

    go func() {
        defer wg.Done()
        fmt.Println("Toast is ready")
    }()

    wg.Wait() // wait until both are done
    fmt.Println("Breakfast is served")
}
```

The tea and toast lines can appear **in either order**, but "Breakfast is served" is **always last**.

- `wg.Add(2)` sets the count to 2.
- `wg.Done()` lowers it by 1.
- `wg.Wait()` pauses until it reaches 0.

A simple way to choose: use a **channel** when you need a value back, and a **WaitGroup** when you only need to know the tasks have finished.

**Question:** So you are saying, "don't exit the code until these 2 tasks are done"?

**Answer:** Yes. More precisely, `wg.Wait()` says **"don't go past this line until both tasks are done"**. So the code after it waits too, not just the program's exit. That's why "Breakfast is served" always prints last.

#### Buffered Channels

Here's the full buffered channel program:

```go
package main

import "fmt"

func main() {
    window := make(chan string, 2)

    go func() {
        window <- "tea"
        window <- "toast"
    }()

    fmt.Println(<-window)
    fmt.Println(<-window)
}
```

Now part by part.

```go
package main
```
This marks the code as a program you can run, not a library.

```go
import "fmt"
```
This brings in the package used for printing.

```go
func main() {
```
The program starts here. `main` itself runs in a goroutine.

```go
    window := make(chan string, 2)
```
This creates a channel for text that can hold 2 items. `:=` declares a new variable and gives it a value.

```go
    go func() {
        window <- "tea"
        window <- "toast"
    }()
```
This starts a second goroutine that puts two items into the channel.

```go
    fmt.Println(<-window)
    fmt.Println(<-window)
}
```
`main` receives each item and prints it, waiting if nothing has arrived yet. The final `}` ends `main`.

Output:

```
tea
toast
```

#### Unbuffered vs Buffered Channels, Side by Side

| Unbuffered | Buffered | What it does |
|---|---|---|
| `ch := make(chan string)` | `ch := make(chan string, 2)` | creates the channel |
| `go func() {` | `go func() {` | starts a second goroutine |
| `ch <- "tea"` | `ch <- "tea"` | **unbuffered waits** for a receiver, buffered doesn't |
| `ch <- "toast"` | `ch <- "toast"` | unbuffered waits again, buffered still has room |
| `}()` | `}()` | ends and runs the function |
| `fmt.Println(<-ch)` | `fmt.Println(<-ch)` | receives tea |
| `fmt.Println(<-ch)` | `fmt.Println(<-ch)` | receives toast |

**Both print the same output:**

```
tea
toast
```

The difference is **how the sender behaves**:

- **Unbuffered** is like handing a cup directly to someone. You wait until they take it.
- **Buffered** is like putting cups on a counter. You leave them and move on, and you only wait if the counter is full.

#### Mutex

A mutex is a lock for shared data. Think of a **shared notebook** where 2 people count cups, and only the person holding the pen can write.

```go
package main

import (
    "fmt"
    "sync"
)

var cups = 0
var lock sync.Mutex
var wg sync.WaitGroup

func addCup() {
    lock.Lock()     // pick up the pen
    cups = cups + 1 // write the new number
    lock.Unlock()   // put the pen down
    wg.Done()       // say "I'm finished"
}

func main() {
    wg.Add(2)   // 2 tasks to wait for
    go addCup()
    go addCup()
    wg.Wait()   // wait for both
    fmt.Println(cups)
}
```

Output:

```
2
```

Here's what happens:

1. `cups` starts at 0.
2. Two goroutines both want to add 1.
3. One gets the lock first, changes 0 to 1, and unlocks.
4. The other, which was waiting, changes 1 to 2 and unlocks.
5. `main` prints 2.

**Why lock?** Without it, both might read 0 at the same moment and both write 1. One cup would be lost.

So a mutex simply means **"one at a time, please"**.

#### Questions and Answers

**Question 1:** If I start two goroutines tracked by a WaitGroup, then start a third goroutine, and put `wg.Wait()` at the end, does the third wait for the first two?

**Answer:** **No.** All three run concurrently. `wg.Wait()` pauses only `main`, and only at the line where you write it.

```go
wg.Add(2)
go task1()   // calls wg.Done()
go task2()   // calls wg.Done()
go task3()   // doesn't wait for task1 or task2
wg.Wait()    // main waits for task1 and task2 only
```

Since `task3` isn't counted, the program might end before it finishes. To wait for it too, use `wg.Add(3)` and have it call `wg.Done()`.

**Question 2:** If I wait on two channels and then start a goroutine, will the third task start only after both values arrive, whether the channels are buffered or not?

**Answer:** **Yes, if both receives come before the `go` line.**

```go
go task1(ch1)
go task2(ch2)

a := <-ch1   // main waits for a value from task1
b := <-ch2   // then for a value from task2
go task3()   // starts only after both have arrived
```

If you move `go task3()` above the receives, it doesn't wait.

Receiving from an empty channel waits for **both buffered and unbuffered** channels. The difference is on the sending side. As before, `main` also needs to wait for `task3` if you want to be sure it finishes.

### Common Goroutine Tips
- **Pass values as arguments** to anonymous goroutines (`go func(i int) { ... }(i)`) so each goroutine gets its own copy.
- **Always know how a goroutine exits** to avoid goroutine leaks.
- **Only the sender should close a channel**; sending on a closed channel panics.
- **Detect data races** with `go run -race main.go` or `go test -race ./...`.
---

## Quick Recap
- **Installation** – install from go.dev or with a package manager.
- **Run code** – `go run <file>.go`.
- **Build binaries** – `go build`.
- **Modules** – `go mod init`, `go get`, `go mod tidy`.
- **Concurrency** – lightweight goroutines, channels, and the `sync` package.

Feel free to explore the official documentation for deeper topics such as interfaces, reflection, testing, and more.

---

### Next Steps
1. Write a small CLI tool.
2. Experiment with the standard library (`net/http`, `io`, `encoding/json`).
3. Build a web server using `net/http`.
4. Contribute to an open‑source Go project.

Happy coding! 🚀
