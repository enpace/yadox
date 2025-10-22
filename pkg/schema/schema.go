package schema

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	jsonschema "github.com/swaggest/jsonschema-go"
)

type Schema struct {
	InputFile string
	Schema    *jsonschema.Schema
}

func NewSchema(inputFile string) *Schema {
	return &Schema{
		InputFile: inputFile,
	}
}

func (s *Schema) Load() error {
	data, err := os.ReadFile(s.InputFile)
	if err != nil {
		return err
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		return err
	}
	if err := s.ResolveRefs(&schema, nil); err != nil {
		return err
	}
	s.Schema = &schema
	return nil
}

func (s *Schema) ResolveRefs(schema *jsonschema.Schema, parentSchema *jsonschema.Schema) error {
	if schema.ID == nil {
		if parentSchema == nil {
			schema.ID = &s.InputFile
		} else {

			// Create a hash from all values of schema
			values, err := json.Marshal(schema)
			if err == nil {
				// Create a SHA256 hash of the schema values
				importedHash := sha256.Sum256(values)
				hash := fmt.Sprintf("%x", importedHash)
				schema.ID = &hash
			}
		}
	}
	if schema.Properties != nil {
		for key, prop := range schema.Properties {
			if prop.TypeObject != nil {
				fmt.Printf("Loading refs for key: %s\n", key)
				if err := s.LoadRefs(prop.TypeObject, schema); err != nil {
					return err
				}
			}
		}
	}
	if schema.Items != nil {
		if err := s.LoadRefs(schema.Items.SchemaOrBool.TypeObject, parentSchema); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) LoadRefs(schema *jsonschema.Schema, parentSchema *jsonschema.Schema) error {
	if schema.Ref != nil {
		refPath := *schema.Ref
		if refPath[0] == '#' {
			if parentSchema == nil {
				return fmt.Errorf("cannot resolve internal ref %s without parent schema", refPath)
			}
			found := false
			for key, def := range parentSchema.Definitions {
				fmt.Printf("Checking definition: %s, %v\n", key, def)
				if "#/definitions/"+key == refPath {
					*schema = *def.TypeObject
					fmt.Printf("Resolved internal ref %s to definition %s\n", refPath, key)
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("internal ref %s not found in parent schema definitions", refPath)
			}
		} else {
			path := fmt.Sprintf("%s/%s", filepath.Dir(*parentSchema.ID), refPath)
			fmt.Printf("Loading ref: %s\n", path)
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(data, schema); err != nil {
				return err
			}
			schema.ID = &path
		}
		fmt.Printf("Loaded ref schema: %v\n", schema)
	}
	if err := s.ResolveRefs(schema, parentSchema); err != nil {
		return err
	}
	return nil
}
