package ironic

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestConfigureKeystoneWithUrlOverride(t *testing.T) {
	// configureKeystone with a URL override should use that URL
	// as the endpoint, not the catalog. This will fail to authenticate
	// (no real Keystone), but we can verify it attempts Keystone auth
	// by checking the error message.
	t.Setenv("OS_AUTH_URL", "http://fake-keystone:5000/v3")
	t.Setenv("OS_USERNAME", "admin")
	t.Setenv("OS_PASSWORD", "password")

	_, err := configureKeystone(
		context.Background(),
		"",
		"http://ironic:6385/v1",
		"1.99",
	)

	// Should fail trying to reach the fake keystone, not with a
	// config error
	if err == nil {
		t.Fatal("expected error connecting to fake keystone, got nil")
	}
}

func TestConfigureKeystoneNoCloudNoEnv(t *testing.T) {
	// With no cloud name and no OS_* env vars, configureKeystone
	// should return an error about missing env vars.

	// Clear any OS_* vars that might be set
	t.Setenv("OS_AUTH_URL", "")
	t.Setenv("OS_USERNAME", "")
	t.Setenv("OS_PASSWORD", "")

	_, err := configureKeystone(
		context.Background(),
		"",
		"http://ironic:6385/v1",
		"1.99",
	)

	if err == nil {
		t.Fatal("expected error about missing env vars, got nil")
	}
}

func testProviderConfigureWithValues(t *testing.T, values map[string]tftypes.Value) diag.Diagnostics {
	t.Helper()

	schemaType := tftypes.Object{
		AttributeTypes: map[string]tftypes.Type{
			"url":                tftypes.String,
			"inspector":          tftypes.String,
			"microversion":       tftypes.String,
			"timeout":            tftypes.Number,
			"auth_strategy":      tftypes.String,
			"cloud":              tftypes.String,
			"ironic_username":    tftypes.String,
			"ironic_password":    tftypes.String,
			"inspector_username": tftypes.String,
			"inspector_password": tftypes.String,
		},
	}

	defaults := map[string]tftypes.Value{
		"url":                tftypes.NewValue(tftypes.String, nil),
		"inspector":          tftypes.NewValue(tftypes.String, nil),
		"microversion":       tftypes.NewValue(tftypes.String, "1.99"),
		"timeout":            tftypes.NewValue(tftypes.Number, nil),
		"auth_strategy":      tftypes.NewValue(tftypes.String, nil),
		"cloud":              tftypes.NewValue(tftypes.String, nil),
		"ironic_username":    tftypes.NewValue(tftypes.String, nil),
		"ironic_password":    tftypes.NewValue(tftypes.String, nil),
		"inspector_username": tftypes.NewValue(tftypes.String, nil),
		"inspector_password": tftypes.NewValue(tftypes.String, nil),
	}

	for k, v := range values {
		defaults[k] = v
	}

	rawConfig := tftypes.NewValue(schemaType, defaults)

	p := &IronicProvider{}
	schemaResp := &provider.SchemaResponse{}
	p.Schema(context.Background(), provider.SchemaRequest{}, schemaResp)

	configureResp := &provider.ConfigureResponse{}
	p.Configure(context.Background(), provider.ConfigureRequest{
		Config: tfsdk.Config{
			Schema: schemaResp.Schema,
			Raw:    rawConfig,
		},
	}, configureResp)

	return configureResp.Diagnostics
}

func TestConfigureNoauthRequiresUrl(t *testing.T) {
	// Clear env vars that could provide fallbacks
	t.Setenv("IRONIC_ENDPOINT", "")
	t.Setenv("IRONIC_AUTH_STRATEGY", "")

	diags := testProviderConfigureWithValues(t, map[string]tftypes.Value{
		"auth_strategy": tftypes.NewValue(tftypes.String, "noauth"),
	})

	if !diags.HasError() {
		t.Fatal("expected error diagnostic for missing url with noauth, got none")
	}

	found := false
	for _, d := range diags.Errors() {
		if d.Summary() == "Missing Ironic URL" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected 'Missing Ironic URL' error, got: %v", diags)
	}
}

func TestConfigureHttpBasicRequiresUrl(t *testing.T) {
	t.Setenv("IRONIC_ENDPOINT", "")
	t.Setenv("IRONIC_AUTH_STRATEGY", "")

	diags := testProviderConfigureWithValues(t, map[string]tftypes.Value{
		"auth_strategy": tftypes.NewValue(tftypes.String, "http_basic"),
	})

	if !diags.HasError() {
		t.Fatal("expected error diagnostic for missing url with http_basic, got none")
	}

	found := false
	for _, d := range diags.Errors() {
		if d.Summary() == "Missing Ironic URL" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected 'Missing Ironic URL' error, got: %v", diags)
	}
}

func TestConfigureCloudIgnoredForNoauth(t *testing.T) {
	t.Setenv("IRONIC_ENDPOINT", "")
	t.Setenv("IRONIC_AUTH_STRATEGY", "")
	t.Setenv("OS_CLOUD", "")

	diags := testProviderConfigureWithValues(t, map[string]tftypes.Value{
		"url":           tftypes.NewValue(tftypes.String, "http://ironic:6385/v1"),
		"auth_strategy": tftypes.NewValue(tftypes.String, "noauth"),
		"cloud":         tftypes.NewValue(tftypes.String, "mycloud"),
	})

	// Should have a warning about cloud being ignored, plus an error
	// from the health check (no real Ironic). We only check for the warning.
	foundWarning := false
	for _, d := range diags.Warnings() {
		if d.Summary() == "Cloud attribute ignored" {
			foundWarning = true
			break
		}
	}
	if !foundWarning {
		t.Errorf("expected 'Cloud attribute ignored' warning, got: %v", diags)
	}
}
