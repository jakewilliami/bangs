<h1 align="center">DuckDuckGo Bangs</h1>

Small library for DuckDuckGo "bangs" serialised in Go.

## Quick Start

Get the module:
```bash
$ go get github.com/jakewilliami/bangs
```

Basic library usage:
```go
package main

import (
	"fmt"

	"github.com/jakewilliami/bangs"
)

func main() {
	bang := bangs.Map["g"]
	fmt.Printf("%v\n", bang.Name)  // "Google"
}
```

Types:
```go
type Bang struct {
	Category    Category
	SubCategory SubCategory
	Name        string
	Bang        string // Trigger
	Domain      string
	URL         string
	R           int // Possibly "revision"
}

const (
	// Categories
	Entertainment  Category = "Entertainment"
	Multimedia     Category = "Multimedia"
	// ...

	// Sub-categories
	Movies           SubCategory = "Movies"
	General          SubCategory = "General"
	Google           SubCategory = "Google"
	// ...
)
```

Generating the library file and checking its validity:
```shell
$ go generate
[INFO] Generating library file
[INFO] Found base module path at /Users/jakeireland/projects/bangs
[INFO] Found data at duckduckgo.com/bang.js [2220546 bytes]
[INFO] Wrote 2837968 bytes to "/Users/jakeireland/projects/bangs/consts.go"
[INFO] Successfully ran `go fmt` on output file "/Users/jakeireland/projects/bangs/consts.go"
```
