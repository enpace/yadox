package cmd

import (
	"fmt"

	"github.com/enpace/jsondoc/pkg/schema"
	"github.com/rs/zerolog"

	"github.com/spf13/cobra"
)

func init() {
	rootCmd.AddCommand(&cobra.Command{
		Use:   "generate",
		Short: "Generate documentation from JSON schemas",
		Run: func(cmd *cobra.Command, args []string) {
			if verbose, err := rootCmd.Flags().GetBool("verbose"); err == nil && verbose {
				zerolog.SetGlobalLevel(zerolog.DebugLevel)
			} else {
				zerolog.SetGlobalLevel(zerolog.InfoLevel)
			}
			schemas, _ := cmd.Flags().GetStringSlice("schemas")
			template, _ := cmd.Flags().GetString("template")
			output, _ := cmd.Flags().GetString("output")
			overwrite, _ := cmd.Flags().GetBool("overwrite")
			depth, _ := cmd.Flags().GetInt("depth")
			for _, schemaFile := range schemas {
				jsonSchema := schema.NewSchema(schemaFile)
				if err := jsonSchema.Load(); err != nil {
					panic(fmt.Sprintf("Error loading schema: %v\n", err))
				}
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
