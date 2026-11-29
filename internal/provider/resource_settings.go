package provider

import (
	"context"
	"fmt"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

const (
	settingsPath = "/api/v2/settings"
	settingsID   = "settings"
)

var (
	_ resource.Resource                   = &settingsResource{}
	_ resource.ResourceWithImportState    = &settingsResource{}
	_ resource.ResourceWithValidateConfig = &settingsResource{}
)

var settingsEffectiveAttrTypes = map[string]attr.Type{
	"s3_health_up_threshold":     types.Int64Type,
	"s3_health_down_threshold":   types.Int64Type,
	"s3_health_interval_ms":      types.Int64Type,
	"s3_health_timeout_ms":       types.Int64Type,
	"vault_health_transit_probe": types.BoolType,
	"vault_health_interval_ms":   types.Int64Type,
}

type settingsResource struct {
	client *apiClient
}

type settingsResourceModel struct {
	ID                      types.String `tfsdk:"id"`
	S3HealthUpThreshold     types.Int64  `tfsdk:"s3_health_up_threshold"`
	S3HealthDownThreshold   types.Int64  `tfsdk:"s3_health_down_threshold"`
	S3HealthIntervalMs      types.Int64  `tfsdk:"s3_health_interval_ms"`
	S3HealthTimeoutMs       types.Int64  `tfsdk:"s3_health_timeout_ms"`
	VaultHealthTransitProbe types.Bool   `tfsdk:"vault_health_transit_probe"`
	VaultHealthIntervalMs   types.Int64  `tfsdk:"vault_health_interval_ms"`
	Effective               types.Object `tfsdk:"effective"`
}

func init() { registerResource(NewSettingsResource) }

func NewSettingsResource() resource.Resource {
	return &settingsResource{}
}

func (r *settingsResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_settings"
}

type settingsBounds struct{ min, max int64 }

var settingsAttrBounds = map[string]settingsBounds{
	"s3_health_up_threshold":   {1, 100},
	"s3_health_down_threshold": {1, 100},
	"s3_health_interval_ms":    {500, 3600000},
	"s3_health_timeout_ms":     {100, 3599999},
	"vault_health_interval_ms": {1000, 3600000},
}

func settingsIntAttribute(name, description string) schema.Int64Attribute {
	b := settingsAttrBounds[name]
	desc := fmt.Sprintf("%s Must be between %d and %d.", description, b.min, b.max)
	if name == "s3_health_timeout_ms" {
		desc += " When s3_health_interval_ms is unset, the shorter-than-interval rule is checked against the server's default interval only at apply."
	}
	return schema.Int64Attribute{
		Description: desc + " Unset clears the override, reverting to the server's environment default.",
		Optional:    true,
	}
}

func settingsBoolAttribute(description string) schema.BoolAttribute {
	return schema.BoolAttribute{
		Description: description + " Unset clears the override, reverting to the server's environment default.",
		Optional:    true,
	}
}

func settingsEffectiveAttribute(description string) schema.Int64Attribute {
	return schema.Int64Attribute{Description: description, Computed: true}
}

func (r *settingsResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "Manages the singleton ArtifactAPI global settings overrides. Only one instance should exist per server; overrides set outside Terraform on unset attributes are cleared on apply, and destroying it reverts every setting to the server's environment defaults.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description: "Fixed identifier of the singleton, always \"settings\".",
				Computed:    true,
				PlanModifiers: []planmodifier.String{
					stringplanmodifier.UseStateForUnknown(),
				},
			},
			"s3_health_up_threshold":     settingsIntAttribute("s3_health_up_threshold", "Consecutive successful S3 health probes before the backend is marked up."),
			"s3_health_down_threshold":   settingsIntAttribute("s3_health_down_threshold", "Consecutive failed S3 health probes before the backend is marked down."),
			"s3_health_interval_ms":      settingsIntAttribute("s3_health_interval_ms", "Interval between S3 health probes, in milliseconds."),
			"s3_health_timeout_ms":       settingsIntAttribute("s3_health_timeout_ms", "Timeout of each S3 health probe, in milliseconds; must be shorter than s3_health_interval_ms."),
			"vault_health_transit_probe": settingsBoolAttribute("Health-check Vault with a billed transit encrypt instead of sys/health, in transit mode."),
			"vault_health_interval_ms":   settingsIntAttribute("vault_health_interval_ms", "Interval between Vault health checks, in milliseconds, in transit mode."),
			"effective": schema.SingleNestedAttribute{
				Description: "Settings the server is running with: each override, or the environment default where unset.",
				Computed:    true,
				Attributes: map[string]schema.Attribute{
					"s3_health_up_threshold":     settingsEffectiveAttribute("Effective S3 health up threshold."),
					"s3_health_down_threshold":   settingsEffectiveAttribute("Effective S3 health down threshold."),
					"s3_health_interval_ms":      settingsEffectiveAttribute("Effective S3 health probe interval, in milliseconds."),
					"s3_health_timeout_ms":       settingsEffectiveAttribute("Effective S3 health probe timeout, in milliseconds."),
					"vault_health_transit_probe": schema.BoolAttribute{Description: "Effective Vault health transit probe toggle.", Computed: true},
					"vault_health_interval_ms":   settingsEffectiveAttribute("Effective Vault health check interval, in milliseconds."),
				},
			},
		},
	}
}

func (r *settingsResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	client, ok := req.ProviderData.(*apiClient)
	if !ok {
		resp.Diagnostics.AddError("unexpected provider data type", fmt.Sprintf("got %T", req.ProviderData))
		return
	}
	r.client = client
}

func (r *settingsResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	r.write(ctx, req.Config, &resp.State, &resp.Diagnostics, "create settings failed")
}

func (r *settingsResource) Read(ctx context.Context, _ resource.ReadRequest, resp *resource.ReadResponse) {
	var got settingsResponseAPI
	if err := r.client.get(ctx, settingsPath, &got); err != nil {
		resp.Diagnostics.AddError("read settings failed", err.Error())
		return
	}
	m, diags := settingsResponseToModel(got)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	warnInvalidSettings(got, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, m)...)
}

func (r *settingsResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	r.write(ctx, req.Config, &resp.State, &resp.Diagnostics, "update settings failed")
}

func (r *settingsResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.del(ctx, settingsPath); err != nil {
		resp.Diagnostics.AddError("delete settings failed", err.Error())
	}
}

func (r *settingsResource) ImportState(ctx context.Context, _ resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), settingsID)...)
}

func (r *settingsResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config settingsResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	for name, v := range map[string]types.Int64{
		"s3_health_up_threshold":   config.S3HealthUpThreshold,
		"s3_health_down_threshold": config.S3HealthDownThreshold,
		"s3_health_interval_ms":    config.S3HealthIntervalMs,
		"s3_health_timeout_ms":     config.S3HealthTimeoutMs,
		"vault_health_interval_ms": config.VaultHealthIntervalMs,
	} {
		b := settingsAttrBounds[name]
		if knownInt64(v) && (v.ValueInt64() < b.min || v.ValueInt64() > b.max) {
			resp.Diagnostics.AddAttributeError(
				path.Root(name),
				"invalid "+name,
				fmt.Sprintf("%s must be between %d and %d, got %d.", name, b.min, b.max, v.ValueInt64()),
			)
		}
	}

	if knownInt64(config.S3HealthIntervalMs) && knownInt64(config.S3HealthTimeoutMs) &&
		config.S3HealthTimeoutMs.ValueInt64() >= config.S3HealthIntervalMs.ValueInt64() {
		resp.Diagnostics.AddAttributeError(
			path.Root("s3_health_timeout_ms"),
			"invalid s3_health_timeout_ms",
			fmt.Sprintf("s3_health_timeout_ms (%d) must be shorter than s3_health_interval_ms (%d).",
				config.S3HealthTimeoutMs.ValueInt64(), config.S3HealthIntervalMs.ValueInt64()),
		)
	}
}

// write PUTs the configured values; the PUT replaces every override, so unset fields are cleared.
func (r *settingsResource) write(ctx context.Context, cfg tfsdk.Config, state *tfsdk.State, diags *diag.Diagnostics, summary string) {
	var config settingsResourceModel
	diags.Append(cfg.Get(ctx, &config)...)
	if diags.HasError() {
		return
	}

	var got settingsResponseAPI
	if err := r.client.put(ctx, settingsPath, settingsModelToAPI(config), &got); err != nil {
		diags.AddError(summary, err.Error())
		return
	}
	m, d := settingsResponseToModel(got)
	diags.Append(d...)
	if diags.HasError() {
		return
	}
	warnInvalidSettings(got, diags)
	diags.Append(state.Set(ctx, m)...)
}

func warnInvalidSettings(resp settingsResponseAPI, diags *diag.Diagnostics) {
	if resp.Valid {
		return
	}
	diags.AddWarning("effective settings are invalid",
		"The server reports its effective settings as invalid and keeps running with its previous health configuration: "+resp.Error)
}

func knownInt64(v types.Int64) bool {
	return !v.IsNull() && !v.IsUnknown()
}

func int64Ptr(v types.Int64) *int64 {
	if !knownInt64(v) {
		return nil
	}
	return v.ValueInt64Pointer()
}

func boolPtr(v types.Bool) *bool {
	if v.IsNull() || v.IsUnknown() {
		return nil
	}
	return v.ValueBoolPointer()
}

func settingsModelToAPI(m settingsResourceModel) settingsAPI {
	return settingsAPI{
		S3HealthUpThreshold:     int64Ptr(m.S3HealthUpThreshold),
		S3HealthDownThreshold:   int64Ptr(m.S3HealthDownThreshold),
		S3HealthIntervalMs:      int64Ptr(m.S3HealthIntervalMs),
		S3HealthTimeoutMs:       int64Ptr(m.S3HealthTimeoutMs),
		VaultHealthTransitProbe: boolPtr(m.VaultHealthTransitProbe),
		VaultHealthIntervalMs:   int64Ptr(m.VaultHealthIntervalMs),
	}
}

func settingsResponseToModel(resp settingsResponseAPI) (settingsResourceModel, diag.Diagnostics) {
	effective, diags := types.ObjectValue(settingsEffectiveAttrTypes, map[string]attr.Value{
		"s3_health_up_threshold":     types.Int64PointerValue(resp.S3HealthUpThreshold),
		"s3_health_down_threshold":   types.Int64PointerValue(resp.S3HealthDownThreshold),
		"s3_health_interval_ms":      types.Int64PointerValue(resp.S3HealthIntervalMs),
		"s3_health_timeout_ms":       types.Int64PointerValue(resp.S3HealthTimeoutMs),
		"vault_health_transit_probe": types.BoolPointerValue(resp.VaultHealthTransitProbe),
		"vault_health_interval_ms":   types.Int64PointerValue(resp.VaultHealthIntervalMs),
	})
	o := resp.Overrides
	return settingsResourceModel{
		ID:                      types.StringValue(settingsID),
		S3HealthUpThreshold:     types.Int64PointerValue(o.S3HealthUpThreshold),
		S3HealthDownThreshold:   types.Int64PointerValue(o.S3HealthDownThreshold),
		S3HealthIntervalMs:      types.Int64PointerValue(o.S3HealthIntervalMs),
		S3HealthTimeoutMs:       types.Int64PointerValue(o.S3HealthTimeoutMs),
		VaultHealthTransitProbe: types.BoolPointerValue(o.VaultHealthTransitProbe),
		VaultHealthIntervalMs:   types.Int64PointerValue(o.VaultHealthIntervalMs),
		Effective:               effective,
	}, diags
}
