# Write DDG Bang Consts

The base library defined a map of bangs (serialised into a convenient struct) containing implementation details of each bang in DuckDuckGo.  This tool writes these to the const file.

```bash
 $ go generate  # or go run tools/writeconsts/main.go
[INFO] Generating library file
[INFO] Found base module path at /Users/jakeireland/projects/bangs
[INFO] Found data at duckduckgo.com/bang.js [2220546 bytes]
[INFO] Wrote 2837968 bytes to "/Users/jakeireland/projects/bangs/consts.go"
[INFO] Successfully ran `go fmt` on output file "/Users/jakeireland/projects/bangs/consts.go"
```
