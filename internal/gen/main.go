package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"log"
	"os"
)

type Field struct {
	Idx  uint8
	Name string
	Type string
}

type Event struct {
	Name   string
	Fields []Field
}

func main() {
	eventsFile := "events.go"

	fset := token.NewFileSet()

	file, err := parser.ParseFile(fset, eventsFile, nil, parser.SkipObjectResolution)
	if err != nil {
		log.Fatalf("Cound not parse file %q: %v", eventsFile, err)
	}

	var events []Event

	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.TYPE {
			continue
		}

		for _, spec := range genDecl.Specs {
			typeSpec, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			structType, ok := typeSpec.Type.(*ast.StructType)
			if !ok {
				continue
			}

			event := Event{
				Name: typeSpec.Name.Name,
			}
			for idx, field := range structType.Fields.List {
				fName := field.Names[0].Name
				fType := fmt.Sprintf("%s", field.Type)
				event.Fields = append(event.Fields, Field{
					Idx:  uint8(idx),
					Name: fName,
					Type: fType,
				})
			}

			events = append(events, event)
		}
	}

	fmt.Fprintf(os.Stderr, "DEBUGPRINT: main.go:28: events=%+v\n", events)
}
