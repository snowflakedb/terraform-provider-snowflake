package telemetry

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func lookupFromMap(env map[string]string) envLookup {
	return func(name string) (string, bool) {
		v, ok := env[name]
		return v, ok
	}
}

func Test_detectCIEnvironment(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want ciEnvironment
	}{
		{name: "local with empty env", env: nil, want: CIEnvironmentLocal},
		{name: "SF_GITHUB_ACTION", env: map[string]string{"SF_GITHUB_ACTION": "1"}, want: CIEnvironmentSFGitHubAction},
		{name: "GITHUB_ACTIONS", env: map[string]string{"GITHUB_ACTIONS": "true"}, want: CIEnvironmentGitHubActions},
		{name: "SF_GITHUB_ACTION wins over GITHUB_ACTIONS", env: map[string]string{"SF_GITHUB_ACTION": "1", "GITHUB_ACTIONS": "true"}, want: CIEnvironmentSFGitHubAction},
		{name: "GITLAB_CI", env: map[string]string{"GITLAB_CI": "true"}, want: CIEnvironmentGitLabCI},
		{name: "CIRCLECI", env: map[string]string{"CIRCLECI": "true"}, want: CIEnvironmentCircleCI},
		{name: "JENKINS via JENKINS_URL", env: map[string]string{"JENKINS_URL": "http://jenkins"}, want: CIEnvironmentJenkins},
		{name: "AZURE_DEVOPS via TF_BUILD", env: map[string]string{"TF_BUILD": "True"}, want: CIEnvironmentAzureDevOps},
		{name: "BITBUCKET_PIPELINES", env: map[string]string{"BITBUCKET_BUILD_NUMBER": "1"}, want: CIEnvironmentBitbucketPipelines},
		{name: "AWS_CODEBUILD", env: map[string]string{"CODEBUILD_BUILD_ID": "id"}, want: CIEnvironmentAWSCodeBuild},
		{name: "TEAMCITY", env: map[string]string{"TEAMCITY_VERSION": "2024"}, want: CIEnvironmentTeamCity},
		{name: "BUILDKITE", env: map[string]string{"BUILDKITE": "true"}, want: CIEnvironmentBuildkite},
		{name: "TRAVIS_CI", env: map[string]string{"TRAVIS": "true"}, want: CIEnvironmentTravisCI},
		{name: "SPACELIFT before UNKNOWN_CI", env: map[string]string{"CI": "true", "TF_VAR_spacelift_run_id": "1"}, want: CIEnvironmentSpacelift},
		{name: "SCALR", env: map[string]string{"SCALR_RUN_ID": "1"}, want: CIEnvironmentScalr},
		{name: "ENV0", env: map[string]string{"ENV0_ENVIRONMENT_ID": "1"}, want: CIEnvironmentEnv0},
		{name: "ATLANTIS", env: map[string]string{"ATLANTIS_TERRAFORM_VERSION": "1.9"}, want: CIEnvironmentAtlantis},
		{name: "TFC before UNKNOWN_CI", env: map[string]string{"CI": "true", "TFC_RUN_ID": "run-1"}, want: CIEnvironmentTFC},
		{name: "empty map is local", env: map[string]string{}, want: CIEnvironmentLocal},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := detectCIEnvironment(lookupFromMap(tc.env))
			require.Equal(t, tc.want, got)
		})
	}
}

func Test_detectAgentEnvironment(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want agentEnvironment
	}{
		{name: "unknown", env: nil, want: AgentEnvironmentUnknown},
		{name: "CORTEX via CORTEX_SESSION_ID", env: map[string]string{"CORTEX_SESSION_ID": "abc"}, want: AgentEnvironmentCortex},
		{name: "CORTEX via COCO_AGENT", env: map[string]string{"COCO_AGENT": "1"}, want: AgentEnvironmentCortex},
		{name: "CURSOR", env: map[string]string{"CURSOR_AGENT": "1"}, want: AgentEnvironmentCursor},
		{name: "CURSOR ignores non-truthy", env: map[string]string{"CURSOR_AGENT": "0"}, want: AgentEnvironmentUnknown},
		{name: "CURSOR ignores unparsable value", env: map[string]string{"CURSOR_AGENT": "maybe"}, want: AgentEnvironmentUnknown},
		{name: "CURSOR accepts ParseBool spellings", env: map[string]string{"CURSOR_AGENT": "T"}, want: AgentEnvironmentCursor},
		{name: "CURSOR accepts TRUE", env: map[string]string{"CURSOR_AGENT": "TRUE"}, want: AgentEnvironmentCursor},
		{name: "CURSOR accepts padded value", env: map[string]string{"CURSOR_AGENT": " True "}, want: AgentEnvironmentCursor},
		{name: "CLAUDE_CODE", env: map[string]string{"CLAUDECODE": "true"}, want: AgentEnvironmentClaudeCode},
		{name: "GEMINI_CLI", env: map[string]string{"GEMINI_CLI": "yes"}, want: AgentEnvironmentGeminiCLI},
		{name: "OPENCODE", env: map[string]string{"OPENCODE": "on"}, want: AgentEnvironmentOpenCode},
		{name: "CODEX presence only", env: map[string]string{"CODEX_API_KEY": "secret"}, want: AgentEnvironmentCodex},
		{name: "CORTEX wins over CURSOR", env: map[string]string{"CORTEX_SESSION_ID": "abc", "CURSOR_AGENT": "1"}, want: AgentEnvironmentCortex},

		// CORTEX
		{name: "CORTEX via empty CORTEX_SESSION_ID", env: map[string]string{"CORTEX_SESSION_ID": ""}, want: AgentEnvironmentCortex},
		{name: "CORTEX ignores non-truthy COCO_AGENT", env: map[string]string{"COCO_AGENT": "0"}, want: AgentEnvironmentUnknown},
		{name: "CORTEX via client surface", env: map[string]string{"CORTEX_CODE_CLIENT_SURFACE": "coco_cli"}, want: AgentEnvironmentCortex},
		{name: "CORTEX via terminal launcher", env: map[string]string{"CORTEX_TERMINAL_LAUNCHER_SOURCE": "vscode"}, want: AgentEnvironmentCortex},
		{name: "CORTEX ignores empty client surface", env: map[string]string{"CORTEX_CODE_CLIENT_SURFACE": " "}, want: AgentEnvironmentUnknown},
		{name: "CORTEX ignores invalid client surface", env: map[string]string{"CORTEX_CODE_CLIENT_SURFACE": "bad token!"}, want: AgentEnvironmentUnknown},
		{name: "CORTEX ignores invalid terminal launcher", env: map[string]string{"CORTEX_TERMINAL_LAUNCHER_SOURCE": "-vscode"}, want: AgentEnvironmentUnknown},

		// CURSOR
		{name: "CURSOR via agent-exec", env: map[string]string{"CURSOR_EXTENSION_HOST_ROLE": "agent-exec"}, want: AgentEnvironmentCursor},
		{name: "CURSOR ignores other host role", env: map[string]string{"CURSOR_EXTENSION_HOST_ROLE": "user"}, want: AgentEnvironmentUnknown},
		{name: "CURSOR ignores IDE terminal", env: map[string]string{"CURSOR_TRACE_ID": "abc"}, want: AgentEnvironmentUnknown},

		// GROK, COWORK, CLAUDE_CODE
		{name: "GROK via GROK_AGENT=1", env: map[string]string{"GROK_AGENT": "1"}, want: AgentEnvironmentGrok},
		{name: "GROK ignores agent definition name", env: map[string]string{"GROK_AGENT": "planner"}, want: AgentEnvironmentUnknown},
		{name: "GROK ignores GROK_AGENT=true", env: map[string]string{"GROK_AGENT": "true"}, want: AgentEnvironmentUnknown},
		{name: "GROK via plugin root", env: map[string]string{"GROK_PLUGIN_ROOT": "/x"}, want: AgentEnvironmentGrok},
		{name: "GROK via plugin data", env: map[string]string{"GROK_PLUGIN_DATA": "/x"}, want: AgentEnvironmentGrok},
		{name: "GROK wins over CLAUDECODE", env: map[string]string{"GROK_AGENT": "1", "CLAUDECODE": "1"}, want: AgentEnvironmentGrok},
		{name: "CLAUDE_CODE via CLAUDE_CODE", env: map[string]string{"CLAUDE_CODE": "1"}, want: AgentEnvironmentClaudeCode},
		{name: "CLAUDE_CODE ignores empty CLAUDE_CODE", env: map[string]string{"CLAUDE_CODE": ""}, want: AgentEnvironmentUnknown},
		{name: "CLAUDE_CODE ignores session id only", env: map[string]string{"CLAUDE_CODE_SESSION_ID": "abc"}, want: AgentEnvironmentUnknown},
		{name: "COWORK", env: map[string]string{"CLAUDE_CODE_IS_COWORK": "1", "CLAUDECODE": "1"}, want: AgentEnvironmentCowork},
		{name: "COWORK via CLAUDE_CODE", env: map[string]string{"CLAUDE_CODE_IS_COWORK": "1", "CLAUDE_CODE": "1"}, want: AgentEnvironmentCowork},
		{name: "COWORK flag alone is not an agent", env: map[string]string{"CLAUDE_CODE_IS_COWORK": "1"}, want: AgentEnvironmentUnknown},

		// OPENCODE, CODEX
		{name: "OPENCODE via client", env: map[string]string{"OPENCODE_CLIENT": "cli"}, want: AgentEnvironmentOpenCode},
		{name: "CODEX via sandbox", env: map[string]string{"CODEX_SANDBOX": "seatbelt"}, want: AgentEnvironmentCodex},
		{name: "CODEX via CI", env: map[string]string{"CODEX_CI": "1"}, want: AgentEnvironmentCodex},
		{name: "CODEX via thread id", env: map[string]string{"CODEX_THREAD_ID": "abc"}, want: AgentEnvironmentCodex},
		{name: "CODEX via network disabled", env: map[string]string{"CODEX_SANDBOX_NETWORK_DISABLED": "1"}, want: AgentEnvironmentCodex},
		{name: "CODEX ignores empty sandbox", env: map[string]string{"CODEX_SANDBOX": ""}, want: AgentEnvironmentUnknown},
		{name: "CLAUDE_CODE wins over CODEX", env: map[string]string{"CLAUDECODE": "1", "CODEX_CI": "1"}, want: AgentEnvironmentClaudeCode},

		// The rest
		{name: "COPILOT_CLI", env: map[string]string{"COPILOT_CLI": "1"}, want: AgentEnvironmentCopilotCLI},
		{name: "COPILOT_CLI ignores user settings", env: map[string]string{"COPILOT_MODEL": "gpt", "COPILOT_ALLOW_ALL": "true"}, want: AgentEnvironmentUnknown},
		{name: "KIMI", env: map[string]string{"KIMI_PLUGIN_ROOT": "/x"}, want: AgentEnvironmentKimi},
		{name: "CLINE", env: map[string]string{"CLINE_ACTIVE": "true"}, want: AgentEnvironmentCline},
		{name: "ANTIGRAVITY via agent", env: map[string]string{"ANTIGRAVITY_AGENT": "1"}, want: AgentEnvironmentAntigravity},
		{name: "ANTIGRAVITY via CLI alias", env: map[string]string{"ANTIGRAVITY_CLI_ALIAS": "agy"}, want: AgentEnvironmentAntigravity},
		{name: "AUGMENT_CLI", env: map[string]string{"AUGMENT_AGENT": "1"}, want: AgentEnvironmentAugmentCLI},
		{name: "GOOSE", env: map[string]string{"GOOSE_TERMINAL": "1"}, want: AgentEnvironmentGoose},
		{name: "GOOSE ignores GOOSE_TERMINAL=0", env: map[string]string{"GOOSE_TERMINAL": "0"}, want: AgentEnvironmentUnknown},
		{name: "GOOSE ignores provider setting", env: map[string]string{"GOOSE_PROVIDER": "openai"}, want: AgentEnvironmentUnknown},
		{name: "JUNIE", env: map[string]string{"JUNIE_SHIM_PATH": "/x"}, want: AgentEnvironmentJunie},
		{name: "JUNIE ignores data setting", env: map[string]string{"JUNIE_DATA": "/x"}, want: AgentEnvironmentUnknown},
		{name: "PI on unix PATH", env: map[string]string{"PATH": "/usr/bin:/home/u/.pi/agent/bin"}, want: AgentEnvironmentPi},
		{name: "PI on windows PATH", env: map[string]string{"PATH": `C:\Windows;C:\Users\u\.pi\agent\bin`}, want: AgentEnvironmentPi},
		{name: "PI ignores unrelated PATH", env: map[string]string{"PATH": "/usr/bin:/home/u/.pip/bin"}, want: AgentEnvironmentUnknown},
		{name: "KIRO", env: map[string]string{"TERM_PROGRAM": "Kiro"}, want: AgentEnvironmentKiro},
		{name: "KIRO ignores other terminals", env: map[string]string{"TERM_PROGRAM": "vscode"}, want: AgentEnvironmentUnknown},
		{name: "OPENCLAW", env: map[string]string{"OPENCLAW_SHELL": "exec"}, want: AgentEnvironmentOpenClaw},
		{name: "OTHER via AI_AGENT", env: map[string]string{"AI_AGENT": "my-agent"}, want: AgentEnvironmentOther},
		{name: "OTHER ignores empty AI_AGENT", env: map[string]string{"AI_AGENT": ""}, want: AgentEnvironmentUnknown},
		{name: "specific agent wins over AI_AGENT", env: map[string]string{"AI_AGENT": "my-agent", "OPENCLAW_SHELL": "exec"}, want: AgentEnvironmentOpenClaw},
		{name: "ignores REPL_ID", env: map[string]string{"REPL_ID": "abc"}, want: AgentEnvironmentUnknown},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := detectAgentEnvironment(lookupFromMap(tc.env))
			require.Equal(t, tc.want, got)
		})
	}
}

func Test_detectTerraformHost(t *testing.T) {
	tests := []struct {
		name string
		env  map[string]string
		want terraformHost
	}{
		{name: "terraform default", env: nil, want: TerraformHostTerraform},
		{name: "pulumi", env: map[string]string{"PULUMI_PROJECT": "proj"}, want: TerraformHostPulumi},
		{name: "tfc", env: map[string]string{"TFC_RUN_ID": "run-1"}, want: TerraformHostTFC},
		{name: "pulumi wins over tfc", env: map[string]string{"PULUMI_PROJECT": "proj", "TFC_RUN_ID": "run-1"}, want: TerraformHostPulumi},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := detectTerraformHost(lookupFromMap(tc.env))
			require.Equal(t, tc.want, got)
		})
	}
}

func Test_cortexTelemetryToken(t *testing.T) {
	tests := []struct {
		name  string
		value string
		set   bool
		want  string
	}{
		{name: "unset", want: ""},
		{name: "plain", value: "coco_cli", set: true, want: "coco_cli"},
		{name: "lowercased and trimmed", value: "  Coco_Desktop ", set: true, want: "coco_desktop"},
		{name: "with dash", value: "coco-snowsight", set: true, want: "coco-snowsight"},
		{name: "empty", value: "", set: true, want: ""},
		{name: "starts with underscore", value: "_coco", set: true, want: ""},
		{name: "contains space", value: "bad token", set: true, want: ""},
		{name: "contains special character", value: "bad token!", set: true, want: ""},
		{name: "capped at 64 characters", value: strings.Repeat("a", 100), set: true, want: strings.Repeat("a", 64)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{}
			if tc.set {
				env["CORTEX_CODE_CLIENT_SURFACE"] = tc.value
			}
			require.Equal(t, tc.want, cortexClientSurface(lookupFromMap(env)))
		})
	}

	t.Run("terminal launcher reads its own variable", func(t *testing.T) {
		env := map[string]string{"CORTEX_CODE_CLIENT_SURFACE": "coco_cli", "CORTEX_TERMINAL_LAUNCHER_SOURCE": "vscode"}
		require.Equal(t, "vscode", cortexTerminalLauncher(lookupFromMap(env)))
		require.Equal(t, "coco_cli", cortexClientSurface(lookupFromMap(env)))
	})
}
