# YaDox

YaDox generates markdown documentation suitable for README.md from JSON schema files.

If you have a schema for your YAML, you can use it to automatically document it, e.g. using CICD.

[![Support](./media/console-movie.svg)]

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

## TODO

This project is in an early stage, there are some things on the roadmap:

- Resolving templates located on webservers (http)
- Improve documentation of non-leaf properties
- Write into a section of an existing readme file
- Schaffold a JSON schema from a yaml file.

## Support

This project is under patronage of

[![Support](./media/enpace-small.png)](https://enpace.ch)
