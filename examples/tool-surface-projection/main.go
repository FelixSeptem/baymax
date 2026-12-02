package main

import (
	"fmt"
	"strings"

	"github.com/FelixSeptem/baymax/tool/surfaceprojection"
)

func main() {
	input := surfaceprojection.Input{
		Version:    surfaceprojection.Version,
		SnapshotID: "demo-snapshot",
		Tools: []surfaceprojection.Tool{
			{ID: "t1", Name: "repo.read", Description: "Read a file", SchemaDigest: strings.Repeat("a", 64), SchemaBytes: 512, ReadOnly: true, Admitted: true},
			{ID: "t2", Name: "repo.write", Description: "Write a file", SchemaDigest: strings.Repeat("b", 64), SchemaBytes: 768, Admitted: true, PreferDeferred: true},
			{ID: "t3", Name: "shell.exec", Description: "Run a command", SchemaDigest: strings.Repeat("c", 64), SchemaBytes: 1024, Admitted: true},
		},
		Policy: surfaceprojection.Policy{
			DeferSchemas:   true,
			MaxFullSchemas: 1,
			DenyTools:      []string{"shell.exec"},
		},
	}

	result, err := surfaceprojection.Project(input)
	if err != nil {
		panic(err)
	}
	fmt.Printf("conclusion=%s full=%d deferred=%d denied=%d saved_schema_bytes=%d\n",
		result.Conclusion, len(result.Full), len(result.Deferred), len(result.Denied), result.SavedSchemaBytes)
	for _, entry := range result.Full {
		fmt.Printf("full: %s\n", entry.Name)
	}
	for _, entry := range result.Deferred {
		fmt.Printf("deferred: %s\n", entry.Name)
	}
}
