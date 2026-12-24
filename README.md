# learn-go
# learn-go

Small programs I'm writing while learning Go.

## Programs

### 1. Divide (`main.go`)

Divides two numbers and returns an error when dividing by zero.

```
go run .
```

Output:

```
Result: 5
```

**What I learned**
- Functions can return more than one value
- Errors are ordinary values, checked with `if err != nil`
- Go won't compile if a local variable is declared but never used

### 2. Word counter (`wordcount/`)

Counts how many times each word appears in a piece of text.

```
go run ./wordcount
```

Output:

```
map[and:2 bird:1 cat:1 dog:1 the:3]
```

**What I learned**
- `strings.Fields` splits text on whitespace
- `for _, word := range words` loops over a slice, ignoring the index
- A missing map key returns the zero value, so `counts[word]++` works on the first occurrence

## Running it

Install [Go](https://go.dev/dl/), clone this repo, and run the commands above from the project root.
