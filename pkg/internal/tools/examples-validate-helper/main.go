package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/hashicorp/hcl/v2"
	"github.com/hashicorp/hcl/v2/hclsyntax"
)

// This helper runs `terraform validate` on the Terraform examples (./examples) without modifying them.
//
// The examples are documentation snippets, not complete configurations, so they cannot be validated as they are:
//   - Many of them declare the same address more than once (e.g. different variants of the same resource), which
//     Terraform rejects while loading the configuration (before any schema validation takes place).
//   - Some of them refer to objects that are not part of the example (resources, variables).
//   - The provider documentation example has its own terraform block.
//
// To work around this, every example file is split into the smallest number of temporary modules that have no duplicate
// addresses (the order of the blocks is preserved), and the "reference to undeclared ..." errors are ignored. Every other
// error (unsupported/missing argument, wrong type, invalid block, etc.) fails the validation.
//
// The provider is built from the current checkout and used through the dev_overrides installation method,
// so no registry access is needed (the examples describe unreleased changes) and `terraform init` is not required.

const (
	providerBinaryName = "terraform-provider-snowflake"
	providerSource     = "snowflakedb/snowflake"

	// placeholderVariable replaces references to objects that are not a part of an example.
	placeholderVariable = "example_placeholder"
)

// ignoredSummaries are errors caused by the examples being incomplete snippets.
var ignoredSummaries = []string{
	"Provider configuration not present", // aliased provider configurations are not always a part of the example
}

// ignoredDetails are errors caused by the example referring to files that are not a part of the example.
// Both the summary and a part of the detail must match.
var ignoredDetails = map[string]string{
	"Invalid function argument": "no file exists at",
}

// knownBrokenExamples are examples that currently do not pass the validation. They are skipped, but the validation fails
// when a listed example becomes valid, so that the entry is removed. Keys are paths relative to the examples directory.
var knownBrokenExamples = map[string]string{
	"resources/snowflake_job_service/resource.tf":                             "TODO: the examples use an outdated schema (in_compute_pool, using, async)",
	"resources/snowflake_service/resource.tf":                                 "TODO: the examples use an outdated schema (in_compute_pool, using)",
	"resources/snowflake_external_table/resource.tf":                          "TODO: the examples miss required arguments (location, file_format, column.as)",
	"resources/snowflake_postgres_fork/resource.tf":                           "TODO: the resource is not registered in the provider yet",
	"resources/snowflake_table_column_masking_policy_application/resource.tf": "TODO: the masking policy in the example uses an outdated schema",
}

const versionsFile = `terraform {
  required_providers {
    snowflake = {
      source = "` + providerSource + `"
    }
  }
}
`

func main() {
	examplesDir := flag.String("examples-dir", "examples", "directory with Terraform examples")
	providerDir := flag.String("provider-dir", "", "directory with an already built "+providerBinaryName+" binary (built from the current checkout if empty)")
	workDir := flag.String("work-dir", "", "directory for the generated modules (temporary directory if empty); not removed when set")
	parallelism := flag.Int("parallelism", runtime.NumCPU(), "number of terraform validate processes run at the same time")
	flag.Parse()

	if err := run(*examplesDir, *providerDir, *workDir, *parallelism); err != nil {
		log.Fatal(err)
	}
}

func run(examplesDir string, providerDir string, workDir string, parallelism int) error {
	if _, err := exec.LookPath("terraform"); err != nil {
		return fmt.Errorf("terraform binary not found: %w", err)
	}

	if workDir == "" {
		tmp, err := os.MkdirTemp("", "examples-validate-")
		if err != nil {
			return err
		}
		defer os.RemoveAll(tmp)
		workDir = tmp
	}
	workDir, err := filepath.Abs(workDir)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(workDir, 0o755); err != nil {
		return err
	}

	if providerDir == "" {
		providerDir = filepath.Join(workDir, "provider-bin")
		log.Println("Building the provider")
		build := exec.Command("go", "build", "-o", filepath.Join(providerDir, providerBinaryName), ".") //nolint:gosec
		build.Stdout, build.Stderr = os.Stdout, os.Stderr
		if err := build.Run(); err != nil {
			return fmt.Errorf("building the provider: %w", err)
		}
	}
	providerDir, err = filepath.Abs(providerDir)
	if err != nil {
		return err
	}

	cliConfig := filepath.Join(workDir, "terraformrc")
	cliConfigContent := fmt.Sprintf("provider_installation {\n  dev_overrides {\n    %q = %q\n  }\n  direct {}\n}\n", providerSource, providerDir)
	if err := os.WriteFile(cliConfig, []byte(cliConfigContent), 0o600); err != nil {
		return err
	}

	modules, err := generateModules(examplesDir, filepath.Join(workDir, "modules"))
	if err != nil {
		return err
	}
	log.Printf("Validating %d modules generated from the examples in %s", len(modules), examplesDir)

	failures := applyKnownBrokenExamples(validateModules(modules, cliConfig, parallelism))
	if len(failures) == 0 {
		log.Println("All examples are valid")
		return nil
	}
	slices.Sort(failures)
	fmt.Fprintln(os.Stderr, strings.Join(failures, "\n"))
	return fmt.Errorf("%d error(s) found in the examples", len(failures))
}

type failure struct {
	rel     string
	message string
}

// applyKnownBrokenExamples drops the failures of the known broken examples, and reports the ones that are not broken anymore.
func applyKnownBrokenExamples(failures []failure) []string {
	var messages []string
	failedKnown := map[string]struct{}{}
	for _, f := range failures {
		if _, ok := knownBrokenExamples[f.rel]; ok {
			failedKnown[f.rel] = struct{}{}
			continue
		}
		messages = append(messages, f.message)
	}
	for rel, reason := range knownBrokenExamples {
		if _, ok := failedKnown[rel]; !ok {
			messages = append(messages, fmt.Sprintf("examples/%s: example is valid now, remove it from knownBrokenExamples (%s)", rel, reason))
		}
	}
	return messages
}

// module is a temporary Terraform module generated from a part of an example file.
type module struct {
	dir      string
	source   string
	rel      string
	segments []segment
}

// segment tells where a block from the original file was placed in the generated main.tf.
type segment struct {
	generatedStartLine int
	generatedEndLine   int
	originalStartLine  int
}

func (m module) originalLine(generatedLine int) int {
	for _, s := range m.segments {
		if generatedLine >= s.generatedStartLine && generatedLine <= s.generatedEndLine {
			return s.originalStartLine + generatedLine - s.generatedStartLine
		}
	}
	return generatedLine
}

func generateModules(examplesDir string, modulesDir string) ([]module, error) {
	var modules []module
	err := filepath.WalkDir(examplesDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || filepath.Ext(path) != ".tf" {
			return nil
		}
		fileModules, err := splitExample(path, examplesDir, modulesDir)
		if err != nil {
			return err
		}
		modules = append(modules, fileModules...)
		return nil
	})
	return modules, err
}

type moduleBuilder struct {
	addresses map[string]struct{}
	blocks    []*hclsyntax.Block
}

func newModuleBuilder() *moduleBuilder {
	return &moduleBuilder{addresses: map[string]struct{}{}}
}

// render creates the content of main.tf. References to objects that are not a part of the module are replaced
// with a variable (its value is unknown while validating), so that Terraform is able to validate the rest of the configuration.
// Without it, Terraform stops on the reference errors before validating the schema.
func (b *moduleBuilder) render(src []byte) ([]byte, []segment) {
	declared := b.declaredAddresses()
	var (
		out      bytes.Buffer
		segments = make([]segment, 0, len(b.blocks))
		undefVar = map[string]struct{}{}
		line     = 1
	)
	for _, block := range b.blocks {
		text, vars := rewriteUndeclaredReferences(src, block, declared)
		for _, v := range vars {
			if _, ok := declared["var."+v]; !ok {
				undefVar[v] = struct{}{}
			}
		}
		lines := bytes.Count(text, []byte("\n")) + 1
		segments = append(segments, segment{generatedStartLine: line, generatedEndLine: line + lines - 1, originalStartLine: block.Range().Start.Line})
		out.Write(text)
		out.WriteString("\n\n")
		line += lines + 1
	}
	fmt.Fprintf(&out, "variable %q {}\n", placeholderVariable)
	for _, v := range slices.Sorted(maps.Keys(undefVar)) {
		fmt.Fprintf(&out, "\nvariable %q {}\n", v)
	}
	return out.Bytes(), segments
}

func (b *moduleBuilder) declaredAddresses() map[string]struct{} {
	declared := map[string]struct{}{}
	for _, block := range b.blocks {
		switch block.Type {
		case "resource":
			declared[strings.Join(block.Labels, ".")] = struct{}{}
		case "data":
			declared["data."+strings.Join(block.Labels, ".")] = struct{}{}
		case "variable":
			declared["var."+strings.Join(block.Labels, ".")] = struct{}{}
		case "module":
			declared["module."+strings.Join(block.Labels, ".")] = struct{}{}
		case "locals":
			for name := range block.Body.Attributes {
				declared["local."+name] = struct{}{}
			}
		case "check":
			// Data sources scoped to a check block can be referenced only from the check block.
			for _, nested := range block.Body.Blocks {
				if nested.Type == "data" {
					declared["data."+strings.Join(nested.Labels, ".")] = struct{}{}
				}
			}
		}
	}
	return declared
}

type replacement struct {
	start, end int
}

// rewriteUndeclaredReferences replaces references to resources and data sources missing in the module with the placeholder variable.
// It also returns names of used variables.
func rewriteUndeclaredReferences(src []byte, block *hclsyntax.Block, declared map[string]struct{}) ([]byte, []string) {
	// Contents of lifecycle blocks are not references (e.g. ignore_changes) or cannot be replaced.
	var lifecycles []hcl.Range
	_ = hclsyntax.VisitAll(block, func(node hclsyntax.Node) hcl.Diagnostics {
		if nested, ok := node.(*hclsyntax.Block); ok && nested.Type == "lifecycle" {
			lifecycles = append(lifecycles, nested.Range())
		}
		return nil
	})
	var (
		replacements []replacement
		vars         []string
	)
	_ = hclsyntax.VisitAll(block, func(node hclsyntax.Node) hcl.Diagnostics {
		expr, ok := node.(*hclsyntax.ScopeTraversalExpr)
		if !ok {
			return nil
		}
		rng := expr.Range()
		for _, lifecycle := range lifecycles {
			if rng.Start.Byte >= lifecycle.Start.Byte && rng.End.Byte <= lifecycle.End.Byte {
				return nil
			}
		}
		traversal := expr.Traversal
		root := traversal.RootName()
		switch root {
		case "var":
			if len(traversal) > 1 {
				if attr, ok := traversal[1].(hcl.TraverseAttr); ok {
					vars = append(vars, attr.Name)
				}
			}
			return nil
		case "each", "count", "self", "path", "terraform", "module", "snowflake":
			// "snowflake" is the reference to an aliased provider configuration.
			return nil
		case "local":
			if len(traversal) < 2 {
				return nil
			}
			nameAttr, ok := traversal[1].(hcl.TraverseAttr)
			if !ok {
				return nil
			}
			if _, ok := declared["local."+nameAttr.Name]; ok {
				return nil
			}
		case "data":
			if len(traversal) < 3 {
				return nil
			}
			typeAttr, ok1 := traversal[1].(hcl.TraverseAttr)
			nameAttr, ok2 := traversal[2].(hcl.TraverseAttr)
			if !ok1 || !ok2 {
				return nil
			}
			if _, ok := declared["data."+typeAttr.Name+"."+nameAttr.Name]; ok {
				return nil
			}
		default:
			if len(traversal) < 2 {
				return nil
			}
			nameAttr, ok := traversal[1].(hcl.TraverseAttr)
			if !ok {
				return nil
			}
			if _, ok := declared[root+"."+nameAttr.Name]; ok {
				return nil
			}
		}
		replacements = append(replacements, replacement{start: rng.Start.Byte, end: rng.End.Byte})
		return nil
	})

	blockRange := block.Range()
	slices.SortFunc(replacements, func(a, b replacement) int { return a.start - b.start })
	var out bytes.Buffer
	position := blockRange.Start.Byte
	for _, r := range replacements {
		if r.start < position { // nested traversal inside an already replaced one
			continue
		}
		out.Write(src[position:r.start])
		out.WriteString("var." + placeholderVariable)
		position = r.end
	}
	out.Write(src[position:blockRange.End.Byte])
	return out.Bytes(), vars
}

func splitExample(path string, examplesDir string, modulesDir string) ([]module, error) {
	src, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		return nil, err
	}
	file, diags := hclsyntax.ParseConfig(src, path, hcl.InitialPos)
	if diags.HasErrors() {
		return nil, fmt.Errorf("parsing %s: %w", path, diags)
	}
	body, ok := file.Body.(*hclsyntax.Body)
	if !ok {
		return nil, fmt.Errorf("unexpected body type in %s", path)
	}

	rel, err := filepath.Rel(examplesDir, path)
	if err != nil {
		return nil, err
	}
	baseDir := filepath.Join(modulesDir, strings.ReplaceAll(strings.TrimSuffix(rel, ".tf"), string(filepath.Separator), "__"))

	var builders []*moduleBuilder
	current := newModuleBuilder()
	for _, block := range body.Blocks {
		// The generated versions.tf declares the provider requirement.
		if block.Type == "terraform" || usesOtherProvider(block) {
			continue
		}
		address := blockAddress(block)
		if _, exists := current.addresses[address]; address != "" && exists {
			builders = append(builders, current)
			current = newModuleBuilder()
		}
		if address != "" {
			current.addresses[address] = struct{}{}
		}
		current.blocks = append(current.blocks, block)
	}
	builders = append(builders, current)

	var modules []module
	for i, b := range builders {
		if len(b.blocks) == 0 {
			continue
		}
		main, segments := b.render(src)
		dir := fmt.Sprintf("%s__%d", baseDir, i+1)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, "main.tf"), main, 0o600); err != nil {
			return nil, err
		}
		if err := os.WriteFile(filepath.Join(dir, "versions.tf"), []byte(versionsFile), 0o600); err != nil {
			return nil, err
		}
		modules = append(modules, module{dir: dir, source: path, rel: filepath.ToSlash(rel), segments: segments})
	}
	return modules, nil
}

// usesOtherProvider tells whether the block is a resource or a data source of a provider different than Snowflake
// (e.g. aws, time). These providers are not installed, so the blocks are skipped; references to them are ignored.
func usesOtherProvider(block *hclsyntax.Block) bool {
	if (block.Type != "resource" && block.Type != "data") || len(block.Labels) == 0 {
		return false
	}
	typeName := block.Labels[0]
	return !strings.HasPrefix(typeName, "snowflake_") && !strings.HasPrefix(typeName, "terraform_")
}

// blockAddress returns the identifier that has to be unique in a module; empty if the block type can be repeated.
func blockAddress(block *hclsyntax.Block) string {
	switch block.Type {
	case "locals", "import", "moved", "removed":
		return ""
	case "provider":
		alias := ""
		if attr, ok := block.Body.Attributes["alias"]; ok {
			if value, diags := attr.Expr.Value(nil); !diags.HasErrors() && value.IsKnown() && !value.IsNull() {
				alias = value.AsString()
			}
		}
		return "provider." + strings.Join(block.Labels, ".") + "." + alias
	default:
		return block.Type + "." + strings.Join(block.Labels, ".")
	}
}

type validateOutput struct {
	Diagnostics []struct {
		Severity string `json:"severity"`
		Summary  string `json:"summary"`
		Detail   string `json:"detail"`
		Range    *struct {
			Filename string `json:"filename"`
			Start    struct {
				Line int `json:"line"`
			} `json:"start"`
		} `json:"range"`
	} `json:"diagnostics"`
}

func validateModules(modules []module, cliConfig string, parallelism int) []failure {
	var (
		mu       sync.Mutex
		failures []failure
		wg       sync.WaitGroup
		sem      = make(chan struct{}, max(parallelism, 1))
	)
	for _, m := range modules {
		wg.Add(1)
		sem <- struct{}{}
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			moduleFailures := validateModule(m, cliConfig)
			mu.Lock()
			failures = append(failures, moduleFailures...)
			mu.Unlock()
		}()
	}
	wg.Wait()
	return failures
}

func validateModule(m module, cliConfig string) []failure {
	cmd := exec.Command("terraform", "validate", "-json", "-no-color")
	cmd.Dir = m.dir
	cmd.Env = append(os.Environ(), "TF_CLI_CONFIG_FILE="+cliConfig, "TF_IN_AUTOMATION=1")
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	runErr := cmd.Run()

	var out validateOutput
	if err := json.Unmarshal(stdout.Bytes(), &out); err != nil {
		return []failure{{rel: m.rel, message: fmt.Sprintf("%s: terraform validate failed (%v): %s %s", m.source, runErr, stdout.String(), stderr.String())}}
	}

	var failures []failure
	for _, d := range out.Diagnostics {
		if d.Severity != "error" || slices.Contains(ignoredSummaries, d.Summary) {
			continue
		}
		if detail, ok := ignoredDetails[d.Summary]; ok && strings.Contains(d.Detail, detail) {
			continue
		}
		location := m.source
		if d.Range != nil && filepath.Base(d.Range.Filename) == "main.tf" {
			location = fmt.Sprintf("%s:%d", m.source, m.originalLine(d.Range.Start.Line))
		}
		failures = append(failures, failure{rel: m.rel, message: fmt.Sprintf("%s: %s: %s", location, d.Summary, strings.ReplaceAll(strings.TrimSpace(d.Detail), "\n", " "))})
	}
	return failures
}
