package schema

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/rs/zerolog"
	jsonschema "github.com/swaggest/jsonschema-go"
)

type Schema struct {
	InputFile string
	Schema    *jsonschema.Schema
	Logger    *zerolog.Logger
}

func NewSchema(inputFile string) *Schema {
	output := zerolog.ConsoleWriter{
		Out:          os.Stderr,
		PartsExclude: []string{"time"},
	}
	logger := zerolog.New(output).With().Str("component", "schema").Logger()
	return &Schema{
		InputFile: inputFile,
		Logger:    &logger,
	}
}

func (s *Schema) Load() error {
	s.Logger.Info().Str("file", s.InputFile).Msg("Loading schema")
	data, err := os.ReadFile(s.InputFile)
	if err != nil {
		return err
	}
	var schema jsonschema.Schema
	if err := json.Unmarshal(data, &schema); err != nil {
		return err
	}
	if err := s.ResolveRefs(&schema, nil, &schema); err != nil {
		return err
	}
	s.Schema = &schema
	s.Logger.Info().Msg("Schema loaded successfully")
	return nil
}

func (s *Schema) ResolveRefs(schema *jsonschema.Schema, parentSchema *jsonschema.Schema, rootSchema *jsonschema.Schema) error {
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
				s.Logger.Debug().Str("key", key).Msg("Loading refs for property")
				if err := s.LoadRefs(prop.TypeObject, schema, rootSchema); err != nil {
					return err
				}
			}
		}
	}
	if schema.Items != nil {
		if err := s.LoadRefs(schema.Items.SchemaOrBool.TypeObject, parentSchema, rootSchema); err != nil {
			return err
		}
	}
	return nil
}

func (s *Schema) LoadRefs(schema *jsonschema.Schema, parentSchema *jsonschema.Schema, rootSchema *jsonschema.Schema) error {
	if schema.Ref != nil {
		refPath := *schema.Ref
		if refPath[0] == '#' {
			if parentSchema == nil {
				return fmt.Errorf("cannot resolve internal ref %s without parent schema", refPath)
			}
			parentRefPath := *parentSchema.ID
			s.Logger.Debug().Str("ref", refPath).Str("parentRef", parentRefPath).Msg("Resolving internal ref")
			found := false
			for key, def := range rootSchema.Definitions {
				s.Logger.Debug().Str("key", key).Interface("def", def).Msg("Checking definition")
				if "#/definitions/"+key == refPath {
					*schema = *def.TypeObject
					s.Logger.Debug().Str("ref", refPath).Str("definition", key).Msg("Resolved internal ref")
					found = true
					break
				}
			}
			if !found {
				return fmt.Errorf("internal ref %s not found in parent schema definitions", refPath)
			}
		} else {
			path := fmt.Sprintf("%s/%s", filepath.Dir(*parentSchema.ID), refPath)
			s.Logger.Debug().Str("path", path).Msg("Loading external ref")
			data, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(data, schema); err != nil {
				return err
			}
			schema.ID = &path
		}
		s.Logger.Debug().Interface("schema", schema).Msg("Loaded ref schema")
	}
	if err := s.ResolveRefs(schema, parentSchema, rootSchema); err != nil {
		return err
	}
	return nil
}
