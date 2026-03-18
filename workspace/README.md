# Day 1: Go Fundamentals Refresher

Welcome to Day 1! Today we'll refresh the core concepts of Go to build a solid foundation.

## Learning Objectives
- Master Go's type system and variable declarations
- Understand control flow structures
- Work with arrays, slices, and pointers
- Write idiomatic Go code

## Topics Covered

### 1. Variables and Types

#### Variable Declaration
```go
// Explicit type
var name string = "Go"

// Type inference
var version = 1.21

// Short declaration (inside functions only)
count := 42

// Multiple variables
var x, y int = 1, 2
a, b := "hello", "world"

// Zero values: 0 for numbers, "" for strings, false for bool, nil for pointers
var number int    // 0
var text string   // ""
var ready bool    // false
```

#### Basic Types
- `bool`
- `string`
- `int`, `int8`, `int16`, `int32`, `int64`
- `uint`, `uint8`, `uint16`, `uint32`, `uint64`
- `float32`, `float64`
- `complex64`, `complex128`
- `byte` (alias for uint8)
- `rune` (alias for int32, represents a Unicode code point)

#### Type Conversions
```go
var i int = 42
var f float64 = float64(i)
var u uint = uint(f)

// String conversions
s := string(65) // "A"
num := strconv.Atoi("123")
```

### 2. Constants
```go
const Pi = 3.14159
const (
    StatusOK = 200
    StatusNotFound = 404
)

// iota for enumerations
const (
    Sunday = iota  // 0
    Monday         // 1
    Tuesday        // 2
)
```

### 3. Control Flow

#### If Statements
```go
if x > 10 {
    fmt.Println("x is large")
} else if x > 5 {
    fmt.Println("x is medium")
} else {
    fmt.Println("x is small")
}

// If with short statement
if err := doSomething(); err != nil {
    return err
}
```

#### For Loops (Go's only loop)
```go
// Traditional for
for i := 0; i < 10; i++ {
    fmt.Println(i)
}

// While-style
for condition {
    // loop
}

// Infinite loop
for {
    // break to exit
}

// Range over collections
for index, value := range slice {
    fmt.Printf("%d: %v\n", index, value)
}

// Ignore index with _
for _, value := range slice {
    fmt.Println(value)
}
```

#### Switch Statements
```go
switch day {
case "Monday":
    fmt.Println("Start of week")
case "Friday":
    fmt.Println("Almost weekend")
default:
    fmt.Println("Midweek")
}

// Switch without condition (clean if-else)
switch {
case x < 0:
    fmt.Println("negative")
case x == 0:
    fmt.Println("zero")
default:
    fmt.Println("positive")
}

// Type switch
switch v := i.(type) {
case int:
    fmt.Printf("Integer: %d\n", v)
case string:
    fmt.Printf("String: %s\n", v)
}
```

### 4. Arrays and Slices

#### Arrays (fixed size)
```go
var arr [5]int
arr[0] = 1

nums := [3]int{1, 2, 3}
auto := [...]int{1, 2, 3, 4} // Compiler counts
```

#### Slices (dynamic, most common)
```go
// Create slice
slice := []int{1, 2, 3}

// Make with length and capacity
s := make([]int, 5)      // len=5, cap=5
s := make([]int, 5, 10)  // len=5, cap=10

// Slicing
arr := [5]int{1, 2, 3, 4, 5}
slice := arr[1:4]  // [2, 3, 4]
slice := arr[:3]   // [1, 2, 3]
slice := arr[2:]   // [3, 4, 5]

// Append
slice = append(slice, 6)
slice = append(slice, 7, 8, 9)

// Length and capacity
len(slice)  // number of elements
cap(slice)  // capacity of underlying array
```

### 5. Pointers

```go
// Pointer basics
x := 42
p := &x        // p is pointer to x
fmt.Println(*p) // read x through pointer (42)
*p = 21        // set x through pointer

// Zero value of pointer is nil
var ptr *int
if ptr == nil {
    fmt.Println("pointer is nil")
}

// Go has no pointer arithmetic (unlike C)
```

### 6. Strings

```go
s := "Hello, World"
len(s)      // length in bytes
s[0]        // byte at index
s[1:5]      // substring

// Strings are immutable
// Use strings.Builder for efficient concatenation

// Runes for Unicode
r := '世'  // rune literal
for i, r := range "Hello 世界" {
    fmt.Printf("%d: %c\n", i, r)
}
```

## Key Takeaways
- Use `:=` for short variable declarations inside functions
- Zero values make code safer (no uninitialized variables)
- Slices are references to arrays (share underlying data)
- Pointers use `&` (address) and `*` (dereference)
- `for` is the only loop keyword
- `switch` doesn't need `break` (no fall-through by default)

## Exercises

Complete the exercises in the `exercises/` directory:
1. `01_variables.go` - Variable declarations and types
2. `02_control_flow.go` - If, for, switch practice
3. `03_slices.go` - Slice manipulation
4. `04_pointers.go` - Pointer basics
5. `05_challenge.go` - Combining concepts

Run exercises:
```bash
cd exercises
go run 01_variables.go
```

## Examples

Check the `examples/` directory for working demonstrations of all concepts.

```bash
cd examples
go run main.go
```

## Next Steps
Once comfortable with these fundamentals, move to Day 2 to learn about functions, methods, and interfaces.
