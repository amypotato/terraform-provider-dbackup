package provider

import (
	"context"
	"errors"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"

	"terraform-provider-dbackup/internal/client"
)

type jobsInventoryState struct {
	IDs  types.Set `tfsdk:"job_ids"`
	Jobs types.Map `tfsdk:"jobs"`
}

type inventoryJob struct {
	Name     types.String `tfsdk:"name"`
	Enabled  types.Bool   `tfsdk:"enabled"`
	Schedule types.String `tfsdk:"schedule"`
}

func jobEntries() schema.MapNestedAttribute {
	return schema.MapNestedAttribute{
		Computed: true, Description: "Visible jobs keyed by ID, including paused jobs. Names need not be unique.",
		NestedObject: schema.NestedAttributeObject{Attributes: map[string]schema.Attribute{
			"name":     schema.StringAttribute{Computed: true, Description: "Job name."},
			"enabled":  schema.BoolAttribute{Computed: true, Description: "Whether the job is enabled."},
			"schedule": schema.StringAttribute{Computed: true, Description: "Effective cron expression, taking a linked schedule preset into account."},
		}},
	}
}

func jobsInventory() datasource.DataSource {
	return &observation[jobsInventoryState]{name: "jobs", load: readJobsInventory, schema: schema.Schema{
		Description: "All jobs visible to this tenant API key. Requires jobs:read. Use setsubtract with your managed job IDs to identify unexpected jobs. DBackup does not track Terraform ownership.",
		Attributes: map[string]schema.Attribute{
			"job_ids": schema.SetAttribute{Computed: true, ElementType: types.StringType, Description: "IDs of visible jobs. Empty when no jobs are visible."},
			"jobs":    jobEntries(),
		},
	}}
}

func readJobsInventory(ctx context.Context, c *client.Client, s *jobsInventoryState) error {
	rows, err := listScheduledJobs(ctx, c)
	if err != nil {
		return err
	}
	entries := make(map[string]inventoryJob, len(rows))
	ids := make([]string, 0, len(rows))
	for _, r := range rows {
		if !client.ValidID(r.ID) || r.Name == "" || r.Enabled == nil {
			return errors.New("incomplete job inventory")
		}
		if _, ok := entries[r.ID]; ok {
			return errors.New("duplicate job ID in inventory")
		}
		ids = append(ids, r.ID)
		entries[r.ID] = inventoryJob{Name: str(r.Name), Enabled: types.BoolPointerValue(r.Enabled), Schedule: r.effectiveSchedule()}
	}
	s.IDs, err = observedStrings(ids)
	if err != nil {
		return err
	}
	jobs, diags := types.MapValueFrom(ctx, jobEntries().GetType().(types.MapType).ElemType, entries)
	if diags.HasError() {
		return errors.New("cannot map job inventory")
	}
	s.Jobs = jobs
	return nil
}
