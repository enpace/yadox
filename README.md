# YaDox

YaDox generates markdown documentation suitable for README.md from JSON schema files.

Features:

- Resolves and tries to load all references in schema files.
- Creates a Markdown file from Schema.
- Outputs to a table format.
- Choose depth, more complex schemas will be rendered to extra tables.

## Usage

To generate a *README.md* from the examples:

```
yadox generate --schemas ./examples/helmchart/values.schema.json -o ./examples/helmchart/README.md -w
```

```
Generate documentation from JSON schemas

Usage:
  jsondoc generate [flags]

Flags:
      --depth int         depth of schema documentation generation (default 2)
  -h, --help              help for generate
  -o, --output string     output file path (default "README.md")
  -w, --overwrite         overwrite existing file
  -s, --schemas strings   list of JSON schema files to process (required)
  -m, --template string   template file for documentation generation

Global Flags:
      --config string   config file (default: config.yaml if exists)
```

## Custom templates

You can use custom templates by specifying a template file. Change the builtin template to your needs. 

The builtin template can be found [here](./template.go.tmpl)
