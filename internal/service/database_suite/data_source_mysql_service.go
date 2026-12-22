// Copyright 2016-2026 The terraform-provider-sakura Authors
// SPDX-License-Identifier: Apache-2.0

package database_suite

import (
	"context"
	"fmt"
	"time"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	databasesuite "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql"
	v1 "github.com/sacloud/sacloud-sdk-go/api/database-suite-mysql/apis/v1"
	"github.com/sacloud/terraform-provider-sakura/internal/common"
	"github.com/sacloud/terraform-provider-sakura/internal/common/utils"
	sctypes "github.com/sacloud/terraform-provider-sakura/internal/types"
)

type mysqlDataSource struct {
	client *common.APIClient
}

var (
	_ datasource.DataSource              = &mysqlDataSource{}
	_ datasource.DataSourceWithConfigure = &mysqlDataSource{}
)

func NewMySQLDataSource() datasource.DataSource {
	return &mysqlDataSource{}
}

func (d *mysqlDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_database_suite_mysql_service"
}

func (d *mysqlDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = common.GetApiClientFromProvider(req.ProviderData, &resp.Diagnostics)
}

type mysqlDataSourceModel struct {
	SRN                 sctypes.SRN            `tfsdk:"srn"`
	Name                types.String           `tfsdk:"name"`
	EngineVersion       types.String           `tfsdk:"engine_version"`
	EngineVersionActual types.String           `tfsdk:"engine_version_actual"`
	InstanceType        types.String           `tfsdk:"instance_type"`
	Topology            types.String           `tfsdk:"topology"`
	Maintenance         *mysqlMaintenanceModel `tfsdk:"maintenance"`
	MonitoringSuite     types.Object           `tfsdk:"monitoring_suite"`
	DeletionProtection  types.Bool             `tfsdk:"deletion_protection"`
	Backup              types.Object           `tfsdk:"backup"`
	Port                types.Int64            `tfsdk:"port"`
	State               types.String           `tfsdk:"state"`
	CreatedAt           types.String           `tfsdk:"created_at"`
	Zone                types.String           `tfsdk:"zone"`
}

func (d *mysqlDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"srn":  common.SchemaDataSourceSRN("Database Suite MySQL service"),
			"name": common.SchemaDataSourceName("Database Suite MySQL service"),
			"engine_version": schema.StringAttribute{
				Computed:    true,
				Description: "The MySQL version.",
			},
			"engine_version_actual": schema.StringAttribute{
				Computed:    true,
				Description: "The actual MySQL version in use, as reported by the API.",
			},
			"instance_type": schema.StringAttribute{
				Computed:    true,
				Description: "The instance type.",
			},
			"topology": schema.StringAttribute{
				Computed:    true,
				Description: "The MySQL topology.",
			},
			"maintenance": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "The scheduled maintenance window in JST.",
				Attributes: map[string]schema.Attribute{
					"day_of_week": schema.StringAttribute{
						Computed:    true,
						Description: "The maintenance day of week.",
					},
					"start_time": schema.StringAttribute{
						Computed:    true,
						Description: "The maintenance start time in JST.",
					},
				},
			},
			"monitoring_suite": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "The Monitoring Suite integration settings.",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Computed:    true,
						Description: "Whether Monitoring Suite integration is enabled.",
					},
				},
			},
			"deletion_protection": schema.BoolAttribute{
				Computed:    true,
				Description: "Whether deletion protection is enabled.",
			},
			"backup": schema.SingleNestedAttribute{
				Computed:    true,
				Description: "The automatic backup settings.",
				Attributes: map[string]schema.Attribute{
					"enabled": schema.BoolAttribute{
						Computed:    true,
						Description: "Whether automatic backups are enabled.",
					},
				},
			},
			"port": schema.Int64Attribute{
				Computed:    true,
				Description: "The TCP port used to connect to MySQL.",
			},
			"state": schema.StringAttribute{
				Computed:    true,
				Description: "The current service state.",
			},
			"created_at": schema.StringAttribute{
				Computed:    true,
				Description: "The service creation timestamp.",
			},
			"zone": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Description: "The API endpoint zone. Defaults to the provider's default zone.",
			},
		},
		MarkdownDescription: "Get information about a Database Suite MySQL service. Specify `srn` or `name`",
	}
}

func (d *mysqlDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data mysqlDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !utils.IsKnown(data.SRN) && !utils.IsKnown(data.Name) {
		resp.Diagnostics.AddError("Read: Attribute Error", "Either 'srn' or 'name' must be specified.")
		return
	}
	if utils.IsKnown(data.SRN) && data.SRN.ValueSRN().Resource != "sakura.database-suite.mysql.database-service" {
		resp.Diagnostics.AddError("Read: Attribute Error", "Expected a Database Suite MySQL database-service SRN.")
		return
	}
	zone := common.GetZone(data.Zone, d.client, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	client, err := createMySQLClient(zone, d.client)
	if err != nil {
		resp.Diagnostics.AddError("Read: API Client Error", err.Error())
		return
	}
	op := databasesuite.NewDatabaseServiceOp(client)
	var found *v1.DbService
	if utils.IsKnown(data.SRN) {
		found, err = op.Read(ctx, data.SRN.ValueSRN())
		if err != nil {
			resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to read MySQL service[%s]: %s", data.SRN.ValueString(), err))
			return
		}
		if found.State == v1.DbServiceStateDeleted {
			resp.Diagnostics.AddError("Read: Search Error", fmt.Sprintf("MySQL service[%s] has been deleted", data.SRN.ValueString()))
			return
		}
	} else {
		list, err := op.List(ctx)
		if err != nil {
			resp.Diagnostics.AddError("Read: API Error", fmt.Sprintf("failed to list MySQL services: %s", err))
			return
		}
		found, err = filterMySQLServiceByName(list, data.Name.ValueString())
		if err != nil {
			resp.Diagnostics.AddError("Read: Search Error", err.Error())
			return
		}
	}
	data.updateState(found, zone)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func filterMySQLServiceByName(services []v1.DbService, name string) (*v1.DbService, error) {
	var found *v1.DbService
	for i := range services {
		if services[i].Name != name || services[i].State == v1.DbServiceStateDeleted {
			continue
		}
		if found != nil {
			return nil, fmt.Errorf("multiple MySQL services found with name %q", name)
		}
		found = &services[i]
	}
	if found == nil {
		return nil, fmt.Errorf("no MySQL service found with name %q", name)
	}
	return found, nil
}

func (m *mysqlDataSourceModel) updateState(service *v1.DbService, zone string) {
	m.SRN = sctypes.SRNValue(string(service.ServiceSrn))
	m.Name = types.StringValue(service.Name)
	m.EngineVersion = types.StringValue(service.Db.Version)
	m.EngineVersionActual = types.StringValue(service.Db.Version)
	m.InstanceType = types.StringValue(service.Db.InstanceType)
	m.Topology = types.StringValue(string(service.Db.Topology))
	m.Maintenance = &mysqlMaintenanceModel{
		DayOfWeek: types.StringValue(string(service.Maintenance.DayOfWeek)),
		StartTime: types.StringValue(string(service.Maintenance.StartTime)),
	}
	m.MonitoringSuite = mysqlEnabledObject(service.MonitoringSuite.Enabled)
	m.DeletionProtection = types.BoolValue(service.DeletionProtection)
	m.Backup = mysqlEnabledObject(service.Backup.Enabled)
	m.Port = types.Int64Value(int64(service.Db.Port))
	m.State = types.StringValue(string(service.State))
	m.CreatedAt = types.StringValue(time.Time(service.CreatedAt).Format(time.RFC3339Nano))
	m.Zone = types.StringValue(zone)
}
