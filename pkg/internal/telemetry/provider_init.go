package telemetry

import (
	"context"
	"runtime"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/collections"
	internalprovider "github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/provider"
)

func EmitProviderInit(ctx context.Context, providerCtx *internalprovider.Context) {
	if providerCtx == nil {
		return
	}
	emit(ctx, providerCtx.Client, typeProviderInit, providerCtx.SpanID, providerInitFields(providerCtx))
}

func providerInitFields(providerCtx *internalprovider.Context) map[string]string {
	authType := "UNKNOWN"
	if providerCtx.Client != nil {
		if cfg := providerCtx.Client.GetConfig(); cfg != nil {
			authType = cfg.Authenticator.String()
		}
	}
	return map[string]string{
		"experimental_features_enabled":           collections.SortedJoinStrings(providerCtx.Experiments.UserEnabled(), ","),
		"experimental_features_disabled":          collections.SortedJoinStrings(providerCtx.Experiments.UserDisabled(), ","),
		"experimental_features_effective_enabled": collections.SortedJoinStrings(providerCtx.Experiments.EffectiveEnabled(), ","),
		"preview_features_enabled":                collections.SortedJoinStrings(providerCtx.EnabledFeatures, ","),
		"os":                                      runtime.GOOS,
		"arch":                                    runtime.GOARCH,
		"ci_environment":                          string(detectCIEnvironmentFromOS()),
		"agent_environment":                       string(detectAgentEnvironmentFromOS()),
		"cortex_client_surface":                   cortexClientSurfaceFromOS(),
		"cortex_terminal_launcher":                cortexTerminalLauncherFromOS(),
		"auth_type":                               authType,
		"terraform_host":                          string(detectTerraformHostFromOS()),
	}
}
