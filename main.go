package main

import "github.com/alfa-alex/open2opaque-bug-reproducer/pb"

func main() {
	var foo pb.Foo
	foo.Bar = new(true) // rewritten to `foo.SetBar(false)` by `go run google.golang.org/open2opaque@latest rewrite -levels=green ./...`
}
