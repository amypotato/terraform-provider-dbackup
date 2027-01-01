package provider

import (
	"context"
	"encoding/json"
	"errors"
	"regexp"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework-validators/int64validator"
	"github.com/hashicorp/terraform-plugin-framework-validators/listvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/setvalidator"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/robfig/cron/v3"

	"terraform-provider-dbackup/internal/client"
)

type jobState struct {
	Mode         types.String `tfsdk:"backup_mode"`
	Every        types.Int64  `tfsdk:"full_every_days"`
	Hash         types.Bool   `tfsdk:"verify_by_hash"`
	Skip         types.Bool   `tfsdk:"skip_verification"`
	PG           types.String `tfsdk:"pg_compression"`
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	Enabled      types.Bool   `tfsdk:"enabled"`
	Schedule     types.String `tfsdk:"schedule"`
	Preset       types.String `tfsdk:"schedule_preset_id"`
	Naming       types.String `tfsdk:"naming_template_id"`
	Encryption   types.String `tfsdk:"encryption_profile_id"`
	Compression  types.String `tfsdk:"compression"`
	Source       types.String `tfsdk:"source_id"`
	Databases    types.Set    `tfsdk:"databases"`
	All          types.Bool   `tfsdk:"all_databases"`
	Folders      types.List   `tfsdk:"folders"`
	Destinations types.List   `tfsdk:"destinations"`
	Channels     types.Set    `tfsdk:"notification_ids"`
	Templates    types.List   `tfsdk:"notification_template_ids"`
	Events       types.String `tfsdk:"notification_events"`
}

type destinationState struct {
	Adapter types.String `tfsdk:"adapter_id"`
	Policy  types.String `tfsdk:"retention_policy_id"`
}

type folderState struct {
	Adapter types.String `tfsdk:"adapter_id"`
	Path    types.String `tfsdk:"path"`
	Exclude types.Set    `tfsdk:"exclude_patterns"`
	Stop    types.Bool   `tfsdk:"stop_containers"`
	Presets types.Set    `tfsdk:"exclude_preset_ids"`
}

func stringSet(desc string) schema.SetAttribute {
	return schema.SetAttribute{Description: desc, Optional: true, ElementType: types.StringType, Validators: []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(stringvalidator.LengthAtLeast(1))}}
}

func idSet(desc string) schema.SetAttribute {
	return schema.SetAttribute{
		Description: desc, Optional: true, ElementType: types.StringType,
		Validators: []validator.Set{setvalidator.SizeAtLeast(1), setvalidator.ValueStringsAre(idValidator{element: true})},
	}
}

func nonemptyList() []validator.List { return []validator.List{listvalidator.SizeAtLeast(1)} }
func destinations() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{Required: true, Description: "Storage destinations in upload order.", Validators: nonemptyList(), NestedObject: schema.NestedAttributeObject{Attributes: attributes{
		"adapter_id":          idAttr("Storage destination ID.", true, false),
		"retention_policy_id": idAttr("Existing retention policy.", false, false),
	}}}
}

func folders() schema.ListNestedAttribute {
	return schema.ListNestedAttribute{Optional: true, Description: "Directory sources in backup order.", Validators: nonemptyList(), NestedObject: schema.NestedAttributeObject{Attributes: attributes{
		"adapter_id":         idAttr("Directory source ID.", true, false),
		"path":               schema.StringAttribute{Required: true, Description: "Directory relative to the source."},
		"stop_containers":    flagAttr("Allow stopping containers when backing up a Docker volume.", false),
		"exclude_patterns":   stringSet("File exclusion patterns."),
		"exclude_preset_ids": idSet("Existing exclusion preset IDs."),
	}}}
}

func job() resource.Resource {
	return &managed[jobState]{name: "job", description: "A database, file or combined backup job. Starts paused by default.", attrs: attributes{
		"name":                  textAttr("Unique job name.", true, false),
		"enabled":               flagAttr("Run on schedule.", false),
		"schedule":              textAttr("Five-field cron in the scheduler time zone, also required with a preset.", true, false),
		"schedule_preset_id":    idAttr("Linked schedule preset.", false, false),
		"naming_template_id":    idAttr("File naming template.", false, false),
		"source_id":             idAttr("Database source. Optional for directory-only jobs.", false, false),
		"encryption_profile_id": idAttr("Existing vault encryption profile ID.", false, false),
		"backup_mode": schema.StringAttribute{
			Description: "FULL (default) or INCREMENTAL for jobs with folders.", Optional: true, Computed: true,
			Default: stringdefault.StaticString("FULL"), Validators: []validator.String{stringvalidator.OneOf("FULL", "INCREMENTAL")},
		},
		"full_every_days": schema.Int64Attribute{
			Description: "Start a fresh incremental chain every 1 to 365 days. Defaults to 7.", Optional: true, Computed: true,
			Default: int64default.StaticInt64(7), Validators: []validator.Int64{int64validator.Between(1, 365)},
		},
		"verify_by_hash":    flagAttr("Hash each file when checking for changes.", false),
		"skip_verification": flagAttr("Skip backup verification.", false),
		"pg_compression": schema.StringAttribute{
			Description: "PostgreSQL dump compression. NONE, GZIP:0–9, LZ4:0–9 or ZSTD:1–22. Omit for legacy compression.",
			Optional:    true, Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^(NONE|(LZ4|GZIP):[0-9]|ZSTD:([1-9]|1[0-9]|2[0-2]))$`), "expected a PostgreSQL compression setting")},
		},
		"compression":               schema.StringAttribute{Description: "Archive compression.", Optional: true, Computed: true, Default: stringdefault.StaticString("NONE"), Validators: []validator.String{stringvalidator.OneOf("NONE", "GZIP", "BROTLI")}},
		"databases":                 stringSet("Explicit database selection."),
		"all_databases":             flagAttr("Include every database, including future databases.", false),
		"destinations":              destinations(),
		"folders":                   folders(),
		"notification_ids":          idSet("Direct notification channels. Conflicts with notification templates."),
		"notification_template_ids": schema.ListAttribute{Description: "Notification template IDs in priority order.", Optional: true, ElementType: types.StringType, Validators: []validator.List{listvalidator.SizeAtLeast(1), listvalidator.UniqueValues(), listvalidator.ValueStringsAre(idValidator{element: true})}},
		"notification_events":       schema.StringAttribute{Description: "Direct channel events, e.g. FAILED or PARTIAL|FAILED.", Optional: true, Computed: true, Default: stringdefault.StaticString("ALWAYS"), Validators: []validator.String{stringvalidator.RegexMatches(regexp.MustCompile(`^(ALWAYS|SUCCESS_ONLY|FAILURE_ONLY|(SUCCESS|PARTIAL|FAILED)([|](SUCCESS|PARTIAL|FAILED))*)$`), "use ALWAYS or event names separated by |")}},
	}, validate: validateJob, save: saveJob, read: readJob, remove: func(ctx context.Context, c *client.Client, s *jobState) error {
		return client.Done(c.DeleteJob(ctx, s.ID.ValueString()))
	}}
}

func validateJob(_ context.Context, s *jobState) error {
	if s.Folders.IsNull() && s.Mode.ValueString() == "INCREMENTAL" {
		return errors.New("incremental backup mode requires folders")
	}
	if s.Source.IsNull() && known(s.PG) {
		return errors.New("pg_compression requires a PostgreSQL source")
	}
	if known(s.Databases) && len(s.Databases.Elements()) == 0 {
		return errors.New("empty databases selects everything in DBackup. Specify databases or set all_databases = true")
	}
	for _, v := range s.Databases.Elements() {
		if v.IsNull() || !v.IsUnknown() && strings.TrimSpace(v.(types.String).ValueString()) == "" {
			return errors.New("database names must not be blank")
		}
	}
	for _, v := range s.Folders.Elements() {
		if v.IsNull() {
			return errors.New("folders cannot contain null entries")
		}
	}
	if s.Source.IsNull() && s.Folders.IsNull() {
		return errors.New("set source_id or folders")
	}
	if s.Source.IsNull() && (s.All.ValueBool() || known(s.Databases)) {
		return errors.New("database selection requires source_id")
	}
	if known(s.Source) && !s.All.IsUnknown() && !s.Databases.IsUnknown() && (s.All.ValueBool() == known(s.Databases)) {
		return errors.New("choose exactly one of databases or all_databases = true")
	}
	if known(s.Channels) && known(s.Templates) {
		return errors.New("choose notification_ids or notification_template_ids. Templates override direct channels")
	}
	if known(s.Schedule) {
		fields := strings.Fields(s.Schedule.ValueString())
		if len(fields) != 5 {
			return errors.New("schedule requires five cron fields")
		}
		// DBackup also supports the last day of a month.
		if fields[2] == "L" {
			fields[2] = "28"
		}
		if _, e := cron.ParseStandard(strings.Join(fields, " ")); e != nil {
			return errors.New("invalid cron schedule")
		}
	}
	if known(s.Destinations) {
		seen := map[string]bool{}
		for _, v := range s.Destinations.Elements() {
			if v.IsNull() {
				return errors.New("destinations cannot contain null entries")
			}
			if v.IsUnknown() {
				continue
			}
			id := v.(types.Object).Attributes()["adapter_id"].(types.String)
			if !known(id) {
				continue
			}
			if seen[id.ValueString()] {
				return errors.New("each destination can occur only once")
			}
			seen[id.ValueString()] = true
		}
	}
	return nil
}

// Send only changed fields. A PUT that omits a relationship preserves it,
// whereas an explicit null or empty list detaches it.
func jobBody(ctx context.Context, p, old *jobState) (body, error) {
	b := body{}
	if old == nil {
		old = &jobState{}
	}
	for key, pair := range map[string][2]types.String{
		"name":                {p.Name, old.Name},
		"schedule":            {p.Schedule, old.Schedule},
		"sourceId":            {p.Source, old.Source},
		"namingTemplateId":    {p.Naming, old.Naming},
		"schedulePresetId":    {p.Preset, old.Preset},
		"encryptionProfileId": {p.Encryption, old.Encryption},
		"compression":         {p.Compression, old.Compression},
		"notificationEvents":  {p.Events, old.Events},
		"backupMode":          {p.Mode, old.Mode},
	} {
		if !pair[0].Equal(pair[1]) {
			b[key] = strPtr(pair[0])
		}
	}
	if !p.Hash.Equal(old.Hash) {
		b["verifyByHash"] = p.Hash.ValueBool()
	}
	if !p.Skip.Equal(old.Skip) {
		b["skipVerification"] = p.Skip.ValueBool()
	}
	if !p.PG.Equal(old.PG) {
		b["pgCompression"] = p.PG.ValueString()
	}
	if !p.Every.Equal(old.Every) {
		b["fullEveryDays"] = p.Every.ValueInt64()
	}
	if !p.Enabled.Equal(old.Enabled) {
		b["enabled"] = p.Enabled.ValueBool()
	}
	if !p.Databases.Equal(old.Databases) || !p.All.Equal(old.All) {
		b["databases"] = stringsOf(p.Databases)
	}
	if !p.Channels.Equal(old.Channels) {
		b["notificationIds"] = stringsOf(p.Channels)
	}
	if !p.Templates.Equal(old.Templates) {
		b["notificationTemplateIds"] = stringsOf(p.Templates)
	}
	if !p.Destinations.Equal(old.Destinations) {
		var rows []destinationState
		if d := p.Destinations.ElementsAs(ctx, &rows, false); d.HasError() {
			return nil, errors.New("invalid destination list")
		}
		dest := make([]body, len(rows))
		for i, v := range rows {
			dest[i] = body{"configId": v.Adapter.ValueString(), "priority": i, "retentionPolicyId": strPtr(v.Policy)}
		}
		b["destinations"] = dest
	}
	if !p.Folders.Equal(old.Folders) {
		var rows []folderState
		if !p.Folders.IsNull() {
			if d := p.Folders.ElementsAs(ctx, &rows, false); d.HasError() {
				return nil, errors.New("invalid folders")
			}
		}
		folders := make([]body, len(rows))
		for i, v := range rows {
			folders[i] = body{"configId": v.Adapter.ValueString(), "priority": i, "path": v.Path.ValueString(), "excludePatterns": stringsOf(v.Exclude), "excludePatternPresetIds": stringsOf(v.Presets), "stopContainers": v.Stop.ValueBool()}
		}
		b["sources"] = folders
	}
	return b, nil
}

func saveJob(ctx context.Context, c *client.Client, p, old, _ *jobState) (string, error) {
	if e := validateJob(ctx, p); e != nil {
		return "", e
	}
	b, e := jobBody(ctx, p, old)
	if e != nil {
		return "", e
	}
	if old == nil {
		return client.Created(c.CreateJobWithBody(ctx, client.JSON, b.Reader()))
	}
	id := old.ID.ValueString()
	return id, client.Done(c.UpdateJobWithBody(ctx, id, client.JSON, b.Reader()))
}

// v5.1.0 returns the database list and inline retention as JSON strings.
type remoteJob struct {
	BackupMode, PGCompression                 string
	FullEveryDays                             int64
	SkipVerification, VerifyByHash            bool
	ID, Name, Schedule, SchedulePresetID      string
	NamingTemplateID, EncryptionProfileID     string
	Compression, SourceID, NotificationEvents string
	Enabled                                   bool
	Databases                                 string
	Notifications                             []client.Ref
	NotificationTemplates                     []struct{ TemplateID string }
	Destinations                              []struct{ ConfigID, RetentionPolicyID, Retention string }
	Sources                                   []struct {
		ConfigID, Path                           string
		ExcludePatterns, ExcludePatternPresetIDs []string
		StopContainers                           bool
	}
}

func readJob(ctx context.Context, c *client.Client, s *jobState) error {
	jobs, e := client.Decode[[]remoteJob](c.ListJobs(ctx))
	if e != nil {
		return e
	}
	for _, j := range jobs {
		if !client.ValidID(j.ID) {
			return errors.New("missing or invalid job ID in collection")
		}
		if j.ID != s.ID.ValueString() {
			continue
		}
		if j.Name == "" || j.Schedule == "" || len(j.Destinations) == 0 || j.Notifications == nil || j.NotificationTemplates == nil || j.Sources == nil {
			return errors.New("incomplete job readback")
		}
		s.Mode = str(j.BackupMode)
		s.PG = str(j.PGCompression)
		s.Every = types.Int64Value(j.FullEveryDays)
		s.Skip = types.BoolValue(j.SkipVerification)
		s.Hash = types.BoolValue(j.VerifyByHash)
		s.Name = str(j.Name)
		s.Schedule = str(j.Schedule)
		s.Preset = str(j.SchedulePresetID)
		s.Naming = str(j.NamingTemplateID)
		s.Encryption = str(j.EncryptionProfileID)
		s.Source = str(j.SourceID)
		s.Enabled = types.BoolValue(j.Enabled)
		s.Compression = str(j.Compression)
		s.Events = str(j.NotificationEvents)
		var db, ids, templates []string
		if json.Unmarshal([]byte(j.Databases), &db) != nil || db == nil {
			return errors.New("unexpected database selection")
		}
		var diags diag.Diagnostics
		s.Databases = textSet(ctx, &diags, db)
		s.All = types.BoolValue(j.SourceID != "" && len(db) == 0)
		for _, n := range j.Notifications {
			ids = append(ids, n.ID)
		}
		for _, t := range j.NotificationTemplates {
			templates = append(templates, t.TemplateID)
		}
		if len(ids) > 0 && len(templates) > 0 {
			return errors.New("job links both channels and notification templates. Choose one delivery method in DBackup before managing this job")
		}
		s.Channels = textSet(ctx, &diags, ids)
		s.Templates = textList(ctx, &diags, templates)
		ds := make([]destinationState, len(j.Destinations))
		for i, d := range j.Destinations {
			if d.ConfigID == "" || (d.RetentionPolicyID == "" && d.Retention != "" && d.Retention != "{}") {
				return errors.New("unsupported destination or inline retention policy. Link a named policy first")
			}
			ds[i] = destinationState{str(d.ConfigID), str(d.RetentionPolicyID)}
		}
		if diags.HasError() {
			return errors.New("cannot map job selection or notification fields")
		}
		s.Destinations, diags = types.ListValueFrom(ctx, destinations().GetType().(types.ListType).ElemType, ds)
		if diags.HasError() {
			return errors.New("cannot map job destinations")
		}
		ft := folders().GetType().(types.ListType).ElemType
		s.Folders = types.ListNull(ft)
		if len(j.Sources) > 0 {
			fs := make([]folderState, len(j.Sources))
			for i, f := range j.Sources {
				fs[i] = folderState{
					Adapter: str(f.ConfigID), Path: types.StringValue(f.Path),
					Exclude: textSet(ctx, &diags, f.ExcludePatterns),
					Stop:    types.BoolValue(f.StopContainers),
					Presets: textSet(ctx, &diags, f.ExcludePatternPresetIDs),
				}
			}
			if diags.HasError() {
				return errors.New("cannot map folder exclusions")
			}
			s.Folders, diags = types.ListValueFrom(ctx, ft, fs)
			if diags.HasError() {
				return errors.New("cannot map job folders")
			}
		}
		return nil
	}
	return client.ErrAbsent
}
