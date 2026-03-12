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

## Stage 3: Structs & Methods

### Structs — custom data types
```go
type Contact struct {
    Name  string
    Phone string
    Email string
}

// Create one
c := Contact{Name: "Kareem", Phone: "555-0101", Email: "k@example.com"}
```

### Methods
```go
// Value receiver — read only, works on a copy
func (cb ContactBook) List() { ... }

// Pointer receiver — modifies the original, use when changing data
func (cb *ContactBook) Add(name, phone, email string) { ... }
```
**Rule of thumb:** if the method changes the struct, use `*` (pointer receiver).

### Multiple return values — the "found or not" pattern
```go
func (cb ContactBook) Find(name string) (Contact, bool) {
    // returns the item AND whether it was found
}

if contact, found := book.Find("Aisha"); found {
    fmt.Println(contact.Phone)
}
```

### Slice tricks — deleting an element by index
```go
// Remove element at index i
slice = append(slice[:i], slice[i+1:]...)
```

---

## Up Next: Stage 4 — Interfaces

- Define behavior contracts with `interface`
- Write functions that work with any type that satisfies an interface
- Understand how Go does polymorphism without inheritance
