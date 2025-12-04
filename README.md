# slice-filter

Generic slice filtering library for Go with support for chained filters and error handling.

## Features

- **Generic**: Works with any type using Go generics
- **Chained filters**: Apply multiple filters sequentially
- **In-place or copy**: Option to work with original data or create a copy
- **Error handling**: Stop filtering on error
- **Efficient**: Uses in-place partitioning algorithm

## Installation

```bash
go get github.com/cadyrov/filter-test
```

## Usage

### Basic Example

```go
package main

import (
	"fmt"
	"github.com/cadyrov/filter-test"
)

func main() {
	data := []string{"a", "bc", "D", "efg"}
	
	result, err := slicefilter.New(data, nil).
		Add(func(s string) (bool, error) {
			return len(s) < 3, nil
		}).
		Exec()
	
	if err != nil {
		panic(err)
	}
	
	fmt.Println(result) // ["a", "bc", "D"]
}
```

### Multiple Filters

Filters are applied sequentially:

```go
result, err := slicefilter.New([]string{"a", "bc", "D"}, nil).
	Add(func(s string) (bool, error) {
		return true, nil // pass all
	}).
	Add(func(s string) (bool, error) {
		return len(s) < 2, nil // filter by length
	}).
	Exec()

// result: ["a", "D"]
```

### Error Handling

If any filter returns an error, filtering stops and returns the error:

```go
result, err := slicefilter.New([]string{"a", "bc"}, nil).
	Add(func(s string) (bool, error) {
		return true, errors.New("something went wrong")
	}).
	Exec()

// result: nil
// err: "something went wrong"
```

### With Copy Function

To preserve original data, provide a copy function:

```go
original := []string{"a", "bc", "D"}

result, err := slicefilter.New(original, func(s string) string {
	return s // simple copy for strings
}).
	Add(func(s string) (bool, error) {
		return len(s) < 2, nil
	}).
	Exec()

// original is unchanged
// result: ["a", "D"]
```

### Custom Types

Works with any type:

```go
type User struct {
	Name string
	Age  int
}

users := []User{
	{Name: "Alice", Age: 25},
	{Name: "Bob", Age: 17},
	{Name: "Charlie", Age: 30},
}

adults, err := slicefilter.New(users, nil).
	Add(func(u User) (bool, error) {
		return u.Age >= 18, nil
	}).
	Exec()
```

## API

### `New[T any](arr []T, copy func(v T) T) *Filter[T]`

Creates a new filter instance.

- `arr`: Input slice to filter
- `copy`: Optional function to copy elements. If `nil`, filter modifies original data.

### `Add(fns ...filterFunc[T]) *Filter[T]`

Adds one or more filter functions. Returns `*Filter[T]` for chaining.

Filter function signature: `func(v T) (bool, error)`
- `bool`: `true` to keep element, `false` to filter out
- `error`: Return error to stop filtering

### `Exec() ([]T, error)`

Executes all filters and returns filtered slice and error.

## Performance

Benchmark results (Apple M1 Pro):

```
BenchmarkFilter_Large_10K-8         34788    33018 ns/op   57352 B/op    2 allocs/op
BenchmarkFilter_MultipleFilters-8   25238    47779 ns/op   57400 B/op    4 allocs/op
BenchmarkFilter_WithCopy-8          20834    56459 ns/op  221195 B/op    3 allocs/op
BenchmarkFilter_WithoutCopy-8       33453    35604 ns/op   57352 B/op    2 allocs/op
BenchmarkBaseline_SimpleLoop-8      52824    22599 ns/op  163843 B/op    1 allocs/op
```

Run benchmarks:

```bash
go test -bench=. -benchmem
```

## Notes

- Filter modifies the original slice when no copy function is provided
- Filters are applied in reverse order (LIFO stack)
- Returns `nil` slice on error

## License

MIT

