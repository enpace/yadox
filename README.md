# jsondoc

Starter empty Go project scaffold using [Cobra](https://github.com/spf13/cobra) and [Viper](https://github.com/spf13/viper).

## Features
- Cobra for CLI command framework
- Viper for configuration via file + environment variables
- Example root command with a toggle flag

## Getting Started
```bash
# Ensure Go is installed (Go 1.23+ recommended even though go.mod lists 1.24.0)
# Clone and run help
 go run . --help
```

## Configuration
`config.example.yaml` is provided. Copy it to `config.yaml` or point to a different file:
```bash
go run . --config myconfig.yaml
```
Environment variables can override config values. Prefix: `JSONDOC_`.
For example:
```bash
export JSONDOC_OUTPUTDIR=/tmp/out
export JSONDOC_LOGLEVEL=debug
```

## Adding Commands
Create a new file in `cmd/` (e.g. `version.go`) and attach it to `rootCmd`:
```go
package cmd

import "github.com/spf13/cobra"

func init() {
    rootCmd.AddCommand(&cobra.Command{
        Use:   "version",
        Short: "Print version",
        Run: func(cmd *cobra.Command, args []string) {
            cmd.Println("v0.1.0")
        },
    })
}
```

## Next Steps
- Add unit tests using Go's testing package
- Wire structured logging (zap, slog, logrus)
- Support JSON/YAML output formatting
- Add CI workflow (lint + tests)

## License
MIT (add a LICENSE file if desired)
