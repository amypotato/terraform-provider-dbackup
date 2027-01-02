package provider

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type schedulerState struct {
	Zone types.String `tfsdk:"timezone"`
}

func scheduler() datasource.DataSource {
	return &observation[schedulerState]{name: "scheduler", load: readScheduler, schema: schema.Schema{
		Description: "DBackup scheduler settings. Requires an authenticated API key with no additional permission.",
		Attributes:  map[string]schema.Attribute{"timezone": schema.StringAttribute{Computed: true, Description: "Instance time zone used to evaluate cron schedules."}},
	}}
}

func readScheduler(ctx context.Context, c *client.Client, s *schedulerState) error {
	r, err := client.Decode[struct{ SchedulerTimezone string }](c.Extra(ctx, "system/timezone"))
	if err != nil {
		return err
	}
	if strings.TrimSpace(r.SchedulerTimezone) == "" {
		return errors.New("missing scheduler time zone")
	}
	s.Zone = str(r.SchedulerTimezone)
	return nil
}

type scheduledJob struct {
	client.Ref
	Enabled        *bool
	Schedule       string
	SchedulePreset *struct{ Schedule string }
	Overview       *struct{ NextRunAt *string }
}

func listScheduledJobs(ctx context.Context, c *client.Client) ([]scheduledJob, error) {
	return client.Decode[[]scheduledJob](c.ListJobs(ctx))
}

func scheduledRef(r scheduledJob) client.Ref { return r.Ref }

func nextRunAttribute() schema.StringAttribute {
	return schema.StringAttribute{Computed: true, Description: "Next execution calculated by DBackup (RFC 3339). Null when paused or no next occurrence is known."}
}

func (r scheduledJob) nextRun() (types.String, error) {
	if r.Enabled == nil || r.Overview == nil {
		return types.StringNull(), errors.New("incomplete job schedule overview")
	}
	if !*r.Enabled || r.Overview.NextRunAt == nil {
		return types.StringNull(), nil
	}
	if _, err := time.Parse(time.RFC3339, *r.Overview.NextRunAt); err != nil {
		return types.StringNull(), errors.New("invalid next execution time")
	}
	return types.StringPointerValue(r.Overview.NextRunAt), nil
}

func (r scheduledJob) effectiveSchedule() types.String {
	schedule := r.Schedule
	if r.SchedulePreset != nil {
		schedule = r.SchedulePreset.Schedule
	}
	return str(strings.TrimSpace(schedule))
}

func scheduledFields(_ context.Context, r scheduledJob) (lookupFields, error) {
	next, err := r.nextRun()
	if err != nil {
		return nil, err
	}
	return lookupFields{"schedule": r.effectiveSchedule(), "enabled": types.BoolPointerValue(r.Enabled), "next_run_at": next}, nil
}

func jobLookup() func() datasource.DataSource {
	return detailLookup("job", map[string]schema.Attribute{
		"enabled":     schema.BoolAttribute{Computed: true, Description: "Whether the job is enabled."},
		"schedule":    schema.StringAttribute{Computed: true, Description: "Effective cron expression in the scheduler time zone. A linked preset takes precedence."},
		"next_run_at": nextRunAttribute(),
	}, listScheduledJobs, scheduledRef, scheduledFields)
}
