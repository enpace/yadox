package schema

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"text/template"

	jsonschema "github.com/swaggest/jsonschema-go"
)

type DocSchemaRootEntry struct {
	Title          string           `json:"title"`
	Entries        []DocSchemaEntry `json:"entries"`
	ID             string           `json:"id,omitempty"`
	ReferencedByID string           `json:"referenced_by_id"`
}

func (dre *DocSchemaRootEntry) SortEntries() {
	sort.Slice(dre.Entries, func(i, j int) bool {
		return dre.Entries[i].Key < dre.Entries[j].Key
	})
}

type DocSchemaEntry struct {
	Key          string   `json:"key"`
	Type         string   `json:"type"`
	Description  string   `json:"description"`
	Default      string   `json:"default"`
	Required     bool     `json:"required"`
	ReferencedID string   `json:"referenced_id"`
	Examples     []string `json:"examples"`
	AnyOf        []any    `json:"any_of,omitempty"`
}

type DocSchema struct {
	Schema  *Schema
	Entries []*DocSchemaRootEntry
	Depth   int
}

func NewDocSchema(schema *Schema, depth int) *DocSchema {
	return &DocSchema{
		Schema:  schema,
		Entries: []*DocSchemaRootEntry{},
		Depth:   depth,
	}
}

func (ds *DocSchema) Generate() error {
	title := "unknown"
	if ds.Schema.Schema.Title != nil {
		title = *ds.Schema.Schema.Title
	}
	rootEntry := DocSchemaRootEntry{
		Title:   title,
		Entries: []DocSchemaEntry{},
		ID:      *ds.Schema.Schema.ID,
	}
	ds.Entries = append(ds.Entries, &rootEntry)
	ds.processProperty("", &jsonschema.SchemaOrBool{TypeObject: ds.Schema.Schema}, "", nil, &rootEntry)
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
	entries := make([]DocSchemaRootEntry, len(ds.Entries))
	for i, entryPtr := range ds.Entries {
		if entryPtr != nil {
			entries[i] = *entryPtr
			entries[i].SortEntries()
		}
	}
	err = tmpl.Execute(f, entries)
	if err != nil {
		return err
	}
	return nil
}

func (ds *DocSchema) ResetSchema(path string, schema *jsonschema.SchemaOrBool, rootEntry *DocSchemaRootEntry, objectType string) (*DocSchemaRootEntry, error) {
	title := path
	id := "unknown"
	if schema.TypeObject != nil {
		if schema.TypeObject.Title != nil {
			title = *schema.TypeObject.Title
		} else {
			if schema.TypeObject.Description != nil {
				title = *schema.TypeObject.Description
			}
		}
		if schema.TypeObject.ID != nil {
			id = *schema.TypeObject.ID
		}
	}
	newRootEntry := DocSchemaRootEntry{
		Title:          title,
		Entries:        []DocSchemaEntry{},
		ID:             id,
		ReferencedByID: *ds.Schema.Schema.ID,
	}
	cleanPath := path
	if strings.HasSuffix(path, "[]") {
		cleanPath = strings.TrimSuffix(path, "[]")
	}
	rootEntry.Entries = append(rootEntry.Entries, DocSchemaEntry{
		Key:          cleanPath,
		Type:         objectType,
		Description:  title,
		ReferencedID: id,
	})
	ds.Entries = append(ds.Entries, &newRootEntry)
	rootEntry = &newRootEntry
	return &newRootEntry, nil
}

func (ds *DocSchema) getEntry(key string, schema *jsonschema.SchemaOrBool, path string, parentSchema *jsonschema.SchemaOrBool) (DocSchemaEntry, error) {
	objectType := "unknown"
	if schema.TypeObject.Type != nil && schema.TypeObject.Type.SimpleTypes != nil {
		objectType = fmt.Sprintf("%s", *schema.TypeObject.Type.SimpleTypes)
	}
	arrayType := "unknown"
	if schema.TypeObject.Items != nil && schema.TypeObject.Items.SchemaOrBool != nil && schema.TypeObject.Items.SchemaOrBool.TypeObject != nil {
		arrayType = fmt.Sprintf("%s", *schema.TypeObject.Items.SchemaOrBool.TypeObject.Type.SimpleTypes)
	}
	propType := "unknown"
	if schema.TypeObject.Type != nil && schema.TypeObject.Type.SimpleTypes != nil {
		propType = fmt.Sprintf("%s", *schema.TypeObject.Type.SimpleTypes)
	}
	if objectType == "array" {
		propType = arrayType + "[]"
	}
	anyOf := []any{}
	if schema.TypeObject.AnyOf != nil {
		for _, anyOfSchema := range schema.TypeObject.AnyOf {
			anyOf = append(anyOf, fmt.Sprintf("%v", *anyOfSchema.TypeObject.Const))
		}
	}
	fmt.Printf("Processing property: %s - %s\n", path, propType)
	description := ""
	if schema.TypeObject.Description != nil {
		description = *schema.TypeObject.Description
	}
	defaultValue := ""
	if schema.TypeObject.Default != nil {
		defaultValue = fmt.Sprintf("%v", *schema.TypeObject.Default)
	}
	examples := []string{}
	if schema.TypeObject.Examples != nil {
		examples = make([]string, len(schema.TypeObject.Examples))
		for i, example := range schema.TypeObject.Examples {
			examples[i] = fmt.Sprintf("%v", example)
		}
	}
	required := false
	if parentSchema != nil && parentSchema.TypeObject != nil && parentSchema.TypeObject.Properties != nil {
		for _, reqKey := range parentSchema.TypeObject.Required {
			if reqKey == key {
				required = true
				break
			}
		}
	}
	cleanPath := path
	if strings.HasSuffix(path, "[]") {
		cleanPath = strings.TrimSuffix(path, "[]")
	}
	entry := DocSchemaEntry{
		Key:          cleanPath,
		Type:         propType,
		Description:  description,
		Default:      defaultValue,
		Required:     required,
		ReferencedID: "",
		Examples:     examples,
		AnyOf:        anyOf,
	}
	return entry, nil
}

func (ds *DocSchema) processProperty(
	key string,
	schema *jsonschema.SchemaOrBool,
	parentPath string,
	parentSchema *jsonschema.SchemaOrBool,
	rootEntry *DocSchemaRootEntry) error {
	hasProperties := false
	objectType := "unknown"
	if schema.TypeObject != nil {
		properties := schema.TypeObject.Properties
		if len(schema.TypeObject.Properties) > 0 {
			hasProperties = true
		}
		if schema.TypeObject.Type != nil && schema.TypeObject.Type.SimpleTypes != nil {
			objectType = fmt.Sprintf("%s", *schema.TypeObject.Type.SimpleTypes)
		}
		path := parentPath + "." + key
		if parentPath == "" {
			path = key
		}
		if objectType == "array" {
			path = fmt.Sprintf("%s[]", path)
			if schema.TypeObject.Items != nil {
				items := schema.TypeObject.Items
				fmt.Printf("Processing array items for path: %s, items: %v\n", path, items)
				if items.SchemaOrBool != nil && items.SchemaOrBool.TypeObject != nil {
					properties = schema.TypeObject.Items.SchemaOrBool.TypeObject.Properties
					if len(properties) > 0 {
						fmt.Printf("Found array item properties for path: %s, properties: %v\n", path, properties)
						hasProperties = true
					}
				}
			}
		}

		if strings.Count(path, ".")+1 >= ds.Depth && hasProperties {
			propType := objectType
			if objectType == "array" {
				propType = "object[]"
			}
			newRootEntry, err := ds.ResetSchema(path, schema, rootEntry, propType)
			if err != nil {
				return err
			}
			rootEntry = newRootEntry
			path = ""
		}

		propertiesFound := false
		if schema.TypeObject.Type != nil {
			for key, prop := range properties {
				propertiesFound = true
				err := ds.processProperty(key, &prop, path, schema, rootEntry)
				if err != nil {
					return err
				}
			}
		}
		if !propertiesFound {
			entry, err := ds.getEntry(key, schema, path, parentSchema)
			if err != nil {
				return err
			}
			rootEntry.Entries = append(rootEntry.Entries, entry)
			return nil
		}
		return nil
	}
	return nil
}
