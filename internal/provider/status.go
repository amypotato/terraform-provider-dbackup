package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
	"terraform-provider-dbackup/internal/client/api"
)

// Operational values are snapshots. Keep them out of managed resource state.
type observation[T any] struct {
	name   string
	schema schema.Schema
	load   func(context.Context, *client.Client, *T) error
	c      *client.Client
}

func (d *observation[T]) Metadata(_ context.Context, q datasource.MetadataRequest, r *datasource.MetadataResponse) {
	r.TypeName = q.ProviderTypeName + "_" + d.name
}
func (d *observation[T]) Schema(_ context.Context, _ datasource.SchemaRequest, r *datasource.SchemaResponse) {
	r.Schema = d.schema
}
func (d *observation[T]) Configure(_ context.Context, q datasource.ConfigureRequest, r *datasource.ConfigureResponse) {
	d.c = configuredClient(q.ProviderData, &r.Diagnostics)
}
func (d *observation[T]) Read(ctx context.Context, q datasource.ReadRequest, r *datasource.ReadResponse) {
	var v T
	r.Diagnostics.Append(q.Config.Get(ctx, &v)...)
	if r.Diagnostics.HasError() || report(&r.Diagnostics, "Cannot read "+d.name, d.load(ctx, d.c, &v)) {
		return
	}
	r.Diagnostics.Append(r.State.Set(ctx, &v)...)
}

func statusID(desc string) schema.StringAttribute {
	return schema.StringAttribute{Description: desc, Required: true, Validators: []validator.String{idValidator{}}}
}

type healthState struct {
	Status   types.String `tfsdk:"status"`
	Database types.String `tfsdk:"database"`
	Uptime   types.Int64  `tfsdk:"uptime_seconds"`
}

func health() datasource.DataSource {
	return &observation[healthState]{name: "health", load: readHealth, schema: schema.Schema{
		Description: "DBackup process and database health. An unavailable service fails the read. The health endpoint requires no extra grants.",
		Attributes: map[string]schema.Attribute{
			"status":         schema.StringAttribute{Computed: true, Description: "Service status."},
			"database":       schema.StringAttribute{Computed: true, Description: "Database connection status."},
			"uptime_seconds": schema.Int64Attribute{Computed: true, Description: "Process uptime in seconds at read time."},
		}}}
}
func readHealth(ctx context.Context, c *client.Client, s *healthState) error {
	h, err := client.Decode[struct {
		Status, Database string
		Uptime           *int64
	}](c.HealthCheck(ctx))
	if err != nil {
		return err
	}
	if h.Status == "" || h.Database == "" || h.Uptime == nil || *h.Uptime < 0 {
		return errors.New("incomplete health response")
	}
	s.Status, s.Database, s.Uptime = str(h.Status), str(h.Database), types.Int64PointerValue(h.Uptime)
	return nil
}

type connectionHealthState struct {
	ID         types.String `tfsdk:"adapter_id"`
	Status     types.String `tfsdk:"status"`
	Since      types.String `tfsdk:"since"`
	LastPassed types.String `tfsdk:"last_passed_at"`
	Latency    types.Int64  `tfsdk:"latency_ms"`
}

func connectionHealth() datasource.DataSource {
	return &observation[connectionHealthState]{name: "connection_health", load: readConnectionHealth, schema: schema.Schema{
		Description: "Latest recorded check for a visible connection. No active probe is triggered. Requires read access to that connection type. Fields are null before the first check.",
		Attributes: map[string]schema.Attribute{
			"adapter_id":     statusID("Connection ID."),
			"status":         schema.StringAttribute{Computed: true, Description: "ONLINE, DEGRADED or OFFLINE."},
			"since":          schema.StringAttribute{Computed: true, Description: "Start of the current status (UTC)."},
			"last_passed_at": schema.StringAttribute{Computed: true, Description: "Last successful check (UTC), if any."},
			"latency_ms":     schema.Int64Attribute{Computed: true, Description: "Most recent check duration in milliseconds."},
		}}}
}
func readConnectionHealth(ctx context.Context, c *client.Client, s *connectionHealthState) error {
	limit := 1
	h, err := client.Decode[struct {
		History []struct {
			Status    string
			LatencyMs *int64
		}
		Since, LastPassedAt string
	}](c.GetHealthHistory(ctx, s.ID.ValueString(), &api.GetHealthHistoryParams{Limit: &limit}))
	if err != nil {
		return err
	}
	if h.History == nil {
		return errors.New("missing connection health history")
	}
	s.Since, s.LastPassed = str(h.Since), str(h.LastPassedAt)
	s.Status, s.Latency = types.StringNull(), types.Int64Null()
	if len(h.History) > 0 {
		check := h.History[0]
		if check.Status == "" || check.LatencyMs == nil {
			return errors.New("incomplete connection check")
		}
		s.Status, s.Latency = str(check.Status), types.Int64PointerValue(check.LatencyMs)
	}
	return nil
}

type jobStatusState struct {
	ID        types.String `tfsdk:"job_id"`
	Next      types.String `tfsdk:"next_run_at"`
	Status    types.String `tfsdk:"last_status"`
	Started   types.String `tfsdk:"last_started_at"`
	Success   types.String `tfsdk:"last_success_at"`
	Failed    types.Int64  `tfsdk:"failed_30d"`
	Succeeded types.Int64  `tfsdk:"succeeded_30d"`
	Partial   types.Int64  `tfsdk:"partial_30d"`
}

func jobStatus() datasource.DataSource {
	return &observation[jobStatusState]{name: "job_status", load: readJobStatus, schema: schema.Schema{
		Description: "Whole-job run history for a visible job. Requires jobs:read. Last run fields are null before the first run.",
		Attributes: map[string]schema.Attribute{
			"job_id":          statusID("Job ID."),
			"next_run_at":     nextRunAttribute(),
			"last_status":     schema.StringAttribute{Computed: true, Description: "Status of the most recently started run."},
			"last_started_at": schema.StringAttribute{Computed: true, Description: "Start of the latest run (UTC)."},
			"last_success_at": schema.StringAttribute{Computed: true, Description: "Start of the latest successful run (UTC), if any."},
			"failed_30d":      schema.Int64Attribute{Computed: true, Description: "Failed runs over 30 days."},
			"succeeded_30d":   schema.Int64Attribute{Computed: true, Description: "Successful runs over 30 days."},
			"partial_30d":     schema.Int64Attribute{Computed: true, Description: "Partially successful runs over 30 days."},
		}}}
}
func readJobStatus(ctx context.Context, c *client.Client, s *jobStatusState) error {
	// The runs endpoint returns an empty history even for unknown IDs.
	jobs, err := listScheduledJobs(ctx, c)
	if err != nil {
		return err
	}
	job, err := findRow(jobs, lookupState{ID: s.ID}, scheduledRef)
	if err != nil {
		return err
	}
	s.Next, err = job.nextRun()
	if err != nil {
		return err
	}
	r, err := client.Decode[client.Envelope[struct {
		Runs        []struct{ Status, StartedAt string }
		SuccessRate struct{ Succeeded, Failed, Partial *int64 }
		LastSuccess *struct{ At string }
	}]](c.GetJobRuns(ctx, s.ID.ValueString()))
	if err != nil {
		return err
	}
	totals := r.Data.SuccessRate
	if r.Data.Runs == nil || totals.Succeeded == nil || totals.Partial == nil || totals.Failed == nil {
		return errors.New("incomplete job history")
	}
	s.Failed, s.Succeeded, s.Partial = types.Int64PointerValue(totals.Failed), types.Int64PointerValue(totals.Succeeded), types.Int64PointerValue(totals.Partial)
	s.Status, s.Started, s.Success = types.StringNull(), types.StringNull(), types.StringNull()
	if r.Data.LastSuccess != nil {
		s.Success = str(r.Data.LastSuccess.At)
	}
	if n := len(r.Data.Runs); n > 0 {
		last := r.Data.Runs[n-1] // v5.1.0 returns the oldest run first.
		if last.Status == "" || last.StartedAt == "" {
			return errors.New("incomplete job run")
		}
		s.Status, s.Started = str(last.Status), str(last.StartedAt)
	}
	return nil
}
