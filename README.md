# cwl-go

[![test](https://github.com/common-workflow-lab/cwl-go/actions/workflows/test.yml/badge.svg)](https://github.com/common-workflow-lab/cwl-go/actions/workflows/test.yml)
[![Coverage Status](https://coveralls.io/repos/github/common-workflow-lab/cwl-go/badge.svg?branch=main)](https://coveralls.io/github/common-workflow-lab/cwl-go?branch=main)
[![Go Reference](https://pkg.go.dev/badge/github.com/common-workflow-lab/cwl-go.svg)](https://pkg.go.dev/github.com/common-workflow-lab/cwl-go)
[![license](https://badgen.net/github/license/common-workflow-lab/cwl-go)](https://github.com/common-workflow-lab/cwl-go/blob/main/LICENSE.txt)

This project contains Go packages for [CWL](https://www.commonwl.org/) documents.
[Schema Salad](https://github.com/common-workflow-language/schema_salad) generates them from the CWL schemas.

The packages do the following:

- Load and validate CWL v1.0, v1.1 and v1.2 documents.
- Load documents from a path, a URL or memory.
- Create, edit and save documents.

## Installation

This module requires Go 1.23 or later.

```
go get github.com/common-workflow-lab/cwl-go
```

Each CWL version has its own package: `cwl10`, `cwl11` and `cwl12`.

## Loading documents

Load a document by path:

```go
doc, err := cwl12.LoadDocument("cwl12/testdata/examples/valid_count-lines1-wf.cwl")
if err != nil {
	log.Fatal(err)
}
if workflow, ok := doc.(*cwl12.Workflow); ok {
	fmt.Println(len(workflow.Steps))
}
```

Output:

```
2
```

Load a document by URL:

```go
doc, err := cwl12.LoadDocument("https://raw.githubusercontent.com/common-workflow-language/cwl-v1.2/main/tests/count-lines1-wf.cwl")
if err != nil {
	log.Fatal(err)
}
if workflow, ok := doc.(*cwl12.Workflow); ok {
	fmt.Println(len(workflow.Steps))
}
```

Output:

```
2
```

Load a document from memory:

```go
var echoTool = []byte(`
cwlVersion: v1.2
class: CommandLineTool
baseCommand: echo
inputs:
  message: string
outputs: []
`)

doc, err := cwl12.LoadDocumentBytes(echoTool, "echo.cwl")
if err != nil {
	log.Fatal(err)
}
if tool, ok := doc.(*cwl12.CommandLineTool); ok {
	for _, input := range tool.Inputs {
		fmt.Println(tool.BaseCommand, path.Base(input.ID), input.Type)
	}
}
```

Output:

```
echo echo.cwl#message string
```

A `$graph` file loads as `[]any`:

```go
data := []byte(`
cwlVersion: v1.2
$graph:
  - {id: first, class: CommandLineTool, baseCommand: ls, inputs: [], outputs: []}
  - {id: second, class: CommandLineTool, baseCommand: pwd, inputs: [], outputs: []}
`)
doc, err := cwl12.LoadDocumentBytes(data, "tools.cwl")
if err != nil {
	log.Fatal(err)
}
if processes, ok := doc.([]any); ok {
	for _, process := range processes {
		if tool, ok := process.(*cwl12.CommandLineTool); ok {
			fmt.Println(tool.BaseCommand)
		}
	}
}
```

Output:

```
ls
pwd
```

A document that fails validation returns a `ValidationError`:

```go
data := []byte("cwlVersion: v1.2\nclass: CommandLineTool\nbaseCommand: 3\ninputs: []\noutputs: []\n")
_, err := cwl12.LoadDocumentBytes(data, "bad.cwl")
var invalid *cwl12.ValidationError
if errors.As(err, &invalid) {
	fmt.Println(invalid.Line, invalid.Message)
}
```

Output:

```
1 invalid CommandLineTool
```

## Creating, editing and saving documents

Create a `CommandLineTool`:

```go
tool := &cwl12.CommandLineTool{
	Class:       cwl12.CommandLineToolClassCommandLineTool,
	BaseCommand: "echo",
	Inputs:      []*cwl12.CommandInputParameter{{ID: "message", Type: cwl12.CWLTypeString}},
	Outputs:     []*cwl12.CommandOutputParameter{},
}
text, err := json.Marshal(cwl12.Save(tool, "", false))
if err != nil {
	log.Fatal(err)
}
fmt.Println(string(text))
```

Output:

```
{"baseCommand":"echo","class":"CommandLineTool","inputs":[{"id":"message","type":"string"}],"outputs":[]}
```

Edit a loaded document:

```go
doc, err := cwl12.LoadDocumentBytes(echoTool, "echo.cwl")
if err != nil {
	log.Fatal(err)
}
tool, ok := doc.(*cwl12.CommandLineTool)
if !ok {
	log.Fatal("not a CommandLineTool")
}
label := "Print a message"
tool.Label = &label
tool.BaseCommand = []string{"echo", "-n"}
saved, ok := cwl12.Save(tool, "", false).(map[string]any)
if !ok {
	log.Fatal("not a map")
}
text, err := json.Marshal([]any{saved["label"], saved["baseCommand"]})
if err != nil {
	log.Fatal(err)
}
fmt.Println(string(text))
```

Output:

```
["Print a message",["echo","-n"]]
```

## Example programs

[`examples/load`](examples/load/main.go) loads a document and prints it as JSON.
[`examples/create`](examples/create/main.go) creates a `CommandLineTool` and prints it as YAML.

Run them from the repository root:

```
go run ./examples/load cwl12/testdata/examples/valid_count-lines1-wf.cwl
go run ./examples/create
```

## Documentation

The API documentation is at <https://pkg.go.dev/github.com/common-workflow-lab/cwl-go>.

## Limitations

Each package loads only documents of its CWL version.
[cwl-upgrader](https://pypi.org/project/cwl-upgrader/) converts older documents to newer versions.

## How is the code generated?

[`regenerate.sh`](regenerate.sh) generates the three packages from the CWL schemas.
The script needs `cwltool`.
It also needs the Go codegen of Schema Salad.
No Schema Salad release has the Go codegen yet.

Install both tools and run the script:

```
pip install cwltool git+https://github.com/hat-im/schema_salad.git@cwl-golang
./regenerate.sh
```

## Running tests

```
go test ./...
```

The tests load CWL conformance documents.
`cwltool` accepts each of these documents.
The tests skip documents of other CWL versions.
They also skip files with `:` in their names.
Go modules can't contain such files.

## Contributing

[Schema Salad](https://github.com/common-workflow-language/schema_salad) generates the code of this project.
Don't edit the generated code by hand.
File issues and pull requests against Schema Salad.

## License

This project is licensed under the [Apache License, Version 2.0](https://www.apache.org/licenses/LICENSE-2.0.txt).
