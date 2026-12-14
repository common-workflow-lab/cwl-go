package cwl12_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"path"

	"github.com/common-workflow-lab/cwl-go/cwl12"
)

var echoTool = []byte(`
cwlVersion: v1.2
class: CommandLineTool
baseCommand: echo
inputs:
  message: string
outputs: []
`)

func ExampleLoadDocument() {
	doc, err := cwl12.LoadDocument("testdata/examples/valid_count-lines1-wf.cwl")
	if err != nil {
		log.Fatal(err)
	}
	if workflow, ok := doc.(*cwl12.Workflow); ok {
		fmt.Println(len(workflow.Steps))
	}
	// Output: 2
}

func ExampleLoadDocument_url() {
	doc, err := cwl12.LoadDocument("https://raw.githubusercontent.com/common-workflow-language/cwl-v1.2/main/tests/count-lines1-wf.cwl")
	if err != nil {
		log.Fatal(err)
	}
	if workflow, ok := doc.(*cwl12.Workflow); ok {
		fmt.Println(len(workflow.Steps))
	}
}

func ExampleSave_create() {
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
	// Output: {"baseCommand":"echo","class":"CommandLineTool","inputs":[{"id":"message","type":"string"}],"outputs":[]}
}

func ExampleLoadDocumentBytes() {
	doc, err := cwl12.LoadDocumentBytes(echoTool, "echo.cwl")
	if err != nil {
		log.Fatal(err)
	}
	if tool, ok := doc.(*cwl12.CommandLineTool); ok {
		for _, input := range tool.Inputs {
			fmt.Println(tool.BaseCommand, path.Base(input.ID), input.Type)
		}
	}
	// Output: echo echo.cwl#message string
}

func ExampleLoadDocumentBytes_graph() {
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
	// Output:
	// ls
	// pwd
}

func ExampleValidationError() {
	data := []byte("cwlVersion: v1.2\nclass: CommandLineTool\nbaseCommand: 3\ninputs: []\noutputs: []\n")
	_, err := cwl12.LoadDocumentBytes(data, "bad.cwl")
	var invalid *cwl12.ValidationError
	if errors.As(err, &invalid) {
		fmt.Println(invalid.Line, invalid.Message)
	}
	// Output: 1 invalid CommandLineTool
}

func ExampleSave() {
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
	// Output: ["Print a message",["echo","-n"]]
}
