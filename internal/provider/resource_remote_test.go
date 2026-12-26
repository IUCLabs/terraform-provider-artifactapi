package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"strings"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/defaults"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestModelToAPI_FullFields(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "docker"}

	model := remoteResourceModel{
		Name:              types.StringValue("my-remote"),
		BaseURL:           types.StringValue("https://registry.example.com"),
		Description:       types.StringValue("A test remote"),
		Username:          types.StringValue("user"),
		Password:          types.StringValue("pass"),
		ImmutableTTL:      types.Int64Value(86400),
		MutableTTL:        types.Int64Value(3600),
		CheckMutable:      types.BoolValue(true),
		Patterns:          stringsToList(ctx, []string{"*.tar.gz", "*.whl"}),
		Blocklist:         stringsToList(ctx, []string{"blocked/*"}),
		MutablePatterns:   stringsToList(ctx, []string{"latest"}),
		ImmutablePatterns: stringsToList(ctx, []string{"v*"}),
		BanTagsEnabled:    types.BoolValue(true),
		BanTags:           stringsToList(ctx, []string{"latest", "dev"}),
		QuarantineEnabled: types.BoolValue(true),
		QuarantineDays:    types.Int64Value(7),
		StaleOnError:      types.BoolValue(false),
		ReleasesRemote:    types.StringValue("cdn-remote"),

		UpstreamDialTimeout:           types.Int64Value(3),
		UpstreamTLSTimeout:            types.Int64Value(4),
		UpstreamResponseHeaderTimeout: types.Int64Value(5),
	}

	api := r.modelToAPI(ctx, model)

	if api.UpstreamDialTimeout != 3 || api.UpstreamTLSTimeout != 4 || api.UpstreamResponseHeaderTimeout != 5 {
		t.Errorf("upstream timeouts: got %d/%d/%d, want 3/4/5",
			api.UpstreamDialTimeout, api.UpstreamTLSTimeout, api.UpstreamResponseHeaderTimeout)
	}
	if api.Name != "my-remote" {
		t.Errorf("Name: expected my-remote, got %s", api.Name)
	}
	if api.PackageType != "docker" {
		t.Errorf("PackageType: expected docker, got %s", api.PackageType)
	}
	if api.BaseURL != "https://registry.example.com" {
		t.Errorf("BaseURL: expected https://registry.example.com, got %s", api.BaseURL)
	}
	if api.Description != "A test remote" {
		t.Errorf("Description: expected 'A test remote', got %s", api.Description)
	}
	if api.Username != "user" {
		t.Errorf("Username: expected user, got %s", api.Username)
	}
	if api.Password != "pass" {
		t.Errorf("Password: expected pass, got %s", api.Password)
	}
	if api.ImmutableTTL != 86400 {
		t.Errorf("ImmutableTTL: expected 86400, got %d", api.ImmutableTTL)
	}
	if api.MutableTTL != 3600 {
		t.Errorf("MutableTTL: expected 3600, got %d", api.MutableTTL)
	}
	if !api.CheckMutable {
		t.Error("CheckMutable: expected true")
	}
	if len(api.Patterns) != 2 || api.Patterns[0] != "*.tar.gz" {
		t.Errorf("Patterns: expected [*.tar.gz *.whl], got %v", api.Patterns)
	}
	if len(api.Blocklist) != 1 || api.Blocklist[0] != "blocked/*" {
		t.Errorf("Blocklist: expected [blocked/*], got %v", api.Blocklist)
	}
	if len(api.MutablePatterns) != 1 || api.MutablePatterns[0] != "latest" {
		t.Errorf("MutablePatterns: expected [latest], got %v", api.MutablePatterns)
	}
	if len(api.ImmutablePatterns) != 1 || api.ImmutablePatterns[0] != "v*" {
		t.Errorf("ImmutablePatterns: expected [v*], got %v", api.ImmutablePatterns)
	}
	if !api.BanTagsEnabled {
		t.Error("BanTagsEnabled: expected true")
	}
	if len(api.BanTags) != 2 || api.BanTags[0] != "latest" {
		t.Errorf("BanTags: expected [latest dev], got %v", api.BanTags)
	}
	if !api.QuarantineEnabled {
		t.Error("QuarantineEnabled: expected true")
	}
	if api.QuarantineDays != 7 {
		t.Errorf("QuarantineDays: expected 7, got %d", api.QuarantineDays)
	}
	if api.StaleOnError {
		t.Error("StaleOnError: expected false")
	}
	if api.ReleasesRemote != "cdn-remote" {
		t.Errorf("ReleasesRemote: expected cdn-remote, got %s", api.ReleasesRemote)
	}
}

func TestModelToAPI_NullLists(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "generic"}

	model := remoteResourceModel{
		Name:              types.StringValue("minimal"),
		BaseURL:           types.StringValue("https://example.com"),
		Description:       types.StringValue(""),
		Username:          types.StringValue(""),
		Password:          types.StringValue(""),
		ImmutableTTL:      types.Int64Value(0),
		MutableTTL:        types.Int64Value(3600),
		CheckMutable:      types.BoolValue(true),
		Patterns:          types.ListNull(types.StringType),
		Blocklist:         types.ListNull(types.StringType),
		MutablePatterns:   types.ListNull(types.StringType),
		ImmutablePatterns: types.ListNull(types.StringType),
		BanTagsEnabled:    types.BoolValue(false),
		BanTags:           types.ListNull(types.StringType),
		QuarantineEnabled: types.BoolValue(false),
		QuarantineDays:    types.Int64Value(3),
		StaleOnError:      types.BoolValue(true),
		ReleasesRemote:    types.StringValue(""),
	}

	api := r.modelToAPI(ctx, model)

	if api.Patterns != nil {
		t.Errorf("Patterns: expected nil, got %v", api.Patterns)
	}
	if api.Blocklist != nil {
		t.Errorf("Blocklist: expected nil, got %v", api.Blocklist)
	}
	if api.MutablePatterns != nil {
		t.Errorf("MutablePatterns: expected nil, got %v", api.MutablePatterns)
	}
	if api.ImmutablePatterns != nil {
		t.Errorf("ImmutablePatterns: expected nil, got %v", api.ImmutablePatterns)
	}
	if api.BanTags != nil {
		t.Errorf("BanTags: expected nil, got %v", api.BanTags)
	}
}

func TestModelToAPI_PackageTypeFromResource(t *testing.T) {
	ctx := context.Background()
	for _, pkgType := range registeredRemoteKinds(t) {
		t.Run(pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			model := remoteResourceModel{
				Name:              types.StringValue("test"),
				BaseURL:           types.StringValue("https://example.com"),
				Description:       types.StringValue(""),
				Username:          types.StringValue(""),
				Password:          types.StringValue(""),
				ImmutableTTL:      types.Int64Value(0),
				MutableTTL:        types.Int64Value(0),
				CheckMutable:      types.BoolValue(false),
				Patterns:          types.ListNull(types.StringType),
				Blocklist:         types.ListNull(types.StringType),
				MutablePatterns:   types.ListNull(types.StringType),
				ImmutablePatterns: types.ListNull(types.StringType),
				BanTagsEnabled:    types.BoolValue(false),
				BanTags:           types.ListNull(types.StringType),
				QuarantineEnabled: types.BoolValue(false),
				QuarantineDays:    types.Int64Value(0),
				StaleOnError:      types.BoolValue(false),
				ReleasesRemote:    types.StringValue(""),
			}
			api := r.modelToAPI(ctx, model)
			if api.PackageType != pkgType {
				t.Errorf("expected package_type %s, got %s", pkgType, api.PackageType)
			}
		})
	}
}

func TestAPIToModel_FullFields(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "docker"}

	api := remoteAPI{
		Name:              "my-remote",
		PackageType:       "docker",
		BaseURL:           "https://registry.example.com",
		Description:       "A test remote",
		Username:          "user",
		Password:          "pass",
		ImmutableTTL:      86400,
		MutableTTL:        3600,
		CheckMutable:      true,
		Patterns:          []string{"*.tar.gz"},
		Blocklist:         []string{"blocked/*"},
		MutablePatterns:   []string{"latest"},
		ImmutablePatterns: []string{"v*"},
		BanTagsEnabled:    true,
		BanTags:           []string{"latest"},
		QuarantineEnabled: true,
		QuarantineDays:    7,
		StaleOnError:      false,
		ReleasesRemote:    "cdn-remote",
		ManagedBy:         "terraform",

		UpstreamDialTimeout:           3,
		UpstreamTLSTimeout:            4,
		UpstreamResponseHeaderTimeout: 5,
	}

	model := r.apiToModel(ctx, api)

	if model.UpstreamDialTimeout.ValueInt64() != 3 ||
		model.UpstreamTLSTimeout.ValueInt64() != 4 ||
		model.UpstreamResponseHeaderTimeout.ValueInt64() != 5 {
		t.Errorf("upstream timeouts: got %d/%d/%d, want 3/4/5",
			model.UpstreamDialTimeout.ValueInt64(),
			model.UpstreamTLSTimeout.ValueInt64(),
			model.UpstreamResponseHeaderTimeout.ValueInt64())
	}
	if model.Name.ValueString() != "my-remote" {
		t.Errorf("Name: expected my-remote, got %s", model.Name.ValueString())
	}
	if model.BaseURL.ValueString() != "https://registry.example.com" {
		t.Errorf("BaseURL: expected https://registry.example.com, got %s", model.BaseURL.ValueString())
	}
	if model.Description.ValueString() != "A test remote" {
		t.Errorf("Description: expected 'A test remote', got %s", model.Description.ValueString())
	}
	if model.Username.ValueString() != "user" {
		t.Errorf("Username: expected user, got %s", model.Username.ValueString())
	}
	if model.Password.ValueString() != "pass" {
		t.Errorf("Password: expected pass, got %s", model.Password.ValueString())
	}
	if model.ImmutableTTL.ValueInt64() != 86400 {
		t.Errorf("ImmutableTTL: expected 86400, got %d", model.ImmutableTTL.ValueInt64())
	}
	if model.MutableTTL.ValueInt64() != 3600 {
		t.Errorf("MutableTTL: expected 3600, got %d", model.MutableTTL.ValueInt64())
	}
	if !model.CheckMutable.ValueBool() {
		t.Error("CheckMutable: expected true")
	}
	if !model.QuarantineEnabled.ValueBool() {
		t.Error("QuarantineEnabled: expected true")
	}
	if model.QuarantineDays.ValueInt64() != 7 {
		t.Errorf("QuarantineDays: expected 7, got %d", model.QuarantineDays.ValueInt64())
	}
	if model.StaleOnError.ValueBool() {
		t.Error("StaleOnError: expected false")
	}
	if !model.BanTagsEnabled.ValueBool() {
		t.Error("BanTagsEnabled: expected true")
	}
	if model.ReleasesRemote.ValueString() != "cdn-remote" {
		t.Errorf("ReleasesRemote: expected cdn-remote, got %s", model.ReleasesRemote.ValueString())
	}

	// Verify list fields via round-trip
	patterns := listToStrings(ctx, model.Patterns)
	if len(patterns) != 1 || patterns[0] != "*.tar.gz" {
		t.Errorf("Patterns: expected [*.tar.gz], got %v", patterns)
	}
	blocklist := listToStrings(ctx, model.Blocklist)
	if len(blocklist) != 1 || blocklist[0] != "blocked/*" {
		t.Errorf("Blocklist: expected [blocked/*], got %v", blocklist)
	}
	banTags := listToStrings(ctx, model.BanTags)
	if len(banTags) != 1 || banTags[0] != "latest" {
		t.Errorf("BanTags: expected [latest], got %v", banTags)
	}
}

func TestAPIToModel_EmptyLists(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "generic"}

	api := remoteAPI{
		Name:        "minimal",
		PackageType: "generic",
		BaseURL:     "https://example.com",
		// All lists are nil/empty
	}

	model := r.apiToModel(ctx, api)

	if !model.Patterns.IsNull() {
		t.Errorf("Patterns: expected null for nil input, got %v", model.Patterns)
	}
	if !model.Blocklist.IsNull() {
		t.Errorf("Blocklist: expected null for nil input, got %v", model.Blocklist)
	}
	if !model.MutablePatterns.IsNull() {
		t.Errorf("MutablePatterns: expected null for nil input, got %v", model.MutablePatterns)
	}
	if !model.ImmutablePatterns.IsNull() {
		t.Errorf("ImmutablePatterns: expected null for nil input, got %v", model.ImmutablePatterns)
	}
	if !model.BanTags.IsNull() {
		t.Errorf("BanTags: expected null for nil input, got %v", model.BanTags)
	}
}

func TestModelToAPI_RoundTrip(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "helm"}

	original := remoteAPI{
		Name:              "helm-remote",
		PackageType:       "helm",
		BaseURL:           "https://charts.example.com",
		Description:       "Helm chart mirror",
		Username:          "helmuser",
		Password:          "helmpass",
		ImmutableTTL:      172800,
		MutableTTL:        7200,
		CheckMutable:      true,
		Patterns:          []string{"stable/*", "incubator/*"},
		Blocklist:         []string{"deprecated/*"},
		MutablePatterns:   []string{"latest"},
		ImmutablePatterns: []string{"v1.*"},
		BanTagsEnabled:    false,
		BanTags:           nil,
		QuarantineEnabled: false,
		QuarantineDays:    3,
		StaleOnError:      true,
		ReleasesRemote:    "",

		UpstreamDialTimeout:           5,
		UpstreamTLSTimeout:            0,
		UpstreamResponseHeaderTimeout: 45,
	}

	// API -> Model -> API round-trip
	model := r.apiToModel(ctx, original)
	result := r.modelToAPI(ctx, model)

	if result.UpstreamDialTimeout != original.UpstreamDialTimeout ||
		result.UpstreamTLSTimeout != original.UpstreamTLSTimeout ||
		result.UpstreamResponseHeaderTimeout != original.UpstreamResponseHeaderTimeout {
		t.Errorf("upstream timeouts round-trip: got %d/%d/%d, want %d/%d/%d",
			result.UpstreamDialTimeout, result.UpstreamTLSTimeout, result.UpstreamResponseHeaderTimeout,
			original.UpstreamDialTimeout, original.UpstreamTLSTimeout, original.UpstreamResponseHeaderTimeout)
	}

	if result.Name != original.Name {
		t.Errorf("Name: expected %s, got %s", original.Name, result.Name)
	}
	if result.PackageType != original.PackageType {
		t.Errorf("PackageType: expected %s, got %s", original.PackageType, result.PackageType)
	}
	if result.BaseURL != original.BaseURL {
		t.Errorf("BaseURL: expected %s, got %s", original.BaseURL, result.BaseURL)
	}
	if result.Description != original.Description {
		t.Errorf("Description: expected %s, got %s", original.Description, result.Description)
	}
	if result.ImmutableTTL != original.ImmutableTTL {
		t.Errorf("ImmutableTTL: expected %d, got %d", original.ImmutableTTL, result.ImmutableTTL)
	}
	if result.MutableTTL != original.MutableTTL {
		t.Errorf("MutableTTL: expected %d, got %d", original.MutableTTL, result.MutableTTL)
	}
	if result.CheckMutable != original.CheckMutable {
		t.Errorf("CheckMutable: expected %v, got %v", original.CheckMutable, result.CheckMutable)
	}
	if len(result.Patterns) != len(original.Patterns) {
		t.Errorf("Patterns length: expected %d, got %d", len(original.Patterns), len(result.Patterns))
	}
	for i := range original.Patterns {
		if result.Patterns[i] != original.Patterns[i] {
			t.Errorf("Patterns[%d]: expected %s, got %s", i, original.Patterns[i], result.Patterns[i])
		}
	}
	if result.QuarantineDays != original.QuarantineDays {
		t.Errorf("QuarantineDays: expected %d, got %d", original.QuarantineDays, result.QuarantineDays)
	}
	if result.StaleOnError != original.StaleOnError {
		t.Errorf("StaleOnError: expected %v, got %v", original.StaleOnError, result.StaleOnError)
	}
}

func TestRemoteResource_Metadata(t *testing.T) {
	for _, pkgType := range registeredRemoteKinds(t) {
		t.Run(pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			req := resource.MetadataRequest{ProviderTypeName: "artifactapi"}
			var resp resource.MetadataResponse
			r.Metadata(context.Background(), req, &resp)
			if expected := "artifactapi_remote_" + pkgType; resp.TypeName != expected {
				t.Errorf("expected %s, got %s", expected, resp.TypeName)
			}
		})
	}
}

func registeredRemoteKinds(t *testing.T) []string {
	t.Helper()
	var kinds []string
	for _, f := range resourceRegistry {
		if rr, ok := f().(*remoteResource); ok {
			kinds = append(kinds, rr.packageType)
		}
	}
	if len(kinds) == 0 {
		t.Fatal("no remote kinds registered")
	}
	return kinds
}

func TestModelToAPI_GitHubRPM(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "github_rpm"}

	model := remoteResourceModel{
		Name:           types.StringValue("acme-tools"),
		BaseURL:        types.StringValue("https://api.github.com/repos/acme/tools"),
		ReleasesRemote: types.StringValue("github"),
		MutableTTL:     types.Int64Value(3600),
		Patterns:       stringsToList(ctx, []string{`.*\.x86_64\.rpm$`}),
	}

	api := r.modelToAPI(ctx, model)

	if api.PackageType != "github_rpm" {
		t.Errorf("PackageType: expected github_rpm, got %s", api.PackageType)
	}
	if api.BaseURL != "https://api.github.com/repos/acme/tools" {
		t.Errorf("BaseURL: got %s", api.BaseURL)
	}
	if api.ReleasesRemote != "github" {
		t.Errorf("ReleasesRemote: expected github, got %s", api.ReleasesRemote)
	}
	if len(api.Patterns) != 1 || api.Patterns[0] != `.*\.x86_64\.rpm$` {
		t.Errorf("Patterns: got %v", api.Patterns)
	}
}

func TestModelToAPI_GitHubDeb(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "github_deb"}

	model := remoteResourceModel{
		Name:           types.StringValue("acme-tools"),
		BaseURL:        types.StringValue("https://api.github.com/repos/acme/tools"),
		ReleasesRemote: types.StringValue("github"),
		MutableTTL:     types.Int64Value(3600),
		Patterns:       stringsToList(ctx, []string{`.*_amd64\.deb$`}),
	}

	api := r.modelToAPI(ctx, model)

	if api.PackageType != "github_deb" {
		t.Errorf("PackageType: expected github_deb, got %s", api.PackageType)
	}
	if api.BaseURL != "https://api.github.com/repos/acme/tools" {
		t.Errorf("BaseURL: got %s", api.BaseURL)
	}
	if api.ReleasesRemote != "github" {
		t.Errorf("ReleasesRemote: expected github, got %s", api.ReleasesRemote)
	}
	if len(api.Patterns) != 1 || api.Patterns[0] != `.*_amd64\.deb$` {
		t.Errorf("Patterns: got %v", api.Patterns)
	}
}

func TestRemoteResource_Schema(t *testing.T) {
	r := &remoteResource{packageType: "docker"}
	req := resource.SchemaRequest{}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), req, &resp)

	expectedAttrs := []string{
		"name", "base_url", "description", "username", "password",
		"immutable_ttl", "mutable_ttl", "check_mutable",
		"patterns", "blocklist", "mutable_patterns", "immutable_patterns",
		"ban_tags_enabled", "ban_tags",
		"quarantine_enabled", "quarantine_days",
		"stale_on_error", "releases_remote",
		"upstream_dial_timeout", "upstream_tls_timeout", "upstream_response_header_timeout",
	}

	for _, attr := range expectedAttrs {
		if _, ok := resp.Schema.Attributes[attr]; !ok {
			t.Errorf("missing expected attribute: %s", attr)
		}
	}
}

func TestModelToAPI_Mirrorlist(t *testing.T) {
	ctx := context.Background()
	mirrors := []string{"https://mirror-a.example.com/rpm", "https://mirror-b.example.com/rpm"}

	for _, pkgType := range []string{"rpm", "deb", "alpine"} {
		t.Run(pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			model := remoteResourceModel{
				Name:       types.StringValue("mirror-remote"),
				BaseURL:    types.StringValue("https://primary.example.com"),
				Mirrorlist: stringsToList(ctx, mirrors),
			}
			api := r.modelToAPI(ctx, model)
			if len(api.Mirrorlist) != 2 || api.Mirrorlist[0] != mirrors[0] || api.Mirrorlist[1] != mirrors[1] {
				t.Errorf("Mirrorlist: expected %v, got %v", mirrors, api.Mirrorlist)
			}
		})
	}
}

func TestModelToAPI_MirrorlistNull(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "rpm"}
	model := remoteResourceModel{
		Name:       types.StringValue("no-mirror"),
		BaseURL:    types.StringValue("https://primary.example.com"),
		Mirrorlist: types.ListNull(types.StringType),
	}
	api := r.modelToAPI(ctx, model)
	if api.Mirrorlist != nil {
		t.Errorf("Mirrorlist: expected nil (omitted) for null list, got %v", api.Mirrorlist)
	}
}

func TestAPIToModel_Mirrorlist(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "rpm"}
	mirrors := []string{"https://mirror-a.example.com/rpm", "https://mirror-b.example.com/rpm"}

	// Round-trip: mirrorlist survives API -> Model -> API without churn.
	api := remoteAPI{Name: "rt", PackageType: "rpm", BaseURL: "https://primary.example.com", Mirrorlist: mirrors}
	model := r.apiToModel(ctx, api)
	got := listToStrings(ctx, model.Mirrorlist)
	if len(got) != 2 || got[0] != mirrors[0] || got[1] != mirrors[1] {
		t.Errorf("Mirrorlist round-trip: expected %v, got %v", mirrors, got)
	}

	// nil mirrorlist maps to a null list (not empty) to avoid perpetual diff.
	empty := r.apiToModel(ctx, remoteAPI{Name: "e", PackageType: "rpm", BaseURL: "https://x"})
	if !empty.Mirrorlist.IsNull() {
		t.Errorf("Mirrorlist: expected null for nil input, got %v", empty.Mirrorlist)
	}
}

func TestRemoteResource_SchemaHasMirrorlist(t *testing.T) {
	r := &remoteResource{packageType: "rpm"}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	if _, ok := resp.Schema.Attributes["mirrorlist"]; !ok {
		t.Fatal("missing mirrorlist attribute in schema")
	}
}

// mirrorlistConfig builds a tfsdk.Config for the remote schema with every
// attribute null except mirrorlist, which is set to the given values (or null
// when values is nil).
func mirrorlistConfig(ctx context.Context, t *testing.T, r *remoteResource, values []string) tfsdk.Config {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	objType := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, at := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(at, nil)
	}
	if values != nil {
		elems := make([]tftypes.Value, len(values))
		for i, v := range values {
			elems[i] = tftypes.NewValue(tftypes.String, v)
		}
		attrs["mirrorlist"] = tftypes.NewValue(objType.AttributeTypes["mirrorlist"], elems)
	}
	return tfsdk.Config{Schema: resp.Schema, Raw: tftypes.NewValue(objType, attrs)}
}

func TestValidateConfig_Mirrorlist(t *testing.T) {
	ctx := context.Background()
	mirrors := []string{"https://mirror.example.com"}

	// Supported types accept mirrorlist.
	for _, pkgType := range []string{"rpm", "deb", "alpine"} {
		t.Run("allowed/"+pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: mirrorlistConfig(ctx, t, r, mirrors)}, &resp)
			if resp.Diagnostics.HasError() {
				t.Errorf("unexpected error for %s: %v", pkgType, resp.Diagnostics.Errors())
			}
		})
	}

	// Unsupported types reject a set mirrorlist.
	for _, pkgType := range []string{"docker", "pypi", "helm", "generic"} {
		t.Run("rejected/"+pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: mirrorlistConfig(ctx, t, r, mirrors)}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Errorf("expected error setting mirrorlist on %s remote", pkgType)
			}
		})
	}

	// A null mirrorlist is fine on any type.
	t.Run("null-on-docker", func(t *testing.T) {
		r := &remoteResource{packageType: "docker"}
		var resp resource.ValidateConfigResponse
		r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: mirrorlistConfig(ctx, t, r, nil)}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("unexpected error for null mirrorlist on docker: %v", resp.Diagnostics.Errors())
		}
	})
}

func TestModelToAPI_MirrorStrategy(t *testing.T) {
	ctx := context.Background()

	for _, pkgType := range []string{"rpm", "deb", "alpine"} {
		t.Run(pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			model := remoteResourceModel{
				Name:           types.StringValue("strategy-remote"),
				BaseURL:        types.StringValue("https://primary.example.com"),
				MirrorStrategy: types.StringValue("least_conn"),
			}
			api := r.modelToAPI(ctx, model)
			if api.MirrorStrategy != "least_conn" {
				t.Errorf("MirrorStrategy: expected least_conn, got %q", api.MirrorStrategy)
			}
		})
	}
}

func TestModelToAPI_MirrorStrategyNull(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "rpm"}
	model := remoteResourceModel{
		Name:           types.StringValue("no-strategy"),
		BaseURL:        types.StringValue("https://primary.example.com"),
		MirrorStrategy: types.StringNull(),
	}
	api := r.modelToAPI(ctx, model)
	if api.MirrorStrategy != "" {
		t.Errorf("MirrorStrategy: expected \"\" (omitted) for null, got %q", api.MirrorStrategy)
	}
}

func TestAPIToModel_MirrorStrategy(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "rpm"}

	// Round-trip: mirror_strategy survives API -> Model -> API without churn.
	api := remoteAPI{Name: "rt", PackageType: "rpm", BaseURL: "https://primary.example.com", MirrorStrategy: "least_conn"}
	model := r.apiToModel(ctx, api)
	if model.MirrorStrategy.ValueString() != "least_conn" {
		t.Errorf("MirrorStrategy round-trip: expected least_conn, got %q", model.MirrorStrategy.ValueString())
	}
	if got := r.modelToAPI(ctx, model); got.MirrorStrategy != "least_conn" {
		t.Errorf("MirrorStrategy round-trip back to API: expected least_conn, got %q", got.MirrorStrategy)
	}

	// The refresh/GET path: the API stores mirror_strategy NOT NULL DEFAULT
	// 'round_robin' and always returns it, even when the config omitted it.
	// Read must keep round_robin in state (not collapse to null) so that a null
	// config — which the Computed+Default schema resolves to round_robin —
	// produces no post-apply diff. This is the perpetual-churn regression guard.
	getResp := r.apiToModel(ctx, remoteAPI{Name: "g", PackageType: "rpm", BaseURL: "https://x", MirrorStrategy: "round_robin"})
	if getResp.MirrorStrategy.IsNull() {
		t.Fatal("MirrorStrategy: GET returning round_robin must not map to null (would churn every plan)")
	}
	if getResp.MirrorStrategy.ValueString() != "round_robin" {
		t.Errorf("MirrorStrategy: expected round_robin from GET, got %q", getResp.MirrorStrategy.ValueString())
	}

	// A create response that omits the field settles to the server default so a
	// Computed+Default (round_robin) attribute does not raise inconsistent-result.
	empty := r.apiToModel(ctx, remoteAPI{Name: "e", PackageType: "rpm", BaseURL: "https://x"})
	if empty.MirrorStrategy.ValueString() != "round_robin" {
		t.Errorf("MirrorStrategy: expected round_robin default for empty input, got %q", empty.MirrorStrategy.ValueString())
	}
}

func TestRemoteResource_SchemaHasMirrorStrategy(t *testing.T) {
	r := &remoteResource{packageType: "rpm"}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)
	attr, ok := resp.Schema.Attributes["mirror_strategy"]
	if !ok {
		t.Fatal("missing mirror_strategy attribute in schema")
	}
	// Must be Computed (with a server-default) so an API-defaulted round_robin
	// can live in state while the config is null, without a perpetual diff.
	if !attr.IsComputed() {
		t.Error("mirror_strategy must be Computed to hold the API's round_robin default without churn")
	}
	if !attr.IsOptional() {
		t.Error("mirror_strategy must remain Optional so users can set least_conn")
	}
}

// mirrorStrategyConfig builds a tfsdk.Config for the remote schema with every
// attribute null except mirror_strategy, which is set to the given value (or
// null when value is "").
func mirrorStrategyConfig(ctx context.Context, t *testing.T, r *remoteResource, value string) tfsdk.Config {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	objType := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, at := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(at, nil)
	}
	if value != "" {
		attrs["mirror_strategy"] = tftypes.NewValue(tftypes.String, value)
	}
	return tfsdk.Config{Schema: resp.Schema, Raw: tftypes.NewValue(objType, attrs)}
}

func TestValidateConfig_MirrorStrategy(t *testing.T) {
	ctx := context.Background()

	// Supported types accept a valid mirror_strategy.
	for _, pkgType := range []string{"rpm", "deb", "alpine"} {
		t.Run("allowed/"+pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: mirrorStrategyConfig(ctx, t, r, "least_conn")}, &resp)
			if resp.Diagnostics.HasError() {
				t.Errorf("unexpected error for %s: %v", pkgType, resp.Diagnostics.Errors())
			}
		})
	}

	// Unsupported types reject a set mirror_strategy.
	for _, pkgType := range []string{"docker", "pypi", "helm", "generic"} {
		t.Run("rejected/"+pkgType, func(t *testing.T) {
			r := &remoteResource{packageType: pkgType}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: mirrorStrategyConfig(ctx, t, r, "round_robin")}, &resp)
			if !resp.Diagnostics.HasError() {
				t.Errorf("expected error setting mirror_strategy on %s remote", pkgType)
			}
		})
	}

	// An invalid enum value is rejected even on a supported type.
	t.Run("invalid-value-on-rpm", func(t *testing.T) {
		r := &remoteResource{packageType: "rpm"}
		var resp resource.ValidateConfigResponse
		r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: mirrorStrategyConfig(ctx, t, r, "bogus")}, &resp)
		if !resp.Diagnostics.HasError() {
			t.Error("expected error for invalid mirror_strategy value on rpm")
		}
	})

	// A null mirror_strategy is fine on any type.
	t.Run("null-on-docker", func(t *testing.T) {
		r := &remoteResource{packageType: "docker"}
		var resp resource.ValidateConfigResponse
		r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: mirrorStrategyConfig(ctx, t, r, "")}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("unexpected error for null mirror_strategy on docker: %v", resp.Diagnostics.Errors())
		}
	})
}

func TestRemoteResource_SchemaCacheSyncFields(t *testing.T) {
	r := &remoteResource{packageType: "github_rpm"}
	var resp resource.SchemaResponse
	r.Schema(context.Background(), resource.SchemaRequest{}, &resp)

	for _, name := range []string{"serve_stale", "cache_repodata", "sync_interval"} {
		attr, ok := resp.Schema.Attributes[name]
		if !ok {
			t.Fatalf("missing %s attribute in schema", name)
		}
		if !attr.IsOptional() || !attr.IsComputed() {
			t.Errorf("%s must be Optional+Computed so the API default never churns", name)
		}
	}

	ctx := context.Background()
	for _, name := range []string{"serve_stale", "cache_repodata"} {
		var d defaults.BoolResponse
		resp.Schema.Attributes[name].(schema.BoolAttribute).Default.DefaultBool(ctx, defaults.BoolRequest{}, &d)
		if d.PlanValue.ValueBool() {
			t.Errorf("%s: expected default false", name)
		}
	}
	var d defaults.Int64Response
	resp.Schema.Attributes["sync_interval"].(schema.Int64Attribute).Default.DefaultInt64(ctx, defaults.Int64Request{}, &d)
	if d.PlanValue.ValueInt64() != 0 {
		t.Errorf("sync_interval: expected default 0, got %d", d.PlanValue.ValueInt64())
	}
}

func TestRemoteCacheSyncFields_RoundTrip(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "github_rpm"}

	model := r.apiToModel(ctx, remoteAPI{
		Name: "gh", PackageType: "github_rpm", BaseURL: "https://api.github.com/repos/acme/tools",
		ServeStale: true, CacheRepodata: true, SyncInterval: 900,
	})
	if !model.ServeStale.ValueBool() || !model.CacheRepodata.ValueBool() || model.SyncInterval.ValueInt64() != 900 {
		t.Errorf("apiToModel: got serve_stale=%v cache_repodata=%v sync_interval=%d",
			model.ServeStale, model.CacheRepodata, model.SyncInterval)
	}

	api := r.modelToAPI(ctx, model)
	if !api.ServeStale || !api.CacheRepodata || api.SyncInterval != 900 {
		t.Errorf("modelToAPI: got serve_stale=%v cache_repodata=%v sync_interval=%d",
			api.ServeStale, api.CacheRepodata, api.SyncInterval)
	}

	// The PUT is a full replace, so false/0 must be sent explicitly, not omitted.
	body, err := json.Marshal(r.modelToAPI(ctx, r.apiToModel(ctx, remoteAPI{Name: "z", PackageType: "github_rpm"})))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{`"serve_stale":false`, `"cache_repodata":false`, `"sync_interval":0`} {
		if !strings.Contains(string(body), key) {
			t.Errorf("request body missing %s: %s", key, body)
		}
	}
}

// remoteConfig builds a tfsdk.Config for the remote schema with every
// attribute null except those in set.
func remoteConfig(ctx context.Context, t *testing.T, r *remoteResource, set map[string]tftypes.Value) tfsdk.Config {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	objType := resp.Schema.Type().TerraformType(ctx).(tftypes.Object)

	attrs := make(map[string]tftypes.Value, len(objType.AttributeTypes))
	for name, at := range objType.AttributeTypes {
		attrs[name] = tftypes.NewValue(at, nil)
	}
	for name, v := range set {
		attrs[name] = v
	}
	return tfsdk.Config{Schema: resp.Schema, Raw: tftypes.NewValue(objType, attrs)}
}

func TestValidateConfig_CacheRepodata(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		pkgType string
		value   bool
		wantErr bool
	}{
		{"github_rpm", true, false},
		{"github_rpm", false, false},
		{"github_deb", true, true},
		{"github_alpine", true, true},
		{"rpm", true, true},
		{"docker", true, true},
		{"github_deb", false, false},
		{"rpm", false, false},
		{"docker", false, false},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s/%v", tc.pkgType, tc.value), func(t *testing.T) {
			r := &remoteResource{packageType: tc.pkgType}
			set := map[string]tftypes.Value{"cache_repodata": tftypes.NewValue(tftypes.Bool, tc.value)}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: remoteConfig(ctx, t, r, set)}, &resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Errorf("wantErr=%v, got %v", tc.wantErr, resp.Diagnostics.Errors())
			}
		})
	}
}

func TestValidateConfig_SyncInterval(t *testing.T) {
	ctx := context.Background()
	cases := []struct {
		pkgType string
		value   int64
		wantErr bool
	}{
		{"github_rpm", 0, false},
		{"github_deb", 3600, false},
		{"github_alpine", maxSyncInterval, false},
		{"github_rpm", -1, true},
		{"github_rpm", maxSyncInterval + 1, true},
		{"rpm", 3600, true},
		{"docker", 1, true},
		{"rpm", 0, false},
		{"docker", 0, false},
		{"docker", -1, true},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%s/%d", tc.pkgType, tc.value), func(t *testing.T) {
			r := &remoteResource{packageType: tc.pkgType}
			set := map[string]tftypes.Value{"sync_interval": tftypes.NewValue(tftypes.Number, tc.value)}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: remoteConfig(ctx, t, r, set)}, &resp)
			if resp.Diagnostics.HasError() != tc.wantErr {
				t.Errorf("wantErr=%v, got %v", tc.wantErr, resp.Diagnostics.Errors())
			}
		})
	}

	t.Run("null-on-docker", func(t *testing.T) {
		r := &remoteResource{packageType: "docker"}
		var resp resource.ValidateConfigResponse
		r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: remoteConfig(ctx, t, r, nil)}, &resp)
		if resp.Diagnostics.HasError() {
			t.Errorf("unexpected error for unset cache/sync fields on docker: %v", resp.Diagnostics.Errors())
		}
	})
}

func TestGithubApp_RemoteRoundTrip(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "github_rpm"}
	m := r.apiToModel(ctx, remoteAPI{Name: "acme-tools", BaseURL: "https://api.github.com/repos/acme/tools", GithubApp: "acme"})
	if m.GithubApp.ValueString() != "acme" {
		t.Fatalf("apiToModel github_app: got %v", m.GithubApp)
	}
	api := r.modelToAPI(ctx, m)
	body, err := json.Marshal(api)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"github_app":"acme"`) {
		t.Errorf("request body must carry github_app: %s", body)
	}

	api.GithubApp = ""
	body, _ = json.Marshal(api)
	if strings.Contains(string(body), "github_app") {
		t.Errorf("empty github_app must be omitted: %s", body)
	}
	if got := r.apiToModel(ctx, remoteAPI{}).GithubApp; got.IsNull() || got.ValueString() != "" {
		t.Errorf("absent github_app must read back as the empty default, got %v", got)
	}
}

func TestValidateConfig_GithubApp(t *testing.T) {
	ctx := context.Background()
	str := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
	cases := []struct {
		pkgType string
		set     map[string]tftypes.Value
		errs    int
	}{
		{"github_rpm", map[string]tftypes.Value{"github_app": str("acme")}, 0},
		{"github_deb", map[string]tftypes.Value{"github_app": str("acme")}, 0},
		{"github_alpine", map[string]tftypes.Value{"github_app": str("acme")}, 0},
		{"vcs", map[string]tftypes.Value{"github_app": str("acme")}, 0},
		{"generic", map[string]tftypes.Value{"github_app": str("acme")}, 0},
		{"generic", map[string]tftypes.Value{"github_app": tftypes.NewValue(tftypes.String, tftypes.UnknownValue), "password": str("tok")}, 0},
		{"generic", map[string]tftypes.Value{"github_app": str(""), "password": str("tok")}, 0},
		{"generic", map[string]tftypes.Value{"github_app": str("acme"), "username": str(""), "password": str("")}, 0},
		{"docker", map[string]tftypes.Value{"github_app": str("acme")}, 1},
		{"rpm", map[string]tftypes.Value{"github_app": str("acme")}, 1},
		{"vcs", map[string]tftypes.Value{"github_app": str("acme"), "password": str("tok")}, 1},
		{"github_rpm", map[string]tftypes.Value{"github_app": str("acme"), "username": str("u"), "password": str("p")}, 2},
		{"docker", map[string]tftypes.Value{"github_app": str("acme"), "username": str("u")}, 2},
	}
	for i, tc := range cases {
		t.Run(fmt.Sprintf("%d-%s", i, tc.pkgType), func(t *testing.T) {
			r := &remoteResource{packageType: tc.pkgType}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: remoteConfig(ctx, t, r, tc.set)}, &resp)
			if got := resp.Diagnostics.ErrorsCount(); got != tc.errs {
				t.Errorf("expected %d errors, got %v", tc.errs, resp.Diagnostics.Errors())
			}
		})
	}
}

// fakeRemotes mimics /api/v2/remotes: POST creates, PUT is a full replace.
type fakeRemotes struct {
	mu      sync.Mutex
	remotes map[string]map[string]any
	puts    []map[string]any
}

func (f *fakeRemotes) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	var body map[string]any
	if r.Method == http.MethodPost || r.Method == http.MethodPut {
		b, _ := io.ReadAll(r.Body)
		if err := json.Unmarshal(b, &body); err != nil {
			http.Error(w, "invalid json", http.StatusBadRequest)
			return
		}
	}
	name := strings.TrimPrefix(strings.TrimPrefix(r.URL.Path, "/api/v2/remotes"), "/")
	switch r.Method {
	case http.MethodPost:
		name, _ = body["name"].(string)
	case http.MethodPut:
		f.puts = append(f.puts, body)
		body["name"] = name
	case http.MethodGet:
		body = f.remotes[name]
		if body == nil {
			http.NotFound(w, r)
			return
		}
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	f.remotes[name] = body
	_ = json.NewEncoder(w).Encode(body)
}

func TestGithubApp_RemoteUnsetClearsIt(t *testing.T) {
	fake := &fakeRemotes{remotes: map[string]map[string]any{}}
	h := newResourceHarness(t, fake, "artifactapi_remote_generic", newRemoteResource("generic"))
	base := map[string]any{"name": "gh", "base_url": "https://github.com"}
	withApp := maps.Clone(base)
	withApp["github_app"] = "x"

	state := h.converge(h.null(), h.config(withApp))
	if h.str(state, "github_app") != "x" {
		t.Fatalf("github_app must be set after create: %s", h.str(state, "github_app"))
	}

	state = h.converge(state, h.config(base))
	fake.mu.Lock()
	put := fake.puts[len(fake.puts)-1]
	fake.mu.Unlock()
	if v, ok := put["github_app"]; ok && v != "" {
		t.Errorf("removing github_app must clear it in the full-replace PUT: %v", put)
	}
	if h.str(state, "github_app") != "" {
		t.Errorf("github_app must be empty after removal, got %q", h.str(state, "github_app"))
	}
}

func TestVaultCredentialsPath_RemoteRoundTrip(t *testing.T) {
	ctx := context.Background()
	r := &remoteResource{packageType: "docker"}
	m := r.apiToModel(ctx, remoteAPI{Name: "dockerhub", BaseURL: "https://registry-1.docker.io", VaultCredentialsPath: "kv/data/artifactapi/dockerhub"})
	if m.VaultCredentialsPath.ValueString() != "kv/data/artifactapi/dockerhub" {
		t.Fatalf("apiToModel vault_credentials_path: got %v", m.VaultCredentialsPath)
	}
	body, err := json.Marshal(r.modelToAPI(ctx, m))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"vault_credentials_path":"kv/data/artifactapi/dockerhub"`) {
		t.Errorf("request body must carry vault_credentials_path: %s", body)
	}
	if got := r.apiToModel(ctx, remoteAPI{}).VaultCredentialsPath; got.IsNull() || got.ValueString() != "" {
		t.Errorf("absent vault_credentials_path must read back as the empty default, got %v", got)
	}
}

func TestValidateConfig_VaultCredentialsPath(t *testing.T) {
	ctx := context.Background()
	str := func(s string) tftypes.Value { return tftypes.NewValue(tftypes.String, s) }
	cases := []struct {
		name string
		set  map[string]tftypes.Value
		errs int
	}{
		{"kv2 data path", map[string]tftypes.Value{"vault_credentials_path": str("kv/data/artifactapi/dockerhub")}, 0},
		{"kv1 path", map[string]tftypes.Value{"vault_credentials_path": str("secret/dockerhub")}, 0},
		{"empty", map[string]tftypes.Value{"vault_credentials_path": str("")}, 0},
		{"unknown", map[string]tftypes.Value{"vault_credentials_path": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}, 0},
		{"with static creds", map[string]tftypes.Value{"vault_credentials_path": str("kv/data/x"), "username": str("u"), "password": str("p")}, 0},
		{"leading slash", map[string]tftypes.Value{"vault_credentials_path": str("/kv/data/x")}, 1},
		{"traversal", map[string]tftypes.Value{"vault_credentials_path": str("kv/data/../x")}, 1},
		{"trailing slash", map[string]tftypes.Value{"vault_credentials_path": str("kv/data/x/")}, 1},
		{"query", map[string]tftypes.Value{"vault_credentials_path": str("kv/data/x?version=1")}, 1},
		{"space", map[string]tftypes.Value{"vault_credentials_path": str("kv/data/a b")}, 1},
		{"sys mount", map[string]tftypes.Value{"vault_credentials_path": str("sys/mounts")}, 1},
		{"cubbyhole mount", map[string]tftypes.Value{"vault_credentials_path": str("cubbyhole/x")}, 1},
		{"kv2 metadata", map[string]tftypes.Value{"vault_credentials_path": str("kv/metadata/x")}, 1},
		{"with github_app", map[string]tftypes.Value{"vault_credentials_path": str("kv/data/x"), "github_app": str("acme")}, 2},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := &remoteResource{packageType: "docker"}
			var resp resource.ValidateConfigResponse
			r.ValidateConfig(ctx, resource.ValidateConfigRequest{Config: remoteConfig(ctx, t, r, tc.set)}, &resp)
			if got := resp.Diagnostics.ErrorsCount(); got != tc.errs {
				t.Errorf("expected %d errors, got %v", tc.errs, resp.Diagnostics.Errors())
			}
		})
	}
}

func TestVaultCredentialsPath_RemoteUpdateAndClear(t *testing.T) {
	fake := &fakeRemotes{remotes: map[string]map[string]any{}}
	h := newResourceHarness(t, fake, "artifactapi_remote_docker", newRemoteResource("docker"))
	base := map[string]any{"name": "dockerhub", "base_url": "https://registry-1.docker.io"}
	withPath := func(p string) map[string]any {
		c := maps.Clone(base)
		c["vault_credentials_path"] = p
		return c
	}
	lastPut := func() map[string]any {
		fake.mu.Lock()
		defer fake.mu.Unlock()
		return fake.puts[len(fake.puts)-1]
	}

	state := h.converge(h.null(), h.config(withPath("kv/data/artifactapi/dockerhub")))
	if got := h.str(state, "vault_credentials_path"); got != "kv/data/artifactapi/dockerhub" {
		t.Fatalf("vault_credentials_path must be set after create, got %q", got)
	}

	state = h.converge(state, h.config(withPath("kv/data/artifactapi/dockerhub-ro")))
	if v := lastPut()["vault_credentials_path"]; v != "kv/data/artifactapi/dockerhub-ro" {
		t.Errorf("update must send the new vault_credentials_path, got %v", v)
	}
	if got := h.str(state, "vault_credentials_path"); got != "kv/data/artifactapi/dockerhub-ro" {
		t.Errorf("vault_credentials_path must be updated, got %q", got)
	}

	state = h.converge(state, h.config(base))
	if v, ok := lastPut()["vault_credentials_path"]; ok && v != "" {
		t.Errorf("removing vault_credentials_path must clear it in the full-replace PUT: %v", v)
	}
	if got := h.str(state, "vault_credentials_path"); got != "" {
		t.Errorf("vault_credentials_path must be empty after removal, got %q", got)
	}
}
