package provider

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
	"terraform-provider-dbackup/internal/client/api"
)

type liveDatabasesState struct {
	Source types.String `tfsdk:"source_id"`
	Names  types.Set    `tfsdk:"database_names"`
}

func liveDatabases() datasource.DataSource {
	return &observation[liveDatabasesState]{name: "live_databases", load: readLiveDatabases, schema: schema.Schema{
		Description: "Ask DBackup to connect to the saved database source during refresh and list names. Requires sources:view. This audited read may open a remote connection. An unsupported adapter may return an empty set.",
		Attributes: map[string]schema.Attribute{
			"source_id":      statusID("Saved database source ID."),
			"database_names": schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Names reported by the live adapter."},
		}}}
}

// Unlike optional job selections, observed empty collections must stay empty.
func observedStrings(items []string) (types.Set, error) {
	values := make([]attr.Value, 0, len(items))
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if seen[item] {
			return types.Set{}, errors.New("duplicate entry in DBackup collection")
		}
		seen[item] = true
		if strings.TrimSpace(item) == "" {
			return types.Set{}, errors.New("empty entry in DBackup collection")
		}
		values = append(values, types.StringValue(item))
	}
	set, d := types.SetValue(types.StringType, values)
	if d.HasError() {
		return types.Set{}, errors.New("invalid or duplicate entries in DBackup collection")
	}
	return set, nil
}

func readLiveDatabases(ctx context.Context, c *client.Client, s *liveDatabasesState) error {
	r, err := client.Decode[struct{ Databases []string }](c.ListAdapterDatabases(ctx, s.Source.ValueString()))
	if err != nil {
		return err
	}
	if r.Databases == nil {
		return errors.New("missing database list")
	}
	s.Names, err = observedStrings(r.Databases)
	return err
}

type catalogState struct {
	Source    types.String `tfsdk:"source_id"`
	Names     types.Set    `tfsdk:"database_names"`
	Uncovered types.Set    `tfsdk:"uncovered_database_names"`
	Coverage  types.Bool   `tfsdk:"coverage_available"`
	ReadAt    types.String `tfsdk:"last_read_at"`
	Failed    types.Bool   `tfsdk:"last_read_failed"`
	Rows      types.List   `tfsdk:"databases"`
}
type databaseState struct {
	Name   types.String `tfsdk:"name"`
	Kind   types.String `tfsdk:"kind"`
	Size   types.Int64  `tfsdk:"size_bytes"`
	Tables types.Int64  `tfsdk:"table_count"`
	Jobs   types.Set    `tfsdk:"job_ids"`
	Last   types.String `tfsdk:"last_backup_at"`
}

func databaseRows() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{Computed: true, Description: "Cached inventory ordered by name. Redis and Valkey appear as whole instances.", NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
		"name":           schema.StringAttribute{Computed: true, Description: "Database or instance name."},
		"kind":           schema.StringAttribute{Computed: true, Description: "database or instance."},
		"size_bytes":     schema.Int64Attribute{Computed: true, Description: "Reported size when known."},
		"table_count":    schema.Int64Attribute{Computed: true, Description: "Reported table count when known."},
		"job_ids":        schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Enabled covering job IDs, null without coverage access."},
		"last_backup_at": schema.StringAttribute{Computed: true, Description: "Most recent retained backup reported by DBackup, if visible."},
	}}}
}
func databaseCatalog() datasource.DataSource {
	return &observation[catalogState]{name: "database_catalog", load: readCatalog, schema: schema.Schema{
		Description: "Read cached database inventory for one source without contacting the database. Requires sources:view. For coverage assertions grant jobs:read and check coverage_available, last_read_at and last_read_failed before interpreting empty sets.",
		Attributes: map[string]schema.Attribute{
			"source_id":                statusID("Saved database source ID."),
			"database_names":           schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Names in the cached inventory."},
			"coverage_available":       schema.BoolAttribute{Computed: true, Description: "Whether the key can see job coverage."},
			"uncovered_database_names": schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "Names without an enabled job. Null when job coverage is unavailable."},
			"last_read_at":             schema.StringAttribute{Computed: true, Description: "Last complete inventory read, null if never read."},
			"last_read_failed":         schema.BoolAttribute{Computed: true, Description: "Whether the last attempt to refresh inventory failed."},
			"databases":                databaseRows(),
		}}}
}

type catalogServer struct{ ID, ReadAt, ReadError string }
type catalogRow struct {
	ServerID, Name, Kind    string
	SizeInBytes, TableCount *int64
	JobIDs                  []string
	LastBackup              *struct{ At string }
}
type catalogPage struct {
	Total      *int
	Coverage   *bool
	ServerList []catalogServer
	Rows       []catalogRow
}

func readCatalog(ctx context.Context, c *client.Client, s *catalogState) error {
	id := s.Source.ValueString()
	servers := []string{id}
	size, sort := 1000, api.ListDatabasePageParamsSortDatabase
	var rows []catalogRow
	var server catalogServer
	var total int
	var coverage bool
	for page := 1; ; page++ {
		params := &api.ListDatabasePageParams{Page: &page, PageSize: &size, Server: &servers, Sort: &sort}
		r, err := client.Decode[client.Envelope[catalogPage]](c.ListDatabasePage(ctx, params))
		if err != nil {
			return err
		}
		p := r.Data
		if p.Rows == nil || p.Total == nil || p.Coverage == nil || *p.Total < 0 {
			return errors.New("incomplete database catalog")
		}
		// Unlike servers, serverList includes sources with no cached databases.
		index := slices.IndexFunc(p.ServerList, func(v catalogServer) bool { return v.ID == id })
		if index < 0 {
			return errors.New("database source is missing or not visible to this key")
		}
		if page == 1 {
			server, total, coverage = p.ServerList[index], *p.Total, *p.Coverage
		}
		if server != p.ServerList[index] || total != *p.Total || coverage != *p.Coverage || len(rows)+len(p.Rows) > total {
			return errors.New("database catalog changed during pagination. Refresh again")
		}
		rows = append(rows, p.Rows...)
		if len(rows) == total {
			break
		}
		if len(p.Rows) == 0 {
			return errors.New("incomplete database catalog page")
		}
	}
	if server.ReadAt != "" {
		if _, err := time.Parse(time.RFC3339, server.ReadAt); err != nil {
			return errors.New("invalid catalog timestamp")
		}
	}
	s.ReadAt, s.Failed, s.Coverage = str(server.ReadAt), types.BoolValue(server.ReadError != ""), types.BoolValue(coverage)
	slices.SortFunc(rows, func(a, b catalogRow) int { return strings.Compare(a.Name, b.Name) })
	entries := make([]databaseState, 0, len(rows))
	var names, uncovered []string
	for i, row := range rows {
		if row.ServerID != id || (row.Kind != "database" && row.Kind != "instance") || i > 0 && row.Name == rows[i-1].Name {
			return errors.New("invalid or duplicate database catalog row")
		}
		entry := databaseState{Name: str(row.Name), Kind: str(row.Kind), Size: types.Int64PointerValue(row.SizeInBytes), Tables: types.Int64PointerValue(row.TableCount), Jobs: types.SetNull(types.StringType), Last: types.StringNull()}
		if coverage {
			if row.JobIDs == nil {
				return errors.New("missing job coverage")
			}
			for _, job := range row.JobIDs {
				if !client.ValidID(job) {
					return errors.New("invalid catalog job ID")
				}
			}
			jobs, err := observedStrings(row.JobIDs)
			if err != nil {
				return err
			}
			entry.Jobs = jobs
			if len(row.JobIDs) == 0 {
				uncovered = append(uncovered, row.Name)
			}
			if row.LastBackup != nil {
				entry.Last = str(row.LastBackup.At)
			}
		}
		names = append(names, row.Name)
		entries = append(entries, entry)
	}
	var err error
	s.Names, err = observedStrings(names)
	if err != nil {
		return err
	}
	s.Uncovered = types.SetNull(types.StringType)
	if coverage {
		s.Uncovered, err = observedStrings(uncovered)
		if err != nil {
			return err
		}
	}
	list, d := types.ListValueFrom(ctx, databaseRows().GetType().(types.ListType).ElemType, entries)
	if d.HasError() {
		return errors.New("cannot map database inventory")
	}
	s.Rows = list
	return nil
}
