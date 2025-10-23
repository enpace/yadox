package schema

import (
	"encoding/base64"
	"fmt"
	"os"
	"sort"
	"strings"
	"text/template"

	"github.com/rs/zerolog"
	jsonschema "github.com/swaggest/jsonschema-go"
)

var defaultTemplateContent = "e3sgZGVmaW5lICJEZXNjcmlwdGlvbiIgLX19Cnt7LSBpZiAuUmVxdWlyZWQgfX0qKnt7IGVuZCAtfX0Ke3stIGlmIC5SZWZlcmVuY2VkSUQgLX19Clt7eyAuRGVzY3JpcHRpb24gfX1dKCN7eyAuUmVmZXJlbmNlZElEIH19KQp7ey0gZWxzZSAtfX0Ke3sgLkRlc2NyaXB0aW9uIH19Cnt7LSBlbmQgLX19Cnt7LSBpZiAuUmVxdWlyZWQgfX0qKnt7IGVuZCAtfX0Ke3stIGVuZCB9fQoKe3sgZGVmaW5lICJEZWZhdWx0IiAtfX0Ke3stIGlmIGVxIC5EZWZhdWx0ICIiIC19fQp7ey0gZWxzZSAtfX0KYHt7IC5EZWZhdWx0IH19YAp7ey0gZW5kIC19fQp7ey0gZW5kIH19Cgp7eyBkZWZpbmUgIkV4YW1wbGVzIiAtfX0Ke3stIGlmIC5FeGFtcGxlcyAtfX0KPHVsPgp7ey0gcmFuZ2UgLkV4YW1wbGVzIC19fQo8bGk+YHt7IC4gfX1gPC9saT4Ke3stIGVuZCAtfX0KPC91bD4Ke3stIGVuZCAtfX0Ke3stIGVuZCB9fQoKe3sgZGVmaW5lICJFeHRyYSIgLX19Cnt7LSBpZiAuQW55T2YgLX19CioqQW55IE9mOioqPHVsPgp7ey0gcmFuZ2UgLkFueU9mIC19fQo8bGk+e3sgLiB9fTwvbGk+Cnt7LSBlbmQgLX19CjwvdWw+Cnt7LSBlbmQgLX19Cnt7LSBlbmQgfX0KCnt7IGRlZmluZSAiU2NoZW1hIiB9fQojIyA8YSBuYW1lPSJ7eyAuSUQgfX0iPjwvYT57eyAuVGl0bGUgfX0KClJlZmVyZW5jZWQgYnkgU2NoZW1hIElEOiA8YSBocmVmPSIje3sgLlJlZmVyZW5jZWRCeUlEIH19Ij57eyAuUmVmZXJlbmNlZEJ5SUQgfX08L2E+Cgp8IEtleSB8IFR5cGUgfCBEZXNjcmlwdGlvbiB8IERlZmF1bHQgfCBFeGFtcGxlcyB8IEV4dHJhIHwKfC0tLS0tfC0tLS0tLXwtLS0tLS0tLS0tLS0tfC0tLS0tLS0tLXwtLS0tLS0tLS0tfC0tLS0tLS18Cnt7LSByYW5nZSAuRW50cmllcyB9fQp8IGB7eyAuS2V5IH19YCB8IGB7eyAuVHlwZSB9fWAgfCB7eyB0ZW1wbGF0ZSAiRGVzY3JpcHRpb24iIC4gfX0gfCB7eyB0ZW1wbGF0ZSAiRGVmYXVsdCIgLiB9fSB8IHt7IHRlbXBsYXRlICJFeGFtcGxlcyIgLiB9fSB8IHt7IHRlbXBsYXRlICJFeHRyYSIgLiB9fSB8Cgp7ey0gZW5kIH19Cnt7ZW5kfX0KCnt7IHJhbmdlIC4gfX0Ke3sgdGVtcGxhdGUgIlNjaGVtYSIgLiB9fQp7eyBlbmQgfX0="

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
	Logger  *zerolog.Logger
}

func NewDocSchema(schema *Schema, depth int) *DocSchema {
	output := zerolog.ConsoleWriter{
		Out:          os.Stderr,
		PartsExclude: []string{"time"},
	}
	logger := zerolog.New(output).With().Str("component", "docschema").Logger()

	return &DocSchema{
		Schema:  schema,
		Entries: []*DocSchemaRootEntry{},
		Depth:   depth,
		Logger:  &logger,
	}
}

func (ds *DocSchema) Generate() error {
	ds.Logger.Info().Msg("Generating documentation schema")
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
	ds.Logger.Info().Msg("Documentation schema generated successfully")
	return nil
}

func LoadTemplate(templateFile string) (*template.Template, error) {
	if templateFile == "" {
		decoded, err := base64.StdEncoding.DecodeString(defaultTemplateContent)
		if err != nil {
			return nil, err
		}
		return template.New("default").Parse(string(decoded))
	}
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
	ds.Logger.Info().Str("output", output).Str("template", templateFile).Msg("Rendering documentation")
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
	ds.Logger.Info().Msg("Documentation rendered successfully")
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
	ds.Logger.Debug().
		Str("path", path).
		Str("propType", propType).
		Msg("Processing property")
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
				ds.Logger.Debug().
					Str("path", path).
					Interface("items", items).
					Msg("Processing array items")
				if items.SchemaOrBool != nil && items.SchemaOrBool.TypeObject != nil {
					properties = schema.TypeObject.Items.SchemaOrBool.TypeObject.Properties
					if len(properties) > 0 {
						ds.Logger.Debug().
							Str("path", path).
							Interface("properties", properties).
							Msg("Found array item properties")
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
