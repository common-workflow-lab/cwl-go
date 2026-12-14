package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/common-workflow-lab/cwl-go/cwl12"
)

func main() {
	if len(os.Args) != 2 {
		log.Fatal("usage: load FILE")
	}
	doc, err := cwl12.LoadDocument(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	switch process := doc.(type) {
	case *cwl12.CommandLineTool:
		for _, input := range process.Inputs {
			fmt.Println("input:", input.ID)
		}
	case *cwl12.Workflow:
		for _, step := range process.Steps {
			fmt.Println("step:", step.ID)
			if step.When != nil {
				fmt.Println("runs when:", *step.When)
			}
		}
	default:
		fmt.Printf("%T\n", process)
	}
	saved, err := json.MarshalIndent(cwl12.Save(doc, "", false), "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(saved))
}
