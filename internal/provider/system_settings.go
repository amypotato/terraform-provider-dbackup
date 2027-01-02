package provider

import (
	"context"
	"errors"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type systemSettingsState struct {
	Timezone types.String `tfsdk:"scheduler_timezone"`
	Tasks    types.Map    `tfsdk:"system_tasks"`
}

type taskSettings struct {
	Name     types.String `tfsdk:"name"`
	Schedule types.String `tfsdk:"schedule"`
	Enabled  types.Bool   `tfsdk:"enabled"`
	Startup  types.Bool   `tfsdk:"run_on_startup"`
	Admin    types.Bool   `tfsdk:"platform_admin_only"`
}

func taskSettingsAttribute() schema.MapNestedAttribute {
	return schema.MapNestedAttribute{
		Computed: true, Description: "System tasks keyed by DBackup task ID, such as system.health_check.",
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"name":                schema.StringAttribute{Computed: true, Description: "Task display name."},
			"schedule":            schema.StringAttribute{Computed: true, Description: "Cron expression in the scheduler time zone."},
			"enabled":             schema.BoolAttribute{Computed: true, Description: "Whether the task is enabled."},
			"run_on_startup":      schema.BoolAttribute{Computed: true, Description: "Whether the task runs at startup."},
			"platform_admin_only": schema.BoolAttribute{Computed: true, Description: "Whether changing or starting the task requires a platform administrator session."},
		}},
	}
}

func systemSettings() datasource.DataSource {
	return &observation[systemSettingsState]{name: "settings", load: readSystemSettings, schema: schema.Schema{
		Description: "Read global scheduler and system task settings with settings:read. Use dbackup_scheduler if you only need the time zone. DBackup 5.1.0 manages global notification routing through the UI.",
		Attributes: map[string]schema.Attribute{
			"scheduler_timezone": schema.StringAttribute{Computed: true, Description: "Time zone DBackup uses for scheduled tasks."},
			"system_tasks":       taskSettingsAttribute(),
		},
	}}
}

type systemTask struct {
	ID, Name, Schedule, Timezone             string
	Enabled, RunOnStartup, PlatformAdminOnly *bool
}

func readSystemSettings(ctx context.Context, c *client.Client, s *systemSettingsState) error {
	rows, err := client.Decode[[]systemTask](c.ListSystemTasks(ctx))
	if err != nil {
		return err
	}
	tasks := make(map[string]taskSettings, len(rows))
	var timezone string
	for _, row := range rows {
		if row.ID == "" || row.Name == "" || row.Schedule == "" || strings.TrimSpace(row.Timezone) == "" || row.Enabled == nil || row.RunOnStartup == nil || row.PlatformAdminOnly == nil {
			return errors.New("incomplete system task settings")
		}
		if _, ok := tasks[row.ID]; ok {
			return errors.New("duplicate system task ID")
		}
		if timezone != "" && timezone != row.Timezone {
			return errors.New("inconsistent scheduler time zones")
		}
		timezone = row.Timezone
		tasks[row.ID] = taskSettings{
			Name: str(row.Name), Schedule: str(row.Schedule), Enabled: types.BoolPointerValue(row.Enabled),
			Startup: types.BoolPointerValue(row.RunOnStartup), Admin: types.BoolPointerValue(row.PlatformAdminOnly),
		}
	}
	if len(rows) == 0 {
		var scheduler schedulerState
		if err := readScheduler(ctx, c, &scheduler); err != nil {
			return err
		}
		timezone = scheduler.Zone.ValueString()
	}
	values, d := types.MapValueFrom(ctx, taskSettingsAttribute().GetType().(types.MapType).ElemType, tasks)
	if d.HasError() {
		return errors.New("cannot map system task settings")
	}
	s.Timezone, s.Tasks = str(timezone), values
	return nil
}
