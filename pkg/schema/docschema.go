package schema

import (
	"fmt"
	"os"
	"strings"
	"text/template"

	jsonschema "github.com/swaggest/jsonschema-go"
)

type DocSchemaRootEntry struct {
	Title   string
	Entries []*DocSchemaEntry
}

type DocSchemaEntry struct {
	Key         string
	Type        string
	Description string
	Default     string
}

type DocSchema struct {
	Schema  *Schema
	Entries []*DocSchemaRootEntry
	Depth   int
}

func NewDocSchema(schema *Schema) *DocSchema {
	return &DocSchema{
		Schema:  schema,
		Entries: []*DocSchemaRootEntry{},
		Depth:   2,
	}
}

func (ds *DocSchema) Generate() error {
	// for key, prop := range ds.Schema.Schema.Properties {
	// 	_, err := ds.processProperty(key, &prop, "")
	// 	if err != nil {
	// 		return err
	// 	}
	// }
	title := "unknown"
	if ds.Schema.Schema.Title != nil {
		title = *ds.Schema.Schema.Title
	}
	rootEntry := DocSchemaRootEntry{
		Title:   title,
		Entries: []*DocSchemaEntry{},
	}
	ds.Entries = append(ds.Entries, &rootEntry)
	ds.processProperty("", &jsonschema.SchemaOrBool{TypeObject: ds.Schema.Schema}, "", &rootEntry)
	return nil
}

func LoadTemplate(templateFile string) (*template.Template, error) {
	return template.ParseFiles(templateFile)
}

func openOutputFile(output string, overwrite bool) (*os.File, error) {
	flag := os.O_CREATE | os.O_WRONLY
	if overwrite {
		flag |= os.O_TRUNC
	} else {
		flag |= os.O_EXCL
	}
	return os.OpenFile(output, flag, 0644)
}

func (ds *DocSchema) Render(templateFile string, output string, overwrite bool) error {
	// Load template file
	tmpl, err := LoadTemplate(templateFile)
	if err != nil {
		return err
	}
	f, err := openOutputFile(output, overwrite)
	if err != nil {
		return err
	}
	defer f.Close()
	err = tmpl.Execute(f, ds.Entries)
	if err != nil {
		return err
	}
	return nil
}

func (ds *DocSchema) ResetSchema(path string, schema *jsonschema.SchemaOrBool, rootEntry *DocSchemaRootEntry) (*DocSchemaRootEntry, error) {
	title := "unknown"
	if schema.TypeObject != nil {
		if schema.TypeObject.Title != nil {
			title = *schema.TypeObject.Title
		} else {
			if schema.TypeObject.Description != nil {
				title = *schema.TypeObject.Description
			}
		}
	}
	newRootEntry := DocSchemaRootEntry{
		Title:   title,
		Entries: []*DocSchemaEntry{},
	}
	rootEntry.Entries = append(rootEntry.Entries, &DocSchemaEntry{
		Key:         path,
		Type:        "object",
		Description: fmt.Sprintf("See section: %s", title),
	})
	ds.Entries = append(ds.Entries, &newRootEntry)
	rootEntry = &newRootEntry
	return &newRootEntry, nil
}

func (ds *DocSchema) processProperty(key string, schema *jsonschema.SchemaOrBool, parentPath string, rootEntry *DocSchemaRootEntry) error {
	hasProperties := false
	objectType := "unknown"
	if schema.TypeObject != nil {
		if len(schema.TypeObject.Properties) > 0 {
			hasProperties = true
		}
		if schema.TypeObject.Type != nil && schema.TypeObject.Type.SimpleTypes != nil {
			objectType = fmt.Sprintf("%s", *schema.TypeObject.Type.SimpleTypes)
		}
	}
	if objectType == "array" {
		key = fmt.Sprintf("%s[]", key)
	}
	path := parentPath + "." + key
	if parentPath == "" {
		path = key
	}
	if strings.Count(path, ".") >= ds.Depth && hasProperties {
		newRootEntry, err := ds.ResetSchema(path, schema, rootEntry)
		if err != nil {
			return err
		}
		rootEntry = newRootEntry
		path = ""
	}
	arrayType := "unknown"
	if schema.TypeObject != nil {
		propertiesFound := false
		if schema.TypeObject.Type != nil {
			properties := schema.TypeObject.Properties
			if objectType == "array" && schema.TypeObject.Items != nil {
				items := schema.TypeObject.Items
				fmt.Printf("Processing array items for path: %s, items: %v\n", path, items)
				if items.SchemaOrBool != nil && items.SchemaOrBool.TypeObject != nil {
					properties = schema.TypeObject.Items.SchemaOrBool.TypeObject.Properties
					if len(properties) > 0 {
						fmt.Printf("Found array item properties for path: %s, properties: %v\n", path, properties)
					}
					arrayType = fmt.Sprintf("%s", *schema.TypeObject.Items.SchemaOrBool.TypeObject.Type.SimpleTypes)
				}
			}
			for key, prop := range properties {
				propertiesFound = true
				err := ds.processProperty(key, &prop, path, rootEntry)
				if err != nil {
					return err
				}
			}
		}
		if !propertiesFound {
			propType := "unknown"
			if schema.TypeObject.Type != nil && schema.TypeObject.Type.SimpleTypes != nil {
				propType = fmt.Sprintf("%s", *schema.TypeObject.Type.SimpleTypes)
			}
			if objectType == "array" {
				propType = arrayType + "[]"
			}
			fmt.Printf("Processing property: %s - %s\n", path, propType)
			description := ""
			if schema.TypeObject.Description != nil {
				description = *schema.TypeObject.Description
			}
			defaultValue := ""
			if schema.TypeObject.Default != nil {
				defaultValue = fmt.Sprintf("%v", schema.TypeObject.Default)
			}
			entry := DocSchemaEntry{
				Key:         path,
				Type:        propType,
				Description: description,
				Default:     defaultValue,
			}
			rootEntry.Entries = append(rootEntry.Entries, &entry)
			return nil
		}
		return nil
	}
	return nil
}
