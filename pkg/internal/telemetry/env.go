package telemetry

import (
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/Snowflake-Labs/terraform-provider-snowflake/pkg/internal/oswrapper"
)

type envLookup func(name string) (string, bool)

type ciEnvironment string

const (
	CIEnvironmentUnknown            ciEnvironment = "UNKNOWN"
	CIEnvironmentLocal              ciEnvironment = "LOCAL"
	CIEnvironmentSFGitHubAction     ciEnvironment = "SF_GITHUB_ACTION"
	CIEnvironmentGitHubActions      ciEnvironment = "GITHUB_ACTIONS"
	CIEnvironmentGitLabCI           ciEnvironment = "GITLAB_CI"
	CIEnvironmentCircleCI           ciEnvironment = "CIRCLECI"
	CIEnvironmentJenkins            ciEnvironment = "JENKINS"
	CIEnvironmentAzureDevOps        ciEnvironment = "AZURE_DEVOPS"
	CIEnvironmentBitbucketPipelines ciEnvironment = "BITBUCKET_PIPELINES"
	CIEnvironmentAWSCodeBuild       ciEnvironment = "AWS_CODEBUILD"
	CIEnvironmentTeamCity           ciEnvironment = "TEAMCITY"
	CIEnvironmentBuildkite          ciEnvironment = "BUILDKITE"
	CIEnvironmentTravisCI           ciEnvironment = "TRAVIS_CI"
	CIEnvironmentSpacelift          ciEnvironment = "SPACELIFT"
	CIEnvironmentScalr              ciEnvironment = "SCALR"
	CIEnvironmentEnv0               ciEnvironment = "ENV0"
	CIEnvironmentAtlantis           ciEnvironment = "ATLANTIS"
	CIEnvironmentTFC                ciEnvironment = "TFC"
)

type agentEnvironment string

const (
	AgentEnvironmentUnknown     agentEnvironment = "UNKNOWN"
	AgentEnvironmentCortex      agentEnvironment = "CORTEX"
	AgentEnvironmentCursor      agentEnvironment = "CURSOR"
	AgentEnvironmentClaudeCode  agentEnvironment = "CLAUDE_CODE"
	AgentEnvironmentGeminiCLI   agentEnvironment = "GEMINI_CLI"
	AgentEnvironmentOpenCode    agentEnvironment = "OPENCODE"
	AgentEnvironmentCodex       agentEnvironment = "CODEX"
	AgentEnvironmentGrok        agentEnvironment = "GROK"
	AgentEnvironmentCowork      agentEnvironment = "COWORK"
	AgentEnvironmentCopilotCLI  agentEnvironment = "COPILOT_CLI"
	AgentEnvironmentKimi        agentEnvironment = "KIMI"
	AgentEnvironmentCline       agentEnvironment = "CLINE"
	AgentEnvironmentAntigravity agentEnvironment = "ANTIGRAVITY"
	AgentEnvironmentAugmentCLI  agentEnvironment = "AUGMENT_CLI"
	AgentEnvironmentGoose       agentEnvironment = "GOOSE"
	AgentEnvironmentJunie       agentEnvironment = "JUNIE"
	AgentEnvironmentPi          agentEnvironment = "PI"
	AgentEnvironmentKiro        agentEnvironment = "KIRO"
	AgentEnvironmentOpenClaw    agentEnvironment = "OPENCLAW"
	AgentEnvironmentOther       agentEnvironment = "OTHER"
)

type terraformHost string

const (
	TerraformHostTerraform terraformHost = "terraform"
	TerraformHostTFC       terraformHost = "tfc"
	TerraformHostPulumi    terraformHost = "pulumi"
)

func present(lookup envLookup, name string) bool {
	_, ok := lookup(name)
	return ok
}

// truthy accepts everything strconv.ParseBool does (1, t, T, TRUE, true, True, ...),
// extended with the "yes" and "on" spellings used by some agent runtimes.
func truthy(lookup envLookup, name string) bool {
	v, ok := lookup(name)
	if !ok {
		return false
	}
	v = strings.TrimSpace(v)
	if slices.Contains([]string{"yes", "on"}, strings.ToLower(v)) {
		return true
	}
	parsed, err := strconv.ParseBool(v)
	return err == nil && parsed
}

var cortexTelemetryTokenRegexp = regexp.MustCompile(`^[a-z0-9][a-z0-9_-]*$`)

const cortexTelemetryTokenMaxLength = 64

// cortexTelemetryToken mirrors SnowCLI's _sanitize_cortex_telemetry_token: host-set values are trimmed
// and lowercased, anything that is not an identifier becomes empty, and the length is capped at 64.
func cortexTelemetryToken(lookup envLookup, name string) string {
	v, _ := lookup(name)
	v = strings.ToLower(strings.TrimSpace(v))
	if !cortexTelemetryTokenRegexp.MatchString(v) {
		return ""
	}
	return v[:min(len(v), cortexTelemetryTokenMaxLength)]
}

func cortexClientSurface(lookup envLookup) string {
	return cortexTelemetryToken(lookup, "CORTEX_CODE_CLIENT_SURFACE")
}

func cortexTerminalLauncher(lookup envLookup) string {
	return cortexTelemetryToken(lookup, "CORTEX_TERMINAL_LAUNCHER_SOURCE")
}

func anyPresent(lookup envLookup, names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return present(lookup, name) })
}

// isSet is true when the variable exists and is not blank. Unlike present, a variable exported
// with an empty value does not count, so it can't make a human session look like an agent.
func isSet(lookup envLookup, name string) bool {
	v, _ := lookup(name)
	return strings.TrimSpace(v) != ""
}

func anySet(lookup envLookup, names ...string) bool {
	return slices.ContainsFunc(names, func(name string) bool { return isSet(lookup, name) })
}

// envEquals compares the trimmed value exactly. truthy is too lenient for variables where only one
// value marks an agent (e.g. GROK_AGENT, whose other values name an agent definition, not a terminal).
func envEquals(lookup envLookup, name string, want string) bool {
	v, _ := lookup(name)
	return strings.TrimSpace(v) == want
}

// detectCIEnvironment is based on Snowflake CLI's classifier
// (https://github.com/snowflakedb/snowflake-cli/blob/main/src/snowflake/cli/_app/telemetry.py),
// extended with Terraform-specific CIs.
func detectCIEnvironment(lookup envLookup) ciEnvironment {
	switch {
	// https://github.com/snowflakedb/snowflake-actions/blob/main/scripts/setup-environment.sh
	case present(lookup, "SF_GITHUB_ACTION"):
		return CIEnvironmentSFGitHubAction
	// https://docs.github.com/en/actions/reference/workflows-and-actions/variables
	case present(lookup, "GITHUB_ACTIONS"):
		return CIEnvironmentGitHubActions
	// https://docs.gitlab.com/ci/variables/predefined_variables/
	case present(lookup, "GITLAB_CI"):
		return CIEnvironmentGitLabCI
	// https://circleci.com/docs/reference/variables/
	case present(lookup, "CIRCLECI"):
		return CIEnvironmentCircleCI
	// https://www.jenkins.io/doc/book/pipeline/jenkinsfile/#using-environment-variables
	case anyPresent(lookup, "JENKINS_URL", "HUDSON_URL"):
		return CIEnvironmentJenkins
	// https://learn.microsoft.com/en-us/azure/devops/pipelines/build/variables
	case present(lookup, "TF_BUILD"):
		return CIEnvironmentAzureDevOps
	// https://support.atlassian.com/bitbucket-cloud/docs/variables-and-secrets/
	case present(lookup, "BITBUCKET_BUILD_NUMBER"):
		return CIEnvironmentBitbucketPipelines
	// https://docs.aws.amazon.com/codebuild/latest/userguide/build-env-ref-env-vars.html
	case present(lookup, "CODEBUILD_BUILD_ID"):
		return CIEnvironmentAWSCodeBuild
	// https://www.jetbrains.com/help/teamcity/predefined-build-parameters.html
	case present(lookup, "TEAMCITY_VERSION"):
		return CIEnvironmentTeamCity
	// https://buildkite.com/docs/pipelines/configure/environment-variables
	case present(lookup, "BUILDKITE"):
		return CIEnvironmentBuildkite
	// https://docs.travis-ci.com/user/environment-variables/
	case present(lookup, "TRAVIS"):
		return CIEnvironmentTravisCI
	// https://docs.spacelift.io/concepts/configuration/environment
	case anyPresent(lookup, "TF_VAR_spacelift_run_id", "TF_VAR_spacelift_stack_id"):
		return CIEnvironmentSpacelift
	// https://docs.scalr.io/docs/variables
	case anyPresent(lookup, "SCALR_RUN_ID", "SCALR_WORKSPACE_ID"):
		return CIEnvironmentScalr
	// https://docs.envzero.com/guides/admin-guide/custom-flows
	case anyPresent(lookup, "ENV0_ENVIRONMENT_ID", "ENV0_PROJECT_ID"):
		return CIEnvironmentEnv0
	// https://www.runatlantis.io/docs/custom-workflows
	case present(lookup, "ATLANTIS_TERRAFORM_VERSION"):
		return CIEnvironmentAtlantis
	// https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/run-environment
	case present(lookup, "TFC_RUN_ID"):
		return CIEnvironmentTFC
	default:
		return CIEnvironmentLocal
	}
}

// detectAgentEnvironment mirrors SnowCLI's _AGENT_RULES (first match wins, so more specific rules come first).
// https://github.com/snowflakedb/snowflake-cli/blob/main/src/snowflake/cli/_app/telemetry.py (agent logic as of 0eb34d66e)
//
// Only signals set by the agent itself decide the agent. Signals that human sessions can carry too are
// deliberately not used: CURSOR_TRACE_ID, CLAUDE_CODE_SESSION_ID, REPL_ID, COPILOT_MODEL, COPILOT_ALLOW_ALL,
// GOOSE_PROVIDER, JUNIE_DATA.
//
// Differences from SnowCLI:
//   - Devin (the /opt/.devin marker file) is not detected, as it needs a file system read.
//   - KIRO ignores SnowCLI's "stdout is not a TTY" condition, because the provider runs as a Terraform plugin
//     with piped stdout, so it would always hold. A person running Terraform in a Kiro terminal counts as KIRO.
//   - truthy also accepts the strconv.ParseBool spellings and surrounding whitespace.
func detectAgentEnvironment(lookup envLookup) agentEnvironment {
	claudeCode := truthy(lookup, "CLAUDECODE") || isSet(lookup, "CLAUDE_CODE")

	switch {
	// https://github.com/snowflakedb/snowflake-cli/blob/main/src/snowflake/cli/_app/telemetry.py
	case present(lookup, "CORTEX_SESSION_ID") || truthy(lookup, "COCO_AGENT") ||
		cortexClientSurface(lookup) != "" || cortexTerminalLauncher(lookup) != "":
		return AgentEnvironmentCortex
	// https://cursor.com/docs/agent/tools/terminal
	case truthy(lookup, "CURSOR_AGENT") || envEquals(lookup, "CURSOR_EXTENSION_HOST_ROLE", "agent-exec"):
		return AgentEnvironmentCursor
	// Before Claude Code: Grok sessions also carry Claude Code variables.
	// Other GROK_AGENT values name an agent definition, not a terminal.
	case envEquals(lookup, "GROK_AGENT", "1") || anySet(lookup, "GROK_PLUGIN_ROOT", "GROK_PLUGIN_DATA"):
		return AgentEnvironmentGrok
	// Before Claude Code, which it builds on.
	case isSet(lookup, "CLAUDE_CODE_IS_COWORK") && claudeCode:
		return AgentEnvironmentCowork
	// https://code.claude.com/docs/en/env-vars
	case claudeCode:
		return AgentEnvironmentClaudeCode
	// https://github.com/google-gemini/gemini-cli/blob/main/packages/core/src/services/shellExecutionService.ts
	case truthy(lookup, "GEMINI_CLI"):
		return AgentEnvironmentGeminiCLI
	// https://github.com/sst/opencode/blob/dev/packages/opencode/src/index.ts
	case truthy(lookup, "OPENCODE") || isSet(lookup, "OPENCODE_CLIENT"):
		return AgentEnvironmentOpenCode
	// https://developers.openai.com/codex/environment-variables
	case present(lookup, "CODEX_API_KEY") ||
		anySet(lookup, "CODEX_SANDBOX", "CODEX_CI", "CODEX_THREAD_ID", "CODEX_SANDBOX_NETWORK_DISABLED"):
		return AgentEnvironmentCodex
	case truthy(lookup, "COPILOT_CLI"):
		return AgentEnvironmentCopilotCLI
	case isSet(lookup, "KIMI_PLUGIN_ROOT"):
		return AgentEnvironmentKimi
	case isSet(lookup, "CLINE_ACTIVE"):
		return AgentEnvironmentCline
	case anySet(lookup, "ANTIGRAVITY_AGENT", "ANTIGRAVITY_CLI_ALIAS"):
		return AgentEnvironmentAntigravity
	case isSet(lookup, "AUGMENT_AGENT"):
		return AgentEnvironmentAugmentCLI
	case envEquals(lookup, "GOOSE_TERMINAL", "1"):
		return AgentEnvironmentGoose
	case isSet(lookup, "JUNIE_SHIM_PATH"):
		return AgentEnvironmentJunie
	case pathContainsPiAgent(lookup):
		return AgentEnvironmentPi
	case kiroTerminal(lookup):
		return AgentEnvironmentKiro
	case isSet(lookup, "OPENCLAW_SHELL"):
		return AgentEnvironmentOpenClaw
	// Generic standard for custom agents: any tool can set AI_AGENT to its name.
	// Only the fixed value OTHER is reported, as the raw name is free text and would make telemetry unbounded.
	case isSet(lookup, "AI_AGENT"):
		return AgentEnvironmentOther
	default:
		return AgentEnvironmentUnknown
	}
}

// pathContainsPiAgent detects the Pi agent, which puts its ~/.pi/agent directory on PATH.
func pathContainsPiAgent(lookup envLookup) bool {
	path, _ := lookup("PATH")
	return strings.Contains(path, ".pi/agent") || strings.Contains(path, `.pi\agent`)
}

func kiroTerminal(lookup envLookup) bool {
	termProgram, _ := lookup("TERM_PROGRAM")
	return strings.Contains(strings.ToLower(termProgram), "kiro")
}

func detectTerraformHost(lookup envLookup) terraformHost {
	switch {
	// https://github.com/pulumi/pulumi/blob/master/sdk/go/pulumi/run.go
	case present(lookup, "PULUMI_PROJECT"):
		return TerraformHostPulumi
	// https://developer.hashicorp.com/terraform/cloud-docs/workspaces/run/run-environment
	case present(lookup, "TFC_RUN_ID"):
		return TerraformHostTFC
	default:
		return TerraformHostTerraform
	}
}

func detectCIEnvironmentFromOS() ciEnvironment {
	return detectCIEnvironment(oswrapper.LookupEnv)
}

func detectAgentEnvironmentFromOS() agentEnvironment {
	return detectAgentEnvironment(oswrapper.LookupEnv)
}

func detectTerraformHostFromOS() terraformHost {
	return detectTerraformHost(oswrapper.LookupEnv)
}

func cortexClientSurfaceFromOS() string {
	return cortexClientSurface(oswrapper.LookupEnv)
}

func cortexTerminalLauncherFromOS() string {
	return cortexTerminalLauncher(oswrapper.LookupEnv)
}
