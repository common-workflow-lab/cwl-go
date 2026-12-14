package main

import (
	"log"
	"os"

	"go.yaml.in/yaml/v3"

	"github.com/common-workflow-lab/cwl-go/cwl12"
)

func main() {
	version := cwl12.CWLVersionV12
	prefix := "-n"
	tool := &cwl12.CommandLineTool{
		ID:          "echo.cwl",
		Class:       cwl12.CommandLineToolClassCommandLineTool,
		CwlVersion:  &version,
		BaseCommand: "echo",
		Inputs: []*cwl12.CommandInputParameter{{
			ID:           "message",
			Type:         cwl12.CWLTypeString,
			InputBinding: &cwl12.CommandLineBinding{Prefix: &prefix},
		}},
		Outputs: []*cwl12.CommandOutputParameter{},
	}
	if err := yaml.NewEncoder(os.Stdout).Encode(cwl12.Save(tool, "", false)); err != nil {
		log.Fatal(err)
	}
}
