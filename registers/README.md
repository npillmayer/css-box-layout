# registers

Import `github.com/npillmayer/css-box-layout/registers`. Start with a zero
value and keep the result of each update. Older versions stay available.

## Take items in order

```go
var queue registers.Register[string]
queue = queue.Append("first").Append("second")

item, rest, ok := queue.Take()
fmt.Println(item, ok, rest.Len()) // first true 1
fmt.Println(queue.Len())          // 2

rest = rest.Prepend("continued")
fmt.Println(rest.First()) // continued true
```

Use `First` to peek. Check `ok` to distinguish an empty register from a
stored zero or nil. If an item contains a slice, map or pointer, keep its
referenced data read-only while any version uses it.

## Try a placement and keep a checkpoint

Use a `RegisterBank` to track several named queues. Keep the original bank
until you accept a placement. Retry from that bank if the item does not fit.

```go
var bank registers.RegisterBank[string]
bank = bank.Append("body", "paragraph").Append("body", "figure")
bank = bank.Append("notes", "footnote")

item, trial, ok := bank.Take("body")
if ok {
	fmt.Println(item)               // paragraph
	fmt.Println(bank.First("body")) // paragraph true
	bank = trial                    // Accept the placement.
}
fmt.Println(bank.First("body"))  // figure true
fmt.Println(bank.First("notes")) // footnote true
```

To resume partway through an item, prepare the remainder yourself and
`Prepend` it to the trial bank. See the [runnable examples](example_test.go)
for checkpoint reuse, front insertion and stored zero values.
