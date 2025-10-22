package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile string
)

// rootCmd represents the base command when called without any subcommands
var rootCmd = &cobra.Command{
	Use:   "jsondoc",
	Short: "jsondoc is a starter CLI using Cobra and Viper",
	Long: `jsondoc is an empty Go project scaffold.

It demonstrates integrating Cobra (for CLI commands) and Viper (for configuration).
You can extend this by adding subcommands under the cmd/ directory.`,
}

// Execute adds all child commands to the root command and sets flags appropriately.
// This is called by main.main(). It only needs to happen once to the rootCmd.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(initConfig)

	// Persistent flags, global for the application.
	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default: config.yaml if exists)")

	// Example of local flag (only for root command)
	rootCmd.Flags().BoolP("toggle", "t", false, "Example toggle flag")
	commands := rootCmd.Commands()
	var versionCmd *cobra.Command
	var generateCmd *cobra.Command
	for _, c := range commands {
		if c.Name() == "version" {
			versionCmd = c
		}
		if c.Name() == "generate" {
			generateCmd = c
		}
	}
	if versionCmd == nil || generateCmd == nil {
		fmt.Fprintln(os.Stderr, "a command was not registered.")
		os.Exit(1)

	}
	if generateCmd != nil {
		generateCmd.PersistentFlags().StringP("output", "o", "README.md", "output file path")
		generateCmd.PersistentFlags().BoolP("overwrite", "w", false, "overwrite existing file")
		generateCmd.PersistentFlags().StringSliceP("schemas", "s", nil, "list of JSON schema files to process (required)")
		generateCmd.MarkPersistentFlagRequired("schemas")
		generateCmd.PersistentFlags().StringP("template", "m", "template.go.tmpl", "template file for documentation generation")
		generateCmd.PersistentFlags().Int("depth", 2, "depth of schema documentation generation")
	}

}

// initConfig reads in config file and ENV variables if set.
func initConfig() {
	if cfgFile != "" {
		// Use config file from the flag.
		viper.SetConfigFile(cfgFile)
	} else {
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
	}

	viper.SetEnvPrefix("JSONDOC")
	viper.AutomaticEnv()

	if err := viper.ReadInConfig(); err == nil {
		fmt.Fprintf(os.Stderr, "Using config file: %s\n", viper.ConfigFileUsed())
	}
}
