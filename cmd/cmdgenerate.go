package cmd

import (
	"fmt"

	"github.com/enpace/jsondoc/pkg/schema"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "generate",
		Short: "Generate documentation from JSON schemas",
		Run: func(cmd *cobra.Command, args []string) {
			cmd.Println("here we go")
			// output, _ := cmd.Flags().GetString("output")
			// overwrite, _ := cmd.Flags().GetBool("overwrite")
			schemas, _ := cmd.Flags().GetStringSlice("schemas")
			template, _ := cmd.Flags().GetString("template")
			output, _ := cmd.Flags().GetString("output")
			overwrite, _ := cmd.Flags().GetBool("overwrite")
			depth, _ := cmd.Flags().GetInt("depth")
			for _, schemaFile := range schemas {
				cmd.Printf("Processing schema file: %s\n", schemaFile)
				jsonSchema := schema.NewSchema(schemaFile)
				if err := jsonSchema.Load(); err != nil {
					panic(fmt.Sprintf("Error loading schema: %v\n", err))
				}
				cmd.Printf("Loaded schema ID: %s\n", *jsonSchema.Schema.ID)
				docSchema := schema.NewDocSchema(jsonSchema, depth)
				if err := docSchema.Generate(); err != nil {
					panic(fmt.Sprintf("Error generating documentation: %v\n", err))
				}
				if err := docSchema.Render(template, output, overwrite); err != nil {
					panic(fmt.Sprintf("Error rendering documentation: %v\n", err))
				}
			}
		},
	})
}
