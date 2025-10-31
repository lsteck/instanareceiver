Test for Instana REST API calls used for OTEL Extract Project

## Attempt 1

I created 3 modules but maybe I should have only made them packages

* extractor
* instrumentation
* metrics

```
~/go/src/instana/extractor
➜ go mod init instana.extractor/extractor
go: creating new go.mod: module instana.extractor/extractor
```


```
~/go/src/instana/instrumentation
➜ go mod init instana.extractor/instrumentation
go: creating new go.mod: module instana.extractor/instrumentation
```

```
~/go/src/instana/metrics
➜ go mod init instana.extractor/metrics
go: creating new go.mod: module instana.extractor/metrics
```

Defined extractor.go as `package main`

update extractor mod to locate other modules
```
~/go/src/instana/extractor
➜ go mod edit -replace instana.extractor/instrumentation=../instrumentation
~/go/src/instana/extractor
➜ go mod edit -replace instana.extractor/metrics=../metrics
```
Results to this in `/extractor/go.mod`
```
replace instana.extractor/instrumentation => ../instrumentation

replace instana.extractor/metrics => ../metrics
```

Then run `go mod tidy` from `extractor` folder
```
➜ go mod tidy
go: found instana.extractor/instrumentation in instana.extractor/instrumentation v0.0.0-00010101000000-000000000000
go: found instana.extractor/metrics in instana.extractor/metrics v0.0.0-00010101000000-000000000000
```

And this adds this to `go.mod` in `extractor` folder
```
require (
	instana.extractor/instrumentation v0.0.0-00010101000000-000000000000
	instana.extractor/metrics v0.0.0-00010101000000-000000000000
)
```

I can now run program
```
 ~/go/src/instana/extractor
➜ go run .
Start extractor main
Extracting Instrumentation
Extracting Metrics
```

Ok, I don't think I should have created Modules.  They are for libraries, are a collection of packages.
```
A package in Go is a collection of related Go source files that are compiled together, while a module is a collection of packages that are versioned and distributed together. Essentially, packages are the building blocks of Go code, and modules help manage dependencies and versions of those packages.
```

## Attempt 2

See [Organizing a Go module](https://go.dev/doc/modules/layout)
Good Document with images on folder/repository structure [Managing module source](https://go.dev/doc/modules/managing-source)

Good article [Eleven tips for structuring your Go projects](https://www.alexedwards.net/blog/11-tips-for-structuring-your-go-projects)

So I'll follow [this structure](https://go.dev/doc/modules/layout#package-or-command-with-supporting-packages)

define module
```
➜ go mod init github.com/lsteck/instanareceiver
go: creating new go.mod: module github.com/lsteck/instanareceiver
go: to add module requirements and sums:
        go mod tidy
```

Moved packages under internal and removed the go.mod files from them.



