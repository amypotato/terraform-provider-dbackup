package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type templateRow struct {
	client.Ref
	IsDefault, IsSystem *bool
	Config              struct {
		Mode   string
		Simple struct{ KeepCount *int64 }
		Smart  map[string]int64
	}
	Schedule, Pattern                       string
	Channels                                []struct{ ConfigID, Events string }
	JobIDs                                  []string
	Patterns, Groups, ExcludedGroupPatterns []string
}

func templateLookups() []func() datasource.DataSource {
	names := func(desc string) schema.SetAttribute {
		return schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: desc}
	}
	var factories []func() datasource.DataSource
	for _, spec := range []struct {
		name, collection string
		attrs            map[string]schema.Attribute
	}{
		{"retention_policy", "retention", map[string]schema.Attribute{
			"is_default":   schema.BoolAttribute{Computed: true, Description: "Whether this is the tenant default retention policy."},
			"is_system":    schema.BoolAttribute{Computed: true, Description: "Whether this policy is built into DBackup."},
			"mode":         schema.StringAttribute{Computed: true, Description: "NONE, SIMPLE or SMART."},
			"keep_count":   schema.Int64Attribute{Computed: true, Description: "Number of backups kept in SIMPLE mode. Null otherwise."},
			"smart_counts": schema.MapAttribute{Computed: true, ElementType: types.Int64Type, Description: "SMART retention limits by tier (hourly through yearly). Zero disables a tier. Null for other modes."}}},
		{"naming_template", "naming", map[string]schema.Attribute{"pattern": schema.StringAttribute{Computed: true, Description: "Backup file name pattern."}}},
		{"schedule_preset", "schedules", map[string]schema.Attribute{"schedule": schema.StringAttribute{Computed: true, Description: "Cron expression in the scheduler time zone."}}},
		{"notification_template", "notifications", map[string]schema.Attribute{
			"is_default":        schema.BoolAttribute{Computed: true, Description: "Whether this is the tenant default notification template. Null if unreported."},
			"is_system":         schema.BoolAttribute{Computed: true, Description: "Whether DBackup supplies this template. Null if unreported."},
			"job_ids":           names("Jobs explicitly linked to this template, including paused jobs. Empty when there are no links. Requires only templates:read."),
			"channel_ids":       names("Bound notification channel IDs."),
			"events_by_channel": schema.MapAttribute{Computed: true, ElementType: types.SetType{ElemType: types.StringType}, Description: "Event filters keyed by channel ID, e.g. FAILED and PARTIAL. No channel settings."}}},
		{"exclude_pattern_preset", "excludes", map[string]schema.Attribute{
			"patterns": names("Explicit exclusion patterns."), "groups": names("Selected pattern groups."), "excluded_group_patterns": names("Opt-outs from selected groups.")}},
	} {
		list := func(ctx context.Context, c *client.Client) ([]templateRow, error) {
			r, err := client.Decode[client.Envelope[map[string]json.RawMessage]](c.Extra(ctx, "templates"))
			if err != nil {
				return nil, err
			}
			var rows []templateRow
			if json.Unmarshal(r.Data[spec.collection], &rows) != nil || rows == nil {
				return nil, fmt.Errorf("missing or invalid template collection %s", spec.collection)
			}
			return rows, nil
		}
		factories = append(factories, detailLookup(spec.name, spec.attrs, list, func(r templateRow) client.Ref { return r.Ref }, func(ctx context.Context, r templateRow) (lookupFields, error) { return r.fields(ctx, spec.collection) }))
	}
	return factories
}

func (r templateRow) fields(ctx context.Context, collection string) (lookupFields, error) {
	switch collection {
	case "retention":
		return r.retention(ctx)
	case "notifications":
		return r.notifications()
	case "naming":
		if r.Pattern != "" {
			return lookupFields{"pattern": str(r.Pattern)}, nil
		}
	case "schedules":
		if r.Schedule != "" {
			return lookupFields{"schedule": str(r.Schedule)}, nil
		}
	case "excludes":
		fields := lookupFields{}
		for name, items := range map[string][]string{"patterns": r.Patterns, "groups": r.Groups, "excluded_group_patterns": r.ExcludedGroupPatterns} {
			if items == nil {
				return nil, errors.New("missing exclusion settings")
			}
			set, err := observedStrings(items)
			if err != nil {
				return nil, err
			}
			fields[name] = set
		}
		return fields, nil
	}
	return nil, errors.New("incomplete template settings")
}

func (r templateRow) retention(ctx context.Context) (lookupFields, error) {
	cfg := r.Config
	fields := lookupFields{
		"is_default": types.BoolPointerValue(r.IsDefault),
		"is_system":  types.BoolPointerValue(r.IsSystem),
		"mode":       str(cfg.Mode), "keep_count": types.Int64Null(), "smart_counts": types.MapNull(types.Int64Type),
	}
	switch cfg.Mode {
	case "NONE":
	case "SIMPLE":
		if cfg.Simple.KeepCount == nil || *cfg.Simple.KeepCount < 1 {
			return nil, errors.New("invalid SIMPLE retention count")
		}
		fields["keep_count"] = types.Int64PointerValue(cfg.Simple.KeepCount)
	case "SMART":
		counts := map[string]int64{}
		for _, tier := range []string{"hourly", "daily", "weekly", "monthly", "yearly"} {
			value, ok := cfg.Smart[tier]
			if value < 0 || (!ok && tier != "hourly") {
				return nil, errors.New("invalid SMART retention counts")
			}
			counts[tier] = value
		}
		m, d := types.MapValueFrom(ctx, types.Int64Type, counts)
		if d.HasError() {
			return nil, errors.New("cannot map retention counts")
		}
		fields["smart_counts"] = m
	default:
		return nil, errors.New("unsupported retention mode")
	}
	return fields, nil
}

func (r templateRow) notifications() (lookupFields, error) {
	if r.Channels == nil {
		return nil, errors.New("missing notification channels")
	}
	if r.JobIDs == nil {
		return nil, errors.New("missing notification template job associations")
	}
	for _, id := range r.JobIDs {
		if !client.ValidID(id) {
			return nil, errors.New("invalid job ID in notification template")
		}
	}
	jobs, err := observedStrings(r.JobIDs)
	if err != nil {
		return nil, err
	}
	var ids []string
	events := map[string]attr.Value{}
	for _, ch := range r.Channels {
		if !client.ValidID(ch.ConfigID) {
			return nil, errors.New("invalid channel ID")
		}
		ids = append(ids, ch.ConfigID)
		filters, err := observedStrings(strings.Split(ch.Events, "|"))
		if err != nil {
			return nil, err
		}
		events[ch.ConfigID] = filters
	}
	channels, err := observedStrings(ids)
	if err != nil {
		return nil, err
	}
	m, d := types.MapValue(types.SetType{ElemType: types.StringType}, events)
	if d.HasError() {
		return nil, errors.New("cannot map channel events")
	}
	return lookupFields{
		"channel_ids": channels, "events_by_channel": m, "job_ids": jobs,
		"is_default": types.BoolPointerValue(r.IsDefault), "is_system": types.BoolPointerValue(r.IsSystem),
	}, nil
}
