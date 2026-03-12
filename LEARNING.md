# Go Learning Notes

Hands-on notes from learning Go from zero to professional.

---

## Stage 1: The Basics

### Variables
```go
name := "Kareem"       // short declaration (inside functions)
var age int = 25       // explicit declaration
```

### Data Types
| Type | Example |
|------|---------|
| `int` | `42` |
| `float64` | `3.14` |
| `string` | `"hello"` |
| `bool` | `true` / `false` |

### Functions
```go
func add(a, b int) int {
    return a + b
}
```
- Functions can return multiple values
- Types come after parameter names

---

## Stage 2: Collections & Control Flow

### Slices
```go
numbers := []int{1, 2, 3, 4, 5}
```

### Maps (Key-Value)
```go
skills := map[string]string{
    "Language": "Go",
    "Level":    "Beginner",
}
```

### Loops
```go
for _, num := range numbers {
    fmt.Println(num)
}
```
- Go only has `for` — no `while` keyword
- `_` ignores the index

### Conditionals
```go
if age >= 18 {
    fmt.Println("Adult")
}
```

---

## Up Next: Stage 3 — Structs & Methods

- Define custom types with `struct`
- Attach behavior with methods
- Understand value vs pointer receivers
