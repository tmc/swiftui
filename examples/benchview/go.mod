module github.com/tmc/swiftui/examples/benchview

go 1.27.0

require (
	github.com/tmc/swiftui v0.0.0
	github.com/tmc/swiftui/pure v0.0.0
	golang.org/x/perf v0.0.0-20260312031701-16a31bc5fbd0
)

require (
	github.com/aclements/go-moremath v0.0.0-20210112150236-f10218a38794 // indirect
	github.com/ebitengine/purego v0.10.2 // indirect
	github.com/tmc/swiftgo v0.1.1-0.20261123013851-e8d86b589306 // indirect
)

replace github.com/tmc/swiftui => ../..

replace github.com/tmc/swiftui/pure => ../../pure
