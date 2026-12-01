# nullable
[![Go Reference](https://pkg.go.dev/badge/github.com/solsw/nullable.svg)](https://pkg.go.dev/github.com/solsw/nullable)
[![GitHub](https://img.shields.io/badge/github--green?logo=github)](https://github.com/solsw/nullable)

`nullable.Nullable[T]` holds an optional value of any Go type. Use it when the zero value of `T` has meaning of its own.
For example, an unset retry count can mean "use the default", while an explicit `0` can mean "disable retries".

## Installation

```sh
go get github.com/solsw/nullable
```

## Example

The zero value of `Nullable[int]` is ready to use. The boolean returned by `Get` tells you whether a value is present.

```go
package main

import (
	"fmt"

	"github.com/solsw/nullable"
)

func main() {
	var retries nullable.Nullable[int]
	fmt.Println(retries.Get()) // 0 false

	retries.Set(0)
	fmt.Println(retries.Get()) // 0 true

	retries.Null()
	fmt.Println(retries.Get()) // 0 false
}
```

## API

| Call | Behavior |
| --- | --- |
| `nullable.NewNull[T]()` | Returns a `*Nullable[T]` with no value. |
| `nullable.New(v)` | Returns a `*Nullable[T]` holding `v`, with `T` inferred from the argument. |
| `n.Get()` | Returns the stored value and `true` when present, or the zero value of `T` and `false` when absent. |
| `n.Has()` | Reports whether a value is present. |
| `n.Set(v)` | Stores `v`, replacing any previous value. |
| `n.Null()` | Clears the stored value. |

For pointer types, a stored pointer can itself be nil. For example, `nullable.New[*int](nil).Get()` returns `(nil, true)`, and `nullable.NewNull[*int]().Get()` returns `(nil, false)`.
