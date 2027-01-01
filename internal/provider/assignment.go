package provider

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf16"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type assignmentState struct {
	ID       types.String `tfsdk:"id"`
	Source   types.String `tfsdk:"source_id"`
	Database types.String `tfsdk:"database"`
	Tenant   types.String `tfsdk:"tenant_id"`
}

func checkDatabase(name string) error {
	if name == "" || strings.TrimSpace(name) != name || len(utf16.Encode([]rune(name))) > 200 || strings.ContainsAny(name, "\x00\r\n") {
		return errors.New("expected a database name of 1–200 characters without leading or trailing whitespace or line breaks")
	}
	return nil
}

func assignment() resource.Resource {
	return &managed[assignmentState]{
		name: "database_assignment", description: "Manually assign one database to a customer tenant. Destroy takes the database back for future backups.",
		attrs: attributes{
			"source_id": idAttr("Shared database source. Changes replace the assignment.", true, true),
			"database":  textAttr("Exact database name. Changes replace the assignment.", true, true),
			"tenant_id": idAttr("Customer tenant receiving future backups.", true, false),
		},
		validateID: func(id string) error {
			source, name, _ := strings.Cut(id, "/")
			if !client.ValidID(source) {
				return errors.New("expected source_id/database")
			}
			return checkDatabase(name)
		},
		validate: func(_ context.Context, s *assignmentState) error {
			if known(s.Database) {
				return checkDatabase(s.Database.ValueString())
			}
			return nil
		},
		save: func(ctx context.Context, c *client.Client, p, old, _ *assignmentState) (string, error) {
			id := p.Source.ValueString() + "/" + p.Database.ValueString()
			return id, changeAssignment(ctx, c, id, old, p.Tenant.ValueString())
		},
		read: func(ctx context.Context, c *client.Client, s *assignmentState) error {
			src, name, _ := strings.Cut(s.ID.ValueString(), "/")
			tenant, err := assignmentOwner(ctx, c, src, name, false)
			if err != nil {
				return err
			}
			if tenant == "" {
				return client.ErrAbsent
			}
			s.Source, s.Database, s.Tenant = str(src), str(name), str(tenant)
			return nil
		},
		remove: func(ctx context.Context, c *client.Client, s *assignmentState) error {
			return changeAssignment(ctx, c, s.ID.ValueString(), s, "")
		},
	}
}

// The API returns historical rows as well as a null-tenant take-back.
// Only an active manual assignment belongs to this resource.
func assignmentOwner(ctx context.Context, c *client.Client, src, name string, creating bool) (string, error) {
	type view struct {
		Assignments []struct {
			DatabaseName         string
			ValidUntil, TenantID json.RawMessage
		}
		Databases []struct {
			Name  string
			Owner json.RawMessage
		}
		Rules []struct{ ValidUntil json.RawMessage }
	}
	r, err := client.Decode[client.Envelope[view]](c.GetDatabaseAssignments(ctx, src))
	if err != nil {
		return "", err
	}
	malformed := errors.New("incomplete or ambiguous database assignment response")
	if r.Data.Assignments == nil {
		return "", malformed
	}
	var tenant string
	active := false
	for _, row := range r.Data.Assignments {
		if row.DatabaseName == "" || len(row.ValidUntil) == 0 {
			return "", malformed
		}
		if row.DatabaseName != name || string(row.ValidUntil) != "null" {
			continue
		}
		if active {
			return "", malformed
		}
		active = true
		if string(row.TenantID) == "null" {
			continue
		}
		if json.Unmarshal(row.TenantID, &tenant) != nil || !client.ValidID(tenant) {
			return "", malformed
		}
		if tenant == "beyond-reach" {
			return "", errors.New("database owner is outside the key scope")
		}
	}
	if creating && !active {
		// Do not guess DBackup's glob semantics for an uncached database.
		if r.Data.Databases == nil || r.Data.Rules == nil {
			return "", malformed
		}
		for _, db := range r.Data.Databases {
			if db.Name == name {
				if string(db.Owner) != "null" {
					return "", errors.New("database already has an owner. Check assignment rules")
				}
				return "", nil
			}
		}
		for _, rule := range r.Data.Rules {
			if len(rule.ValidUntil) == 0 || string(rule.ValidUntil) == "null" {
				return "", errors.New("cannot exclude rule ownership. Refresh the source database list in DBackup before assigning")
			}
		}
	}
	return tenant, nil
}

func changeAssignment(ctx context.Context, c *client.Client, id string, old *assignmentState, next string) error {
	src, name, _ := strings.Cut(id, "/")
	current, err := assignmentOwner(ctx, c, src, name, old == nil)
	if err != nil {
		return err
	}
	if current == "" && next == "" {
		return nil
	}
	if old == nil && current != "" {
		return errors.New("manual assignment already exists. Import it before editing")
	}
	if old != nil && (old.ID.ValueString() != id || current != old.Tenant.ValueString()) {
		return errors.New("database ownership changed. Refresh and review the plan before applying")
	}
	payload := body{"assignments": []body{{"database": name, "tenantId": strPtr(str(next))}}}
	result, err := client.Decode[client.Envelope[struct{ Changed int }]](c.AssignDatabasesWithBody(ctx, src, client.JSON, payload.Reader()))
	if err != nil {
		return err
	}
	if result.Data.Changed != 1 {
		return errors.New("DBackup did not confirm one assignment change. Refresh and check ownership")
	}
	return nil
}
