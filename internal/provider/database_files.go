package provider

import (
	"context"
	"errors"
	"maps"
	"path"
	"slices"
	"strings"
	"unicode/utf16"

	"github.com/hashicorp/terraform-plugin-framework-validators/mapvalidator"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type sourceState struct {
	adapterState
	Files types.Map `tfsdk:"database_files"`
}

type databaseFile struct {
	Name string `json:"name"`
	Path string `json:"path"`
}

func fileAdapter(adapter string) bool { return adapter == "sqlite" || adapter == "firebird" }

// Only database sources have named files. Reuse the connection lifecycle
// without adding source-specific state to storage or notification adapters.
func (a connectionKind) sourceResource(base *managed[adapterState]) resource.Resource {
	base.attrs["database_files"] = schema.MapAttribute{
		Optional: true, ElementType: types.StringType, Validators: []validator.Map{mapvalidator.SizeAtLeast(1)},
		Description: "Database names mapped to file paths for SQLite over SSH (DBackup 5.2.0) or Firebird. Use the names in job databases. For a single SQLite file, config.path remains supported instead.",
	}
	return &managed[sourceState]{
		name: base.name, description: base.description, attrs: base.attrs,
		validate: func(ctx context.Context, s *sourceState) error {
			if err := validateAdapter(ctx, &s.adapterState); err != nil {
				return err
			}
			_, err := s.databaseFiles()
			return err
		},
		save: func(ctx context.Context, c *client.Client, p, old, cfg *sourceState) (string, error) {
			files, err := p.databaseFiles()
			if err != nil {
				return "", err
			}
			var prev *adapterState
			if old != nil {
				prev = &old.adapterState
			}
			return a.saveConnection(ctx, c, &p.adapterState, prev, &cfg.adapterState, files, old == nil || !p.Files.Equal(old.Files))
		},
		read: func(ctx context.Context, c *client.Client, s *sourceState) error {
			return a.readConnection(ctx, c, &s.adapterState, &s.Files)
		},
		remove: func(ctx context.Context, c *client.Client, s *sourceState) error {
			return base.remove(ctx, c, &s.adapterState)
		},
	}
}

func (s *sourceState) databaseFiles() ([]databaseFile, error) {
	if !known(s.Adapter) || s.Files.IsUnknown() || s.Config.IsUnknown() {
		return nil, nil
	}
	adapter := s.Adapter.ValueString()
	if !fileAdapter(adapter) {
		if !s.Files.IsNull() {
			return nil, errors.New("database_files requires SQLite or Firebird")
		}
		return nil, nil
	}
	if s.Config.Elements()["databases"] != nil {
		return nil, errors.New("use database_files for named database paths")
	}
	single := s.Config.Elements()["path"]
	if s.Files.IsNull() {
		if adapter == "sqlite" && single != nil && (single.IsUnknown() || strings.TrimSpace(single.(types.String).ValueString()) != "") {
			return nil, nil
		}
		return nil, errors.New("configure database_files or, for a single SQLite file, config.path")
	}
	if single != nil {
		return nil, errors.New("choose only one of database_files and config.path")
	}
	fields := s.Files.Elements()
	files := make([]databaseFile, 0, len(fields))
	for _, name := range slices.Sorted(maps.Keys(fields)) {
		value := fields[name]
		if value.IsUnknown() {
			continue
		}
		files = append(files, databaseFile{Name: name, Path: value.(types.String).ValueString()})
	}
	return files, validateDatabaseFiles(adapter, files)
}

func validateDatabaseFiles(adapter string, files []databaseFile) error {
	paths := make(map[string]bool, len(files))
	for _, f := range files {
		if f.Name == "" || f.Name != strings.TrimSpace(f.Name) || strings.HasPrefix(f.Name, "-") ||
			strings.ContainsFunc(f.Name, func(r rune) bool { return r < 32 || r == 127 }) ||
			(adapter == "sqlite" && len(utf16.Encode([]rune(f.Name))) > 200) {
			return errors.New("invalid database file name")
		}
		if strings.TrimSpace(f.Path) == "" || strings.ContainsAny(f.Path, "\x00\r\n") || strings.Contains(f.Path, "://") {
			return errors.New("database_files requires nonempty file paths")
		}
		// SQLite resolves paths on the server, independently of the CLI platform.
		key := path.Clean(f.Path)
		if adapter == "sqlite" && paths[key] {
			return errors.New("multiple SQLite names refer to the same file")
		}
		paths[key] = true
	}
	return nil
}

func readDatabaseFiles(ctx context.Context, adapter string, fields map[string]any) (types.Map, error) {
	null := types.MapNull(types.StringType)
	if fields["databases"] == nil {
		return null, nil
	}
	rows, ok := fields["databases"].([]any)
	if !ok {
		return null, errors.New("invalid database file list")
	}
	if len(rows) == 0 {
		return null, nil
	}
	if fields["path"] != nil {
		return null, errors.New("ambiguous database file configuration")
	}
	files := make([]databaseFile, 0, len(rows))
	values := make(map[string]string, len(rows))
	for _, row := range rows {
		obj, _ := row.(map[string]any)
		name, _ := obj["name"].(string)
		file, _ := obj["path"].(string)
		if _, ok := values[name]; ok {
			return null, errors.New("duplicate database file name")
		}
		values[name] = file
		files = append(files, databaseFile{Name: name, Path: file})
	}
	if err := validateDatabaseFiles(adapter, files); err != nil {
		return null, err
	}
	result, d := types.MapValueFrom(ctx, types.StringType, values)
	if d.HasError() {
		return null, errors.New("cannot map database files")
	}
	return result, nil
}
