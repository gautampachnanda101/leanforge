package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

type commandResult struct {
	OK       bool   `json:"ok"`
	ExitCode int    `json:"exit_code"`
	Command  string `json:"command"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

type qualityCheck struct {
	ID     string
	Passed bool
	Weight int
	Action string
	Impact string
}

var version = "dev"

var colorEnabled = supportsColor()
var logTheme = detectLogTheme()

const (
	ansiReset  = "\033[0m"
	ansiRed    = "\033[31m"
	ansiGreen  = "\033[32m"
	ansiYellow = "\033[33m"
	ansiBlue   = "\033[34m"
	ansiCyan   = "\033[36m"
)

func supportsColor() bool {
	if os.Getenv("NO_COLOR") != "" {
		return false
	}
	if os.Getenv("CLICOLOR_FORCE") == "1" {
		return true
	}
	term := strings.ToLower(os.Getenv("TERM"))
	if term == "" || term == "dumb" {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
}

func detectLogTheme() string {
	theme := strings.ToLower(strings.TrimSpace(os.Getenv("LEANFORGE_LOG_THEME")))
	switch theme {
	case "default", "compact", "verbose":
		return theme
	default:
		return "default"
	}
}

func setLogTheme(theme string) {
	switch strings.ToLower(strings.TrimSpace(theme)) {
	case "default", "compact", "verbose":
		logTheme = strings.ToLower(strings.TrimSpace(theme))
	}
}

func paint(color string, text string) string {
	if !colorEnabled {
		return text
	}
	return color + text + ansiReset
}

func logInfo(msg string) {
	fmt.Println(logPrefix("info") + msg)
}

func logOK(msg string) {
	fmt.Println(logPrefix("ok") + msg)
}

func logWarn(msg string) {
	fmt.Println(logPrefix("warn") + msg)
}

func logError(msg string) {
	fmt.Fprintln(os.Stderr, logPrefix("error")+msg)
}

func logPrefix(level string) string {
	stamp := time.Now().Format("15:04:05")
	switch logTheme {
	case "compact":
		switch level {
		case "ok":
			return paint(ansiGreen, "✅ ")
		case "warn":
			return paint(ansiYellow, "⚠️  ")
		case "error":
			return paint(ansiRed, "❌ ")
		default:
			return paint(ansiBlue, "ℹ️  ")
		}
	case "verbose":
		switch level {
		case "ok":
			return paint(ansiGreen, "["+stamp+"] ✅ SUCCESS: ")
		case "warn":
			return paint(ansiYellow, "["+stamp+"] ⚠️  WARNING: ")
		case "error":
			return paint(ansiRed, "["+stamp+"] ❌ ERROR: ")
		default:
			return paint(ansiBlue, "["+stamp+"] ℹ️  INFO: ")
		}
	default:
		switch level {
		case "ok":
			return paint(ansiGreen, "==> ✅ ")
		case "warn":
			return paint(ansiYellow, "==> ⚠️  ")
		case "error":
			return paint(ansiRed, "==> ❌ ")
		default:
			return paint(ansiBlue, "==> ℹ️  ")
		}
	}
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	switch os.Args[1] {
	case "version":
		logInfo(fmt.Sprintf("LeanForge %s", version))
	case "status":
		runStatus()
	case "setup":
		runSetup(os.Args[2:])
	case "ask":
		runAsk(os.Args[2:])
	case "quality":
		runQuality(os.Args[2:])
	case "stack":
		runStack(os.Args[2:])
	case "renovate-scan":
		runRenovateScan(os.Args[2:])
	case "backstage-catalog":
		runBackstageCatalog(os.Args[2:])
	case "quality-model":
		runQualityModel()
	case "catalog":
		runCatalog()
	case "connector":
		runConnector()
	case "quickstart":
		runQuickstart(os.Args[2:])
	case "prompt-pack":
		runPromptPack(os.Args[2:])
	case "ui":
		runUI(os.Args[2:])
	case "git-status":
		runGit([]string{"status", "--short", "--branch"})
	case "git-commits":
		runGitCommits(os.Args[2:])
	case "git-show":
		runGitShow(os.Args[2:])
	case "git-history":
		runGitHistory(os.Args[2:])
	case "git-blame":
		runGitBlame(os.Args[2:])
	case "search":
		runSearch(os.Args[2:])
	case "mcp":
		runMCP()
	default:
		logWarn("Unknown command")
		usage()
		os.Exit(2)
	}
}

func usage() {
	fmt.Println(paint(ansiCyan, "🚀 LeanForge CLI"))
	fmt.Println("Usage: leanforge <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	usageLine("version", "Show version")
	usageLine("status", "Check machine setup prerequisites")
	usageLine("setup", "Run machine-setup.sh")
	usageLine("ask", "Natural language command routing")
	usageLine("quality", "Repo quality intelligence scorecard")
	usageLine("stack", "Free engineering stack readiness")
	usageLine("renovate-scan", "Renovate readiness and config scanner")
	usageLine("backstage-catalog", "Generate Backstage catalog-info yaml")
	usageLine("quality-model", "Portable quality model metadata")
	usageLine("catalog", "Connector capability catalog")
	usageLine("connector", "AI assistant integration guide")
	usageLine("quickstart", "First-time setup and workflow guide")
	usageLine("prompt-pack", "Persona-based prompt templates")
	usageLine("ui", "Launch lightweight local web UI")
	usageLine("git-status", "Show git status")
	usageLine("git-commits", "Show recent commits")
	usageLine("git-show", "Show commit details")
	usageLine("git-history", "Show file history")
	usageLine("git-blame", "Show line blame")
	usageLine("search", "Fast repo search via rg")
	usageLine("mcp", "Run Python MCP server")
	fmt.Println()
	fmt.Println("Natural language examples (leanforge ask):")
	fmt.Println("  leanforge ask \"show git status\"")
	fmt.Println("  leanforge ask \"show recent commits from this repo\"")
	fmt.Println("  leanforge ask \"search for machine_setup_status in this repo\"")
	fmt.Println("  leanforge ask \"analyze repo quality and list top risks\"")
	fmt.Println("  leanforge ask \"check engineering stack readiness\"")
	fmt.Println("  leanforge ask \"show connector guide for Cursor and Copilot\"")
	fmt.Println("  leanforge ask \"I am a new user, give me a quickstart plan\"")
	fmt.Println("  leanforge ask \"show prompt pack for devops\"")
	fmt.Println()
	fmt.Println("Prompt pack by persona:")
	fmt.Println("  docs/prompt-pack.md")
	fmt.Println("  leanforge prompt-pack --persona beginner")
}

func usageLine(cmd string, desc string) {
	fmt.Printf("  %-18s %s\n", paint(ansiGreen, cmd), desc)
}

func repoRoot() string {
	wd, err := os.Getwd()
	if err != nil {
		return "."
	}
	return wd
}

func runStatus() {
	repo := repoRoot()
	script := filepath.Join(repo, "machine-setup.sh")
	brew := ""
	if p, err := exec.LookPath("brew"); err == nil {
		brew = p
	}
	ohm := filepath.Join(os.Getenv("HOME"), ".oh-my-zsh")
	if zsh := os.Getenv("ZSH"); zsh != "" {
		ohm = zsh
	}
	_, ohmErr := os.Stat(ohm)
	_, scriptErr := os.Stat(script)

	status := map[string]any{
		"repo_path":           repo,
		"script_path":         script,
		"script_exists":       scriptErr == nil,
		"script_executable":   scriptErr == nil && isExecutable(script),
		"brew_installed":      brew != "",
		"brew_path":           brew,
		"oh_my_zsh_installed": ohmErr == nil,
		"oh_my_zsh_path":      ohm,
		"os":                  runtime.GOOS,
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(status)
}

func isExecutable(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.Mode()&0111 != 0
}

func runSetup(args []string) {
	fs := flag.NewFlagSet("setup", flag.ExitOnError)
	noUpdate := fs.Bool("no-update", false, "skip brew update")
	cliOnly := fs.Bool("cli-only", false, "install CLI tools only")
	guiOnly := fs.Bool("gui-only", false, "install GUI apps only")
	withTmux := fs.Bool("with-tmux", false, "also install tmux")
	color := fs.String("color", "auto", "auto|always|never")
	logThemeFlag := fs.String("log-theme", logTheme, "default|compact|verbose")
	_ = fs.Parse(args)
	setLogTheme(*logThemeFlag)

	script := filepath.Join(repoRoot(), "machine-setup.sh")
	cmdArgs := []string{}
	if *noUpdate {
		cmdArgs = append(cmdArgs, "--no-update")
	}
	if *cliOnly {
		cmdArgs = append(cmdArgs, "--cli-only")
	}
	if *guiOnly {
		cmdArgs = append(cmdArgs, "--gui-only")
	}
	if *withTmux {
		cmdArgs = append(cmdArgs, "--with-tmux")
	}
	if *color == "always" {
		cmdArgs = append(cmdArgs, "--color")
	}
	if *color == "never" {
		cmdArgs = append(cmdArgs, "--no-color")
	}

	cmd := exec.Command(script, cmdArgs...)
	logInfo("Running machine setup")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	cmd.Dir = repoRoot()
	if err := cmd.Run(); err != nil {
		logError(err.Error())
		os.Exit(2)
	}
	logOK("Machine setup completed")
}

func runAsk(args []string) {
	if len(args) == 0 {
		logError("ask requires a question")
		os.Exit(2)
	}
	question := strings.ToLower(strings.Join(args, " "))

	switch {
	case strings.Contains(question, "quality") || strings.Contains(question, "health") || strings.Contains(question, "intelligence"):
		runQuality([]string{})
	case strings.Contains(question, "what should do first") || strings.Contains(question, "what should i do first") || strings.Contains(question, "what i should do first") || strings.Contains(question, "what to do first") || strings.Contains(question, "first step"):
		runGitStatusWithGuidance()
	case strings.Contains(question, "stack") || strings.Contains(question, "renovate") || strings.Contains(question, "sonar") || strings.Contains(question, "trivy") || strings.Contains(question, "zap"):
		if strings.Contains(question, "scanner") || strings.Contains(question, "scan") {
			runRenovateScan([]string{})
		} else {
			runStack([]string{})
		}
	case strings.Contains(question, "backstage") || strings.Contains(question, "catalog-info") || strings.Contains(question, "catalogue"):
		runBackstageCatalog([]string{})
	case strings.Contains(question, "model") || strings.Contains(question, "portable") || strings.Contains(question, "multicloud") || strings.Contains(question, "multilanguage"):
		runQualityModel()
	case strings.Contains(question, "catalog") || strings.Contains(question, "capabilities"):
		runCatalog()
	case strings.Contains(question, "connector") || strings.Contains(question, "copilot") || strings.Contains(question, "cursor") || strings.Contains(question, "claude") || strings.Contains(question, "aider") || strings.Contains(question, "assistant"):
		runConnector()
	case strings.Contains(question, "quickstart") || strings.Contains(question, "first time") || strings.Contains(question, "new user") || strings.Contains(question, "getting started") || strings.Contains(question, "onboard"):
		runQuickstart([]string{})
	case strings.Contains(question, "prompt pack") || strings.Contains(question, "persona"):
		if strings.Contains(question, "beginner") {
			runPromptPack([]string{"--persona", "beginner"})
		} else if strings.Contains(question, "tech lead") {
			runPromptPack([]string{"--persona", "tech-lead"})
		} else if strings.Contains(question, "devops") || strings.Contains(question, "platform") {
			runPromptPack([]string{"--persona", "devops"})
		} else if strings.Contains(question, "engineering manager") || strings.Contains(question, "em") {
			runPromptPack([]string{"--persona", "em"})
		} else {
			runPromptPack([]string{})
		}
	case strings.Contains(question, "ui") || strings.Contains(question, "dashboard"):
		runUI([]string{})
	case strings.Contains(question, "git status"):
		runGit([]string{"status", "--short", "--branch"})
	case strings.Contains(question, "recent commit") || strings.Contains(question, "commit history"):
		runGit([]string{"log", "--max-count=20", "--date=iso", "--pretty=format:%H%x09%ad%x09%an%x09%s"})
	case strings.Contains(question, "show commit"):
		tokens := strings.Fields(question)
		sha := "HEAD"
		for _, t := range tokens {
			if len(t) >= 7 && isHex(t) {
				sha = t
				break
			}
		}
		runGit([]string{"show", "--no-patch", "--stat", "--format=fuller", sha})
	case strings.Contains(question, "search") || strings.Contains(question, "find"):
		q := strings.TrimSpace(strings.NewReplacer("search", "", "find", "").Replace(question))
		if q == "" {
			q = "TODO|FIXME|function|class"
		}
		runSearch([]string{"--query", q})
	case strings.Contains(question, "setup") || strings.Contains(question, "install"):
		runSetup([]string{"--no-update"})
	default:
		logWarn("Could not map prompt directly, running quick overview")
		runStatus()
		runGit([]string{"status", "--short", "--branch"})
		runGit([]string{"log", "--max-count=8", "--date=iso", "--pretty=format:%H%x09%ad%x09%an%x09%s"})
	}
}

func isHex(s string) bool {
	for _, r := range s {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}

func runGit(args []string) {
	cmd := exec.Command("git", args...)
	cmd.Dir = repoRoot()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		logError(err.Error())
		os.Exit(2)
	}
}

func runGitStatusWithGuidance() {
	cmd := exec.Command("git", "status", "--short", "--branch")
	cmd.Dir = repoRoot()
	out, err := cmd.CombinedOutput()
	if err != nil {
		logError(string(out))
		logError(err.Error())
		os.Exit(2)
	}

	statusText := strings.TrimSpace(string(out))
	lines := strings.Split(statusText, "\n")
	branch := ""
	entries := make([]string, 0, len(lines))
	hasChanges := false
	hasPycache := false
	hasBinary := false
	hasLock := false
	modified := 0
	untracked := 0
	other := 0

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if strings.HasPrefix(trimmed, "##") {
			branch = strings.TrimPrefix(trimmed, "## ")
			continue
		}
		entries = append(entries, trimmed)
		hasChanges = true
		if strings.HasPrefix(trimmed, "??") {
			untracked++
		} else if strings.HasPrefix(trimmed, "M") || strings.HasPrefix(trimmed, "A") || strings.HasPrefix(trimmed, "D") || strings.HasPrefix(trimmed, "R") || strings.HasPrefix(trimmed, "C") || strings.HasPrefix(trimmed, "UU") || strings.HasPrefix(trimmed, "AM") || strings.HasPrefix(trimmed, "MM") {
			modified++
		} else {
			other++
		}
		if strings.Contains(trimmed, "__pycache__") {
			hasPycache = true
		}
		if strings.HasSuffix(trimmed, " leanforge") || strings.Contains(trimmed, " leanforge") {
			hasBinary = true
		}
		if strings.HasSuffix(trimmed, " uv.lock") || strings.Contains(trimmed, " uv.lock") {
			hasLock = true
		}
	}

	fmt.Println("Git Status")
	fmt.Println("----------")
	if branch == "" {
		branch = "unknown"
	}
	fmt.Printf("Branch: %s\n", branch)
	fmt.Printf("Modified: %d | Untracked: %d | Other: %d\n", modified, untracked, other)

	if !hasChanges {
		fmt.Println("\nWorking tree is clean.")
		fmt.Println("First step: leanforge quality")
		fmt.Println("Reason: get a baseline quality and risk snapshot for this repo.")
		return
	}

	fmt.Println("\nChanged paths")
	fmt.Println("-------------")
	for _, e := range entries {
		fmt.Printf("- %s\n", e)
	}

	fmt.Println("\nWhat To Do First")
	fmt.Println("----------------")
	step := 1
	if hasPycache {
		fmt.Printf("%d) Remove runtime cache noise\n", step)
		fmt.Println("   Command: rm -rf mcp_server/__pycache__/")
		step++
	}
	if hasBinary {
		fmt.Printf("%d) Keep local binary out of normal commits\n", step)
		fmt.Println("   File: leanforge")
		step++
	}
	if hasLock {
		fmt.Printf("%d) Decide lockfile policy before staging\n", step)
		fmt.Println("   File: uv.lock (commit only if your team wants locked Python deps)")
		step++
	}
	fmt.Printf("%d) Stage intended source/doc changes\n", step)
	fmt.Println("   Tip: add files explicitly instead of using git add .")
	step++
	fmt.Printf("%d) Re-check status\n", step)
	fmt.Println("   Command: leanforge git-status")
}

func runGitCommits(args []string) {
	fs := flag.NewFlagSet("git-commits", flag.ExitOnError)
	limit := fs.Int("limit", 20, "max commits")
	path := fs.String("path", "", "optional path filter")
	_ = fs.Parse(args)
	gitArgs := []string{"log", fmt.Sprintf("--max-count=%d", max(1, *limit)), "--date=iso", "--pretty=format:%H%x09%ad%x09%an%x09%s"}
	if *path != "" {
		gitArgs = append(gitArgs, "--", *path)
	}
	runGit(gitArgs)
}

func runGitShow(args []string) {
	fs := flag.NewFlagSet("git-show", flag.ExitOnError)
	commit := fs.String("commit", "HEAD", "commit sha")
	patch := fs.Bool("patch", false, "include patch")
	_ = fs.Parse(args)
	gitArgs := []string{"show", "--stat", "--format=fuller", *commit}
	if !*patch {
		gitArgs = []string{"show", "--no-patch", "--stat", "--format=fuller", *commit}
	}
	runGit(gitArgs)
}

func runGitHistory(args []string) {
	fs := flag.NewFlagSet("git-history", flag.ExitOnError)
	filePath := fs.String("file", "", "file path")
	limit := fs.Int("limit", 30, "max commits")
	_ = fs.Parse(args)
	if *filePath == "" {
		logError("--file is required")
		os.Exit(2)
	}
	runGit([]string{"log", "--follow", fmt.Sprintf("--max-count=%d", max(1, *limit)), "--date=iso", "--pretty=format:%H%x09%ad%x09%an%x09%s", "--", *filePath})
}

func runGitBlame(args []string) {
	fs := flag.NewFlagSet("git-blame", flag.ExitOnError)
	filePath := fs.String("file", "", "file path")
	start := fs.Int("start", 1, "start line")
	end := fs.Int("end", 80, "end line")
	_ = fs.Parse(args)
	if *filePath == "" {
		logError("--file is required")
		os.Exit(2)
	}
	if *end < *start {
		*end = *start
	}
	runGit([]string{"blame", "-L", fmt.Sprintf("%d,%d", max(1, *start), max(1, *end)), "--", *filePath})
}

func runSearch(args []string) {
	fs := flag.NewFlagSet("search", flag.ExitOnError)
	query := fs.String("query", "", "search query")
	glob := fs.String("glob", "", "optional include glob")
	maxResults := fs.Int("max", 100, "max matches")
	_ = fs.Parse(args)
	if *query == "" {
		logError("--query is required")
		os.Exit(2)
	}
	cmdArgs := []string{"-n", "--no-heading", "--smart-case", "--max-count", fmt.Sprintf("%d", max(1, *maxResults)), *query}
	if *glob != "" {
		cmdArgs = append(cmdArgs, "-g", *glob)
	}
	cmd := exec.Command("rg", cmdArgs...)
	cmd.Dir = repoRoot()
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		logError(err.Error())
		os.Exit(2)
	}
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		logError(err.Error())
		os.Exit(2)
	}
	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		fmt.Println(scanner.Text())
	}
	if err := scanner.Err(); err != nil {
		logError(err.Error())
		os.Exit(2)
	}
	if err := cmd.Wait(); err != nil {
		os.Exit(2)
	}
}

func runQuality(args []string) {
	fs := flag.NewFlagSet("quality", flag.ExitOnError)
	noRec := fs.Bool("no-recommendations", false, "skip recommendations")
	allowPaid := fs.Bool("allow-paid", false, "disable strict free-only gate")
	logThemeFlag := fs.String("log-theme", logTheme, "default|compact|verbose")
	_ = fs.Parse(args)
	setLogTheme(*logThemeFlag)

	repo := repoRoot()
	has := func(path string) bool {
		_, err := os.Stat(filepath.Join(repo, path))
		return err == nil
	}

	checks := []qualityCheck{
		{"readme", has("README.md"), 10, "Add a clear README with quick start and architecture overview.", "high"},
		{"license", has("LICENSE"), 6, "Add an explicit license to clarify usage rights.", "low"},
		{"gitignore", has(".gitignore"), 6, "Add .gitignore to avoid committing local artifacts/secrets.", "low"},
		{"ci_workflow", has(".github/workflows"), 10, "Add CI workflows for lint/test/build validation on each PR.", "high"},
		{"tests", has("tests") || has("test") || has("__tests__"), 12, "Add automated tests and run them in CI.", "high"},
		{"project_manifest", has("pyproject.toml") || has("package.json") || has("go.mod"), 10, "Add a project manifest.", "high"},
		{"lint_config", has("pyproject.toml") || has(".ruff.toml") || has(".eslintrc") || has(".eslintrc.js"), 8, "Add linting config and enforce checks.", "medium"},
		{"ai_integration", has("mcp_server") || has(".vscode/mcp.json"), 8, "Add MCP tool endpoints for AI-native workflows.", "medium"},
		{"onboarding_docs", has("docs/quickstart.md") || has("docs/machine-setup-guide.md"), 8, "Add quickstart docs for onboarding.", "medium"},
		{"automation_scripts", has("scripts"), 6, "Add scripts/ for repeatable automation.", "low"},
		{"security_basics", has(".env.sample") || has(".env.example") || has("SECURITY.md"), 8, "Add env templates/security guidance.", "medium"},
		{"editor_standards", has(".vscode/settings.json"), 8, "Add shared editor settings.", "medium"},
		{"renovate_config", has("renovate.json") || has("renovate.json5") || has(".renovaterc") || has(".renovaterc.json"), 6, "Add Renovate configuration for dependency hygiene and safe auto-updates.", "low"},
		{"sonar_config", has("sonar-project.properties") || has(".sonarcloud.properties"), 6, "Add SonarQube Community settings and connect quality gate in CI.", "low"},
		{"trivy_config", has(".trivyignore") || has("trivy.yaml") || has(".trivy.yaml"), 6, "Add Trivy config and run vulnerability scans across code, IaC, and images.", "low"},
		{"dast_profile_free", has("zap.yaml") || has("zap.yml") || has(".zap/rules.tsv") || has("security/dast/zap.yaml"), 6, "Add OWASP ZAP DAST profile with authenticated scan scope for web/API surfaces.", "low"},
	}

	maxPoints := 0
	earned := 0
	passed := 0
	findings := make([]map[string]any, 0, len(checks))
	recs := make([]map[string]string, 0, len(checks))
	for _, c := range checks {
		maxPoints += c.Weight
		if c.Passed {
			earned += c.Weight
			passed++
		}
		findings = append(findings, map[string]any{
			"id":     c.ID,
			"passed": c.Passed,
			"weight": c.Weight,
			"impact": c.Impact,
		})
		if !c.Passed && !*noRec {
			recs = append(recs, map[string]string{"id": c.ID, "action": c.Action})
		}
	}

	score := 0
	if maxPoints > 0 {
		score = int(float64(earned) / float64(maxPoints) * 100.0)
	}
	maturity := "early"
	if score >= 90 {
		maturity = "elite"
	} else if score >= 75 {
		maturity = "strong"
	} else if score >= 55 {
		maturity = "developing"
	}

	result := map[string]any{
		"repo_path":     repo,
		"model_version": "leanforge-portable-v1",
		"portable_concepts": map[string]any{
			"dimensions":              []string{"maintainability", "reliability", "security", "operability", "delivery_health", "ai_readiness"},
			"top_languages_supported": 50,
			"multi_cloud_ready":       true,
		},
		"score":                          score,
		"maturity":                       maturity,
		"checks_passed":                  passed,
		"checks_total":                   len(checks),
		"portable_dimensions":            portableDimensions(repo, checks),
		"detected_languages":             detectLanguages(repo, 50),
		"cloud_posture":                  detectCloudPosture(repo),
		"engineering_stack_intelligence": computeStackIntelligence(repo, !*noRec, !*allowPaid),
		"findings":                       findings,
		"recommendations":                recs,
	}

	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(result)
}

func runStack(args []string) {
	fs := flag.NewFlagSet("stack", flag.ExitOnError)
	noRec := fs.Bool("no-recommendations", false, "skip recommendations")
	allowPaid := fs.Bool("allow-paid", false, "disable strict free-only gate")
	logThemeFlag := fs.String("log-theme", logTheme, "default|compact|verbose")
	_ = fs.Parse(args)
	setLogTheme(*logThemeFlag)

	result := computeStackIntelligence(repoRoot(), !*noRec, !*allowPaid)
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(result)
}

func runRenovateScan(args []string) {
	fs := flag.NewFlagSet("renovate-scan", flag.ExitOnError)
	jsonOut := fs.Bool("json", true, "emit JSON output")
	logThemeFlag := fs.String("log-theme", logTheme, "default|compact|verbose")
	_ = fs.Parse(args)
	setLogTheme(*logThemeFlag)

	repo := repoRoot()
	result := collectRenovateScan(repo)

	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(result)
		return
	}

	fmt.Println("Renovate Scanner")
	fmt.Println("----------------")
	fmt.Printf("Repo: %s\n", result["repo_path"])
	fmt.Printf("Config present: %v\n", result["config_present"])
	fmt.Printf("Ecosystems detected: %v\n", result["ecosystems"])
	fmt.Printf("Readiness score: %v\n", result["score"])
}

func runBackstageCatalog(args []string) {
	fs := flag.NewFlagSet("backstage-catalog", flag.ExitOnError)
	name := fs.String("name", "", "component name (defaults to repo folder name)")
	owner := fs.String("owner", "group:default/platform", "Backstage owner reference")
	system := fs.String("system", "developer-tooling", "Backstage system")
	typeName := fs.String("type", "service", "component type")
	lifecycle := fs.String("lifecycle", "production", "component lifecycle")
	description := fs.String("description", "LeanForge component", "component description")
	jsonOut := fs.Bool("json", false, "emit JSON containing YAML")
	logThemeFlag := fs.String("log-theme", logTheme, "default|compact|verbose")
	_ = fs.Parse(args)
	setLogTheme(*logThemeFlag)

	repo := repoRoot()
	if strings.TrimSpace(*name) == "" {
		*name = filepath.Base(repo)
	}

	result := generateBackstageCatalog(repo, *name, *owner, *system, *typeName, *lifecycle, *description)
	if *jsonOut {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(result)
		return
	}

	fmt.Println(result["catalog_yaml"])
}

func collectRenovateScan(repo string) map[string]any {
	has := func(path string) bool {
		_, err := os.Stat(filepath.Join(repo, path))
		return err == nil
	}

	configPaths := []string{"renovate.json", "renovate.json5", ".renovaterc", ".renovaterc.json", ".github/renovate.json"}
	foundConfig := []string{}
	for _, p := range configPaths {
		if has(p) {
			foundConfig = append(foundConfig, p)
		}
	}

	ecosystemMap := []struct {
		name  string
		paths []string
	}{
		{"npm", []string{"package.json", "package-lock.json", "pnpm-lock.yaml", "yarn.lock"}},
		{"python", []string{"pyproject.toml", "requirements.txt", "poetry.lock", "Pipfile"}},
		{"go", []string{"go.mod", "go.sum"}},
		{"docker", []string{"Dockerfile", "docker-compose.yml", "docker-compose.yaml"}},
		{"github-actions", []string{".github/workflows"}},
		{"terraform", []string{"main.tf", "versions.tf"}},
	}

	ecosystems := []string{}
	for _, eco := range ecosystemMap {
		for _, p := range eco.paths {
			if has(p) {
				ecosystems = append(ecosystems, eco.name)
				break
			}
		}
	}

	content := ""
	for _, p := range foundConfig {
		b, err := os.ReadFile(filepath.Join(repo, p))
		if err == nil {
			content += strings.ToLower(string(b)) + "\n"
		}
	}

	checks := []map[string]any{
		{"id": "config_present", "passed": len(foundConfig) > 0, "weight": 30, "hint": "Add renovate.json with baseline rules."},
		{"id": "schedule_defined", "passed": strings.Contains(content, "schedule"), "weight": 10, "hint": "Define update schedule windows."},
		{"id": "grouping_rules", "passed": strings.Contains(content, "packagerules") || strings.Contains(content, "groupname"), "weight": 15, "hint": "Group related updates to reduce PR noise."},
		{"id": "automerge_strategy", "passed": strings.Contains(content, "automerge"), "weight": 10, "hint": "Configure guarded automerge for safe updates."},
		{"id": "lockfile_maintenance", "passed": strings.Contains(content, "lockfilemaintenance"), "weight": 10, "hint": "Enable lockfile maintenance for dependency health."},
		{"id": "dashboard_enabled", "passed": strings.Contains(content, "dependencydashboard"), "weight": 10, "hint": "Enable dependency dashboard for triage."},
		{"id": "security_labeling", "passed": strings.Contains(content, "labels") || strings.Contains(content, "vulnerability"), "weight": 5, "hint": "Add labels/priority hints for security updates."},
		{"id": "multi_ecosystem", "passed": len(ecosystems) >= 2, "weight": 10, "hint": "Ensure Renovate covers all detected ecosystems."},
	}

	maxPoints := 0
	earned := 0
	recs := []map[string]string{}
	for _, check := range checks {
		w, _ := check["weight"].(int)
		maxPoints += w
		ok, _ := check["passed"].(bool)
		if ok {
			earned += w
		} else {
			recs = append(recs, map[string]string{"id": check["id"].(string), "action": check["hint"].(string)})
		}
	}

	score := 0
	if maxPoints > 0 {
		score = int(float64(earned) / float64(maxPoints) * 100.0)
	}

	baseline := map[string]any{
		"$schema":             "https://docs.renovatebot.com/renovate-schema.json",
		"extends":             []string{"config:recommended"},
		"dependencyDashboard": true,
		"lockFileMaintenance": map[string]any{"enabled": true},
		"separateMajorMinor":  true,
		"prConcurrentLimit":   8,
		"packageRules":        []map[string]any{{"matchUpdateTypes": []string{"patch", "minor"}, "automerge": true, "groupName": "safe updates"}},
		"timezone":            "UTC",
		"schedule":            []string{"before 5am on monday"},
		"labels":              []string{"dependencies", "renovate"},
	}

	return map[string]any{
		"repo_path":       repo,
		"config_present":  len(foundConfig) > 0,
		"config_paths":    foundConfig,
		"ecosystems":      ecosystems,
		"score":           score,
		"findings":        checks,
		"recommendations": recs,
		"baseline_config": baseline,
	}
}

func generateBackstageCatalog(repo string, name string, owner string, system string, typeName string, lifecycle string, description string) map[string]any {
	remoteURL := ""
	cmd := exec.Command("git", "remote", "get-url", "origin")
	cmd.Dir = repo
	if out, err := cmd.Output(); err == nil {
		remoteURL = strings.TrimSpace(string(out))
	}

	languages := detectLanguages(repo, 5)
	tags := []string{"leanforge", "developer-tooling"}
	for _, lang := range languages {
		if n, ok := lang["language"].(string); ok && n != "" {
			tags = append(tags, strings.ToLower(strings.ReplaceAll(n, " ", "-")))
		}
	}

	specLines := []string{
		"apiVersion: backstage.io/v1alpha1",
		"kind: Component",
		"metadata:",
		fmt.Sprintf("  name: %s", sanitizeK8sName(name)),
		fmt.Sprintf("  description: %s", quoteYAMLString(description)),
		"  annotations:",
	}
	if remoteURL != "" {
		specLines = append(specLines, fmt.Sprintf("    github.com/project-slug: %s", normalizeGitHubSlug(remoteURL)))
	}
	specLines = append(specLines,
		"  tags:",
	)
	for _, tag := range uniqueStrings(tags) {
		specLines = append(specLines, fmt.Sprintf("    - %s", sanitizeK8sName(tag)))
	}
	specLines = append(specLines,
		"spec:",
		fmt.Sprintf("  type: %s", sanitizeK8sName(typeName)),
		fmt.Sprintf("  lifecycle: %s", sanitizeK8sName(lifecycle)),
		fmt.Sprintf("  owner: %s", owner),
		fmt.Sprintf("  system: %s", sanitizeK8sName(system)),
	)

	yaml := strings.Join(specLines, "\n") + "\n"

	return map[string]any{
		"repo_path":    repo,
		"name":         sanitizeK8sName(name),
		"owner":        owner,
		"system":       sanitizeK8sName(system),
		"type":         sanitizeK8sName(typeName),
		"lifecycle":    sanitizeK8sName(lifecycle),
		"repo_url":     remoteURL,
		"catalog_yaml": yaml,
		"hints": []string{
			"Save output as catalog-info.yaml in repository root.",
			"Register the component in Backstage catalog locations.",
			"Add API/System entities as your architecture map grows.",
		},
	}
}

func sanitizeK8sName(value string) string {
	v := strings.ToLower(strings.TrimSpace(value))
	v = strings.ReplaceAll(v, "_", "-")
	v = strings.ReplaceAll(v, " ", "-")
	clean := strings.Builder{}
	for _, r := range v {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '-' {
			clean.WriteRune(r)
		}
	}
	out := strings.Trim(clean.String(), "-")
	if out == "" {
		return "component"
	}
	return out
}

func quoteYAMLString(value string) string {
	v := strings.ReplaceAll(value, "\"", "\\\"")
	return "\"" + v + "\""
}

func normalizeGitHubSlug(remoteURL string) string {
	v := strings.TrimSpace(remoteURL)
	v = strings.TrimSuffix(v, ".git")
	v = strings.TrimPrefix(v, "https://github.com/")
	v = strings.TrimPrefix(v, "http://github.com/")
	v = strings.TrimPrefix(v, "git@github.com:")
	return v
}

func uniqueStrings(values []string) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(values))
	for _, v := range values {
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

func runQualityModel() {
	result := map[string]any{
		"model_version": "leanforge-portable-v1",
		"portable_dimensions": []string{
			"maintainability",
			"reliability",
			"security",
			"operability",
			"delivery_health",
			"ai_readiness",
		},
		"language_support": map[string]any{
			"count":     50,
			"languages": topLanguages(),
		},
		"cloud_support": []string{"aws", "azure", "gcp", "kubernetes", "terraform"},
		"usage": map[string]string{
			"primary_tool": "quality",
			"focus":        "portable, reusable quality intelligence from day one",
		},
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(result)
}

func runCatalog() {
	result := catalogPayload()
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(result)
}

func catalogPayload() map[string]any {
	return map[string]any{
		"name":   "leanforge",
		"mode":   "connector-first",
		"intent": "single capability layer for AI coding assistants and terminal workflows",
		"surfaces": map[string]any{
			"cli": []string{
				"leanforge status",
				"leanforge setup",
				"leanforge ask",
				"leanforge quality",
				"leanforge stack",
				"leanforge renovate-scan",
				"leanforge backstage-catalog",
				"leanforge quality-model",
				"leanforge catalog",
				"leanforge connector",
				"leanforge quickstart",
				"leanforge search",
				"leanforge git-status",
				"leanforge git-commits",
				"leanforge git-show",
				"leanforge git-history",
				"leanforge git-blame",
			},
			"mcp_tools": []string{
				"machine_setup_help",
				"machine_setup_status",
				"run_machine_setup",
				"git_status",
				"git_recent_commits",
				"git_show_commit",
				"git_file_history",
				"git_blame",
				"repo_fast_search",
				"repo_quality_intelligence",
				"engineering_stack_intelligence",
				"renovate_scanner",
				"backstage_catalog_generator",
				"quality_model_catalog",
				"connector_capability_catalog",
				"assistant_connection_guide",
			},
		},
		"workflow_contract": map[string]any{
			"execution_order": []string{
				"machine_setup_status",
				"git_status",
				"git_recent_commits",
				"repo_fast_search",
				"repo_quality_intelligence",
				"engineering_stack_intelligence",
			},
			"safety": []string{
				"bounded output",
				"non-destructive defaults",
				"explicit opt-in for setup changes",
			},
			"output_style": "json-first for assistant interoperability",
		},
	}
}

func runConnector() {
	result := connectorGuidePayload()
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(result)
}

func connectorGuidePayload() map[string]any {
	sharedPrompt := "Use LeanForge as the connector layer. Start with machine_setup_status, then git_status, git_recent_commits, repo_fast_search, and only then quality/stack analysis. Run run_machine_setup only if the user explicitly requests environment changes."
	return map[string]any{
		"positioning": "LeanForge provides one stable capability contract across assistants and terminal tooling.",
		"assistants": []map[string]string{
			{
				"name":               "GitHub Copilot Chat",
				"integration":        "MCP server",
				"recommended_server": "leanforge-global",
				"starter_prompt":     sharedPrompt,
			},
			{
				"name":               "Cursor",
				"integration":        "MCP server",
				"recommended_server": "leanforge",
				"starter_prompt":     sharedPrompt,
			},
			{
				"name":               "Claude Code",
				"integration":        "MCP-compatible tool bridge",
				"recommended_server": "leanforge",
				"starter_prompt":     sharedPrompt,
			},
			{
				"name":               "Aider",
				"integration":        "CLI orchestration",
				"recommended_server": "leanforge CLI + JSON output",
				"starter_prompt":     "Use leanforge quickstart --json then run quality and stack checks before patching code.",
			},
			{
				"name":               "Terminal-first workflows",
				"integration":        "direct CLI",
				"recommended_server": "leanforge binary",
				"starter_prompt":     "Run leanforge quickstart, then leanforge ask for intent routing.",
			},
		},
		"portable_cli_sequence": []string{
			"leanforge quickstart --json",
			"leanforge status",
			"leanforge git-status",
			"leanforge git-commits --limit 10",
			"leanforge quality",
			"leanforge stack",
		},
	}
}

func runQuickstart(args []string) {
	fs := flag.NewFlagSet("quickstart", flag.ExitOnError)
	jsonOut := fs.Bool("json", false, "emit quickstart plan as JSON")
	_ = fs.Parse(args)

	repo := repoRoot()
	status := collectStatus(repo)
	steps := []map[string]any{
		{
			"step":        1,
			"title":       "Verify local prerequisites",
			"command":     "leanforge status",
			"why":         "Checks machine setup script and common dependencies before any install action.",
			"recommended": true,
		},
		{
			"step":        2,
			"title":       "Run safe setup mode",
			"command":     "leanforge setup --no-update",
			"why":         "Applies a conservative setup pass without a package index refresh.",
			"recommended": true,
		},
		{
			"step":        3,
			"title":       "Inspect repository state",
			"command":     "leanforge git-status && leanforge git-commits --limit 10",
			"why":         "Gives you an immediate view of repo cleanliness and recent changes.",
			"recommended": true,
		},
		{
			"step":        4,
			"title":       "Run quality snapshot",
			"command":     "leanforge quality",
			"why":         "Generates a readiness scorecard and prioritized recommendations.",
			"recommended": true,
		},
		{
			"step":        5,
			"title":       "Use natural language helper",
			"command":     "leanforge ask \"show git status\"",
			"why":         "Lets new users discover capabilities through plain language.",
			"recommended": true,
		},
	}

	if *jsonOut {
		result := map[string]any{
			"repo_path": repo,
			"profile": map[string]any{
				"os":                  status["os"],
				"brew_installed":      status["brew_installed"],
				"oh_my_zsh_installed": status["oh_my_zsh_installed"],
			},
			"steps": steps,
			"next": []string{
				"leanforge stack",
				"leanforge search --query \"machine_setup_status\"",
				"leanforge ui --port 8787",
			},
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(result)
		return
	}

	logInfo("LeanForge quickstart for first-time users")
	fmt.Printf("1) %s\n", "leanforge status")
	fmt.Println("   Check prerequisites before making changes.")
	fmt.Printf("2) %s\n", "leanforge setup --no-update")
	fmt.Println("   Run conservative machine setup.")
	fmt.Printf("3) %s\n", "leanforge git-status && leanforge git-commits --limit 10")
	fmt.Println("   Review current repository state.")
	fmt.Printf("4) %s\n", "leanforge quality")
	fmt.Println("   Get a quality and AI-readiness baseline.")
	fmt.Printf("5) %s\n", "leanforge ask \"show git status\"")
	fmt.Println("   Explore commands in natural language.")
	fmt.Println()
	logOK("Next: leanforge stack | leanforge ui --port 8787")
}

func runPromptPack(args []string) {
	fs := flag.NewFlagSet("prompt-pack", flag.ExitOnError)
	persona := fs.String("persona", "all", "all|beginner|tech-lead|devops|em")
	jsonOut := fs.Bool("json", false, "emit prompt pack as JSON")
	copyIndex := fs.Int("copy", 0, "print one ready-to-run leanforge ask command by index (1-based)")
	_ = fs.Parse(args)

	pack := map[string][]string{
		"beginner": {
			"I am new to this repo. Use LeanForge quickstart flow and explain each step in plain language.",
			"Use LeanForge to check git status and summarize what I should do first today.",
			"Search for TODO and FIXME with LeanForge, then prioritize the easiest starter tasks.",
			"Run LeanForge quality intelligence and explain the top 3 improvements for a junior dev.",
			"Show me how to verify setup safely before changing my machine.",
		},
		"tech-lead": {
			"Use LeanForge quality and stack intelligence to produce top risks, ownership hints, and a 2-week action plan.",
			"Run LeanForge git insights and summarize delivery health signals from recent commits.",
			"Use LeanForge fast search to find hot spots around auth, payments, and migrations; provide risk notes.",
			"Generate a review checklist based on LeanForge findings for this sprint.",
			"Show a merge-readiness summary using quality signals and missing controls.",
		},
		"devops": {
			"Use LeanForge stack intelligence and return free-only hardening actions for Renovate, SonarQube Community, Trivy, and OWASP ZAP.",
			"Run LeanForge quality model catalog and map coverage to AWS, Azure, GCP, Kubernetes, and Terraform posture.",
			"Use LeanForge to identify missing CI, security, and editor standards, then propose rollout order.",
			"Search the repo for deployment, container, and IaC patterns and summarize operational gaps.",
			"Give me a safe machine setup plan for CLI-only mode with minimal changes.",
		},
		"em": {
			"Use LeanForge outputs to produce an executive summary: current maturity, key risks, and next milestones.",
			"Translate LeanForge quality findings into delivery impact: what might slow cycle time or increase rework.",
			"Provide a team onboarding checklist from LeanForge quickstart and quality recommendations.",
			"Show a monthly improvement plan with low, medium, and high effort items based on LeanForge insights.",
			"Create a communication-ready status update I can share with leadership from LeanForge signals.",
		},
	}

	valid := map[string]bool{"all": true, "beginner": true, "tech-lead": true, "devops": true, "em": true}
	if !valid[*persona] {
		logError("invalid --persona value; use all|beginner|tech-lead|devops|em")
		os.Exit(2)
	}
	if *copyIndex < 0 {
		logError("invalid --copy value; must be >= 0")
		os.Exit(2)
	}

	if *jsonOut {
		result := map[string]any{
			"persona":  *persona,
			"profiles": map[string][]string{},
		}
		profiles := result["profiles"].(map[string][]string)
		if *persona == "all" {
			for k, prompts := range pack {
				profiles[k] = prompts
			}
		} else {
			profiles[*persona] = pack[*persona]
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		_ = enc.Encode(result)
		return
	}

	personaTitles := map[string]string{
		"beginner":  "Beginner Developer",
		"tech-lead": "Tech Lead",
		"devops":    "DevOps / Platform Engineer",
		"em":        "Engineering Manager",
	}

	printPersona := func(name string, prompts []string) {
		title := personaTitles[name]
		if title == "" {
			title = name
		}
		fmt.Println(paint(ansiCyan, "LeanForge Prompt Pack"))
		fmt.Println(paint(ansiBlue, "---------------------"))
		fmt.Printf("Persona: %s\n\n", paint(ansiGreen, title))

		for i, p := range prompts {
			wrapped := wrapWords(p, 74)
			if len(wrapped) == 0 {
				continue
			}
			fmt.Printf("[%02d] %s\n", i+1, wrapped[0])
			for _, line := range wrapped[1:] {
				fmt.Printf("     %s\n", line)
			}
		}

		fmt.Println()
		fmt.Println("Actions:")
		fmt.Printf("  Copy one ready command: leanforge prompt-pack --persona %s --copy 1\n", name)
		fmt.Printf("  Export JSON:            leanforge prompt-pack --persona %s --json\n", name)
		fmt.Println()
	}

	if *copyIndex > 0 {
		if *persona == "all" {
			logError("--copy requires a specific --persona (not all)")
			os.Exit(2)
		}
		prompts := pack[*persona]
		if *copyIndex > len(prompts) {
			logError(fmt.Sprintf("invalid --copy index; choose 1..%d", len(prompts)))
			os.Exit(2)
		}
		fmt.Printf("leanforge ask %q\n", prompts[*copyIndex-1])
		return
	}

	if *persona == "all" {
		order := []string{"beginner", "tech-lead", "devops", "em"}
		for _, name := range order {
			printPersona(name, pack[name])
		}
		logInfo("Use --persona to narrow output: beginner|tech-lead|devops|em")
		logInfo("Use --json for machine-readable output")
		logInfo("Use --copy N to print one ready command")
		return
	}

	printPersona(*persona, pack[*persona])
}

func wrapWords(text string, width int) []string {
	if width < 16 {
		return []string{strings.TrimSpace(text)}
	}
	words := strings.Fields(strings.TrimSpace(text))
	if len(words) == 0 {
		return []string{}
	}

	lines := []string{}
	line := words[0]
	for _, w := range words[1:] {
		if len(line)+1+len(w) <= width {
			line += " " + w
			continue
		}
		lines = append(lines, line)
		line = w
	}
	lines = append(lines, line)
	return lines
}

func runUI(args []string) {
	fs := flag.NewFlagSet("ui", flag.ExitOnError)
	host := fs.String("host", "127.0.0.1", "bind host")
	port := fs.Int("port", 8787, "bind port")
	openBrowser := fs.Bool("open", true, "open browser automatically")
	logThemeFlag := fs.String("log-theme", logTheme, "default|compact|verbose")
	_ = fs.Parse(args)
	setLogTheme(*logThemeFlag)

	mux := http.NewServeMux()
	repo := repoRoot()

	mux.HandleFunc("/api/status", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, collectStatus(repo))
	})
	mux.HandleFunc("/api/quality", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, collectQuality(repo, true, true))
	})
	mux.HandleFunc("/api/stack", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, computeStackIntelligence(repo, true, true))
	})
	mux.HandleFunc("/api/model", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, map[string]any{
			"model_version":       "leanforge-portable-v1",
			"portable_dimensions": []string{"maintainability", "reliability", "security", "operability", "delivery_health", "ai_readiness"},
			"languages":           topLanguages(),
			"cloud_support":       []string{"aws", "azure", "gcp", "kubernetes", "terraform"},
		})
	})
	mux.HandleFunc("/api/connector", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, connectorGuidePayload())
	})
	mux.HandleFunc("/api/catalog", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, catalogPayload())
	})
	mux.HandleFunc("/api/renovate", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, collectRenovateScan(repo))
	})
	mux.HandleFunc("/api/backstage", func(w http.ResponseWriter, r *http.Request) {
		owner := strings.TrimSpace(r.URL.Query().Get("owner"))
		if owner == "" {
			owner = "group:default/platform"
		}
		desc := strings.TrimSpace(r.URL.Query().Get("description"))
		if desc == "" {
			desc = "LeanForge component"
		}
		writeJSON(w, generateBackstageCatalog(repo, filepath.Base(repo), owner, "developer-tooling", "service", "production", desc))
	})
	mux.HandleFunc("/", func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(uiHTML()))
	})

	addr := *host + ":" + strconv.Itoa(*port)
	url := "http://" + addr
	logOK("LeanForge UI running at " + url)
	if *openBrowser {
		logInfo("Opening browser")
		go openURL(url)
	}
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		logError(err.Error())
		os.Exit(2)
	}
}

func writeJSON(w http.ResponseWriter, payload any) {
	w.Header().Set("Content-Type", "application/json")
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	_ = enc.Encode(payload)
}

func collectStatus(repo string) map[string]any {
	script := filepath.Join(repo, "machine-setup.sh")
	brew := ""
	if p, err := exec.LookPath("brew"); err == nil {
		brew = p
	}
	ohm := filepath.Join(os.Getenv("HOME"), ".oh-my-zsh")
	if zsh := os.Getenv("ZSH"); zsh != "" {
		ohm = zsh
	}
	_, ohmErr := os.Stat(ohm)
	_, scriptErr := os.Stat(script)
	return map[string]any{
		"repo_path":           repo,
		"script_path":         script,
		"script_exists":       scriptErr == nil,
		"script_executable":   scriptErr == nil && isExecutable(script),
		"brew_installed":      brew != "",
		"brew_path":           brew,
		"oh_my_zsh_installed": ohmErr == nil,
		"oh_my_zsh_path":      ohm,
		"os":                  runtime.GOOS,
	}
}

func collectQuality(repo string, includeRecommendations bool, strictFreeOnly bool) map[string]any {
	has := func(path string) bool {
		_, err := os.Stat(filepath.Join(repo, path))
		return err == nil
	}
	checks := []qualityCheck{
		{"readme", has("README.md"), 10, "Add a clear README with quick start and architecture overview.", "high"},
		{"license", has("LICENSE"), 6, "Add an explicit license to clarify usage rights.", "low"},
		{"gitignore", has(".gitignore"), 6, "Add .gitignore to avoid committing local artifacts/secrets.", "low"},
		{"ci_workflow", has(".github/workflows"), 10, "Add CI workflows for lint/test/build validation on each PR.", "high"},
		{"tests", has("tests") || has("test") || has("__tests__"), 12, "Add automated tests and run them in CI.", "high"},
		{"project_manifest", has("pyproject.toml") || has("package.json") || has("go.mod"), 10, "Add a project manifest.", "high"},
		{"lint_config", has("pyproject.toml") || has(".ruff.toml") || has(".eslintrc") || has(".eslintrc.js"), 8, "Add linting config and enforce checks.", "medium"},
		{"ai_integration", has("mcp_server") || has(".vscode/mcp.json"), 8, "Add MCP tool endpoints for AI-native workflows.", "medium"},
		{"onboarding_docs", has("docs/quickstart.md") || has("docs/machine-setup-guide.md"), 8, "Add quickstart docs for onboarding.", "medium"},
		{"automation_scripts", has("scripts"), 6, "Add scripts/ for repeatable automation.", "low"},
		{"security_basics", has(".env.sample") || has(".env.example") || has("SECURITY.md"), 8, "Add env templates/security guidance.", "medium"},
		{"editor_standards", has(".vscode/settings.json"), 8, "Add shared editor settings.", "medium"},
		{"renovate_config", has("renovate.json") || has("renovate.json5") || has(".renovaterc") || has(".renovaterc.json"), 6, "Add Renovate configuration for dependency hygiene and safe auto-updates.", "low"},
		{"sonar_config", has("sonar-project.properties") || has(".sonarcloud.properties"), 6, "Add SonarQube Community settings and connect quality gate in CI.", "low"},
		{"trivy_config", has(".trivyignore") || has("trivy.yaml") || has(".trivy.yaml"), 6, "Add Trivy config and run vulnerability scans across code, IaC, and images.", "low"},
		{"dast_profile_free", has("zap.yaml") || has("zap.yml") || has(".zap/rules.tsv") || has("security/dast/zap.yaml"), 6, "Add OWASP ZAP DAST profile with authenticated scan scope for web/API surfaces.", "low"},
	}

	maxPoints := 0
	earned := 0
	passed := 0
	findings := make([]map[string]any, 0, len(checks))
	recs := make([]map[string]string, 0, len(checks))
	for _, c := range checks {
		maxPoints += c.Weight
		if c.Passed {
			earned += c.Weight
			passed++
		}
		findings = append(findings, map[string]any{"id": c.ID, "passed": c.Passed, "weight": c.Weight, "impact": c.Impact})
		if !c.Passed && includeRecommendations {
			recs = append(recs, map[string]string{"id": c.ID, "action": c.Action})
		}
	}
	score := 0
	if maxPoints > 0 {
		score = int(float64(earned) / float64(maxPoints) * 100.0)
	}
	maturity := "early"
	if score >= 90 {
		maturity = "elite"
	} else if score >= 75 {
		maturity = "strong"
	} else if score >= 55 {
		maturity = "developing"
	}

	stack := computeStackIntelligence(repo, includeRecommendations, strictFreeOnly)

	return map[string]any{
		"repo_path":     repo,
		"model_version": "leanforge-portable-v1",
		"portable_concepts": map[string]any{
			"dimensions":              []string{"maintainability", "reliability", "security", "operability", "delivery_health", "ai_readiness"},
			"top_languages_supported": 50,
			"multi_cloud_ready":       true,
		},
		"score":                          score,
		"maturity":                       maturity,
		"checks_passed":                  passed,
		"checks_total":                   len(checks),
		"portable_dimensions":            portableDimensions(repo, checks),
		"detected_languages":             detectLanguages(repo, 50),
		"cloud_posture":                  detectCloudPosture(repo),
		"engineering_stack_intelligence": stack,
		"findings":                       findings,
		"recommendations":                recs,
	}
}

func computeStackIntelligence(repo string, includeRecommendations bool, strictFreeOnly bool) map[string]any {
	type stackTool struct {
		ID         string
		Configured bool
		Installed  bool
		Weight     int
		Purpose    string
		Action     string
	}
	hasAny := func(paths ...string) bool {
		for _, p := range paths {
			if _, err := os.Stat(filepath.Join(repo, p)); err == nil {
				return true
			}
		}
		return false
	}
	tools := []stackTool{
		{"renovate", hasAny("renovate.json", "renovate.json5", ".renovaterc", ".renovaterc.json", ".github/renovate.json"), commandExists("renovate"), 25, "dependency freshness and automated update governance", "Add Renovate config and schedule policy with guarded auto-merge rules."},
		{"sonar_community", hasAny("sonar-project.properties", ".sonarcloud.properties"), commandExists("sonar-scanner"), 25, "code quality and maintainability gate", "Add SonarQube Community config and enforce PR quality gate in CI."},
		{"trivy", hasAny(".trivyignore", "trivy.yaml", ".trivy.yaml"), commandExists("trivy"), 25, "SCA, IaC, and container vulnerability scanning", "Add Trivy baseline config and run FS/IaC/image scans in CI."},
		{"owasp_zap", hasAny("zap.yaml", "zap.yml", ".zap/rules.tsv", "security/dast/zap.yaml", "security/dast/zap.yml"), commandExists("zap.sh") || commandExists("zaproxy"), 25, "free DAST posture for web/API attack-surface validation", "Define OWASP ZAP DAST profile (auth flow, scope, exclusions) and run scheduled scans."},
	}

	paidMarkers := map[string][]string{
		"burpsuite": {"burp.config", "burp.json", "security/dast/burp.config", "security/dast/burp.json"},
		"snyk":      {".snyk", ".github/workflows/snyk.yml", ".github/workflows/snyk.yaml"},
		"checkmarx": {"checkmarx.yml", "checkmarx.yaml", ".checkmarx"},
		"veracode":  {"veracode.yml", "veracode.yaml", ".veracode"},
		"blackduck": {"blackduck.yml", "blackduck.yaml", ".blackduck"},
	}
	violations := make([]map[string]string, 0)
	for tool, markers := range paidMarkers {
		for _, marker := range markers {
			if _, err := os.Stat(filepath.Join(repo, marker)); err == nil {
				violations = append(violations, map[string]string{
					"tool":                  tool,
					"evidence":              marker,
					"required_oss_fallback": "renovate+sonarqube-community+trivy+owasp-zap",
				})
				break
			}
		}
	}

	earned := 0
	findings := make([]map[string]any, 0, len(tools))
	recs := make([]map[string]string, 0, len(tools)+1)
	for _, t := range tools {
		if t.Configured && t.Installed {
			earned += t.Weight
		} else if includeRecommendations {
			recs = append(recs, map[string]string{"id": t.ID, "action": t.Action})
		}
		findings = append(findings, map[string]any{
			"id":         t.ID,
			"configured": t.Configured,
			"installed":  t.Installed,
			"ready":      t.Configured && t.Installed,
			"weight":     t.Weight,
			"purpose":    t.Purpose,
		})
	}

	gatePassed := len(violations) == 0 || !strictFreeOnly
	if strictFreeOnly && includeRecommendations && len(violations) > 0 {
		recs = append(recs, map[string]string{
			"id":     "free_only_gate",
			"action": "Paid security/quality markers detected. Add or retain OSS fallback stack and remove paid-only coupling.",
		})
	}

	maturity := "bootstrap"
	if earned >= 85 {
		maturity = "integrated"
	} else if earned >= 50 {
		maturity = "partial"
	}

	return map[string]any{
		"stack":            "renovate+sonarqube-community+trivy+owasp-zap",
		"license_policy":   "free-to-use",
		"strict_free_only": strictFreeOnly,
		"gate_passed":      gatePassed,
		"gate_violations":  violations,
		"score":            earned,
		"maturity":         maturity,
		"findings":         findings,
		"recommendations":  recs,
	}
}

func portableDimensions(repo string, checks []qualityCheck) []map[string]any {
	state := map[string]bool{}
	for _, c := range checks {
		state[c.ID] = c.Passed
	}
	cloud := detectCloudPosture(repo)
	cloudK8s, _ := cloud["kubernetes_detected"].(bool)
	cloudTf, _ := cloud["terraform_detected"].(bool)

	scoreDimension := func(items ...[2]int) int {
		maxPoints := 0
		earned := 0
		for _, item := range items {
			if item[0] == 1 {
				earned += item[1]
			}
			maxPoints += item[1]
		}
		if maxPoints == 0 {
			return 0
		}
		return int(float64(earned) / float64(maxPoints) * 100.0)
	}
	boolInt := func(v bool) int {
		if v {
			return 1
		}
		return 0
	}

	return []map[string]any{
		{"name": "maintainability", "score": scoreDimension([2]int{boolInt(state["readme"]), 2}, [2]int{boolInt(state["lint_config"]), 2}, [2]int{boolInt(state["onboarding_docs"]), 1}, [2]int{boolInt(state["automation_scripts"]), 1})},
		{"name": "reliability", "score": scoreDimension([2]int{boolInt(state["tests"]), 3}, [2]int{boolInt(state["ci_workflow"]), 2})},
		{"name": "security", "score": scoreDimension([2]int{boolInt(state["security_basics"]), 3}, [2]int{boolInt(state["gitignore"]), 2}, [2]int{boolInt(state["ci_workflow"]), 1})},
		{"name": "operability", "score": scoreDimension([2]int{boolInt(cloudTf), 2}, [2]int{boolInt(cloudK8s), 2}, [2]int{boolInt(state["onboarding_docs"]), 1})},
		{"name": "delivery_health", "score": scoreDimension([2]int{boolInt(state["ci_workflow"]), 3}, [2]int{boolInt(state["project_manifest"]), 2}, [2]int{boolInt(state["tests"]), 2})},
		{"name": "ai_readiness", "score": scoreDimension([2]int{boolInt(state["ai_integration"]), 3}, [2]int{boolInt(state["editor_standards"]), 2}, [2]int{boolInt(state["onboarding_docs"]), 1})},
	}
}

func detectCloudPosture(repo string) map[string]any {
	paths := collectPaths(repo, 20000)
	joined := strings.ToLower(strings.Join(paths, "\n"))
	aws := strings.Contains(joined, "aws") || strings.Contains(joined, "cloudformation") || strings.Contains(joined, "sam") || strings.Contains(joined, "cdk")
	azure := strings.Contains(joined, "azure") || strings.Contains(joined, "bicep") || strings.Contains(joined, "azure-pipelines")
	gcp := strings.Contains(joined, "gcp") || strings.Contains(joined, "google") || strings.Contains(joined, "cloudbuild") || strings.Contains(joined, "gke")
	k8s := strings.Contains(joined, "k8s") || strings.Contains(joined, "kubernetes") || strings.Contains(joined, "helm") || strings.Contains(joined, "chart.yaml")
	terraform := false
	for _, p := range paths {
		if strings.HasSuffix(strings.ToLower(p), ".tf") {
			terraform = true
			break
		}
	}
	providers := make([]string, 0, 3)
	if aws {
		providers = append(providers, "aws")
	}
	if azure {
		providers = append(providers, "azure")
	}
	if gcp {
		providers = append(providers, "gcp")
	}
	posture := "cloud-agnostic"
	if len(providers) >= 2 {
		posture = "multi-cloud"
	} else if len(providers) == 1 {
		posture = "single-cloud"
	}
	return map[string]any{"posture": posture, "providers": providers, "kubernetes_detected": k8s, "terraform_detected": terraform}
}

func detectLanguages(repo string, maxLanguages int) []map[string]any {
	extMap := map[string]string{}
	for lang, exts := range languageExtensions() {
		for _, ext := range exts {
			extMap[ext] = lang
		}
	}
	counts := map[string]int{}
	paths := collectPaths(repo, 20000)
	for _, p := range paths {
		ext := strings.ToLower(filepath.Ext(p))
		if ext == "" {
			continue
		}
		if lang, ok := extMap[ext]; ok {
			counts[lang]++
		}
	}
	total := 0
	for _, c := range counts {
		total += c
	}
	if total == 0 {
		return []map[string]any{}
	}
	type kv struct {
		K string
		V int
	}
	items := make([]kv, 0, len(counts))
	for k, v := range counts {
		items = append(items, kv{K: k, V: v})
	}
	sort.Slice(items, func(i, j int) bool { return items[i].V > items[j].V })
	limit := max(1, min(maxLanguages, len(items)))
	result := make([]map[string]any, 0, limit)
	for _, item := range items[:limit] {
		result = append(result, map[string]any{
			"language":      item.K,
			"files":         item.V,
			"share_percent": float64(int((float64(item.V)/float64(total))*10000)) / 100.0,
		})
	}
	return result
}

func collectPaths(repo string, maxFiles int) []string {
	ignored := map[string]bool{".git": true, ".venv": true, "venv": true, "node_modules": true, "dist": true, "build": true, ".next": true, "coverage": true, "target": true, "vendor": true, "__pycache__": true}
	paths := make([]string, 0, min(maxFiles, 1000))
	_ = filepath.WalkDir(repo, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		name := d.Name()
		if d.IsDir() && ignored[name] {
			return filepath.SkipDir
		}
		if !d.IsDir() {
			rel, relErr := filepath.Rel(repo, path)
			if relErr == nil {
				paths = append(paths, rel)
			}
			if len(paths) >= maxFiles {
				return filepath.SkipAll
			}
		}
		return nil
	})
	return paths
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func topLanguages() []string {
	return []string{
		"Python", "JavaScript", "TypeScript", "Java", "Go", "C", "C++", "C#", "Rust", "Kotlin",
		"Swift", "PHP", "Ruby", "Scala", "Dart", "Elixir", "Erlang", "Haskell", "Lua", "R",
		"Julia", "Perl", "Objective-C", "Shell", "PowerShell", "Groovy", "Clojure", "F#", "OCaml", "Nim",
		"Zig", "Solidity", "Apex", "ABAP", "Fortran", "COBOL", "Visual Basic .NET", "Assembly", "SQL", "PL/SQL",
		"T-SQL", "HTML", "CSS", "Sass", "YAML", "JSON", "TOML", "HCL", "Protocol Buffers", "Markdown",
	}
}

func languageExtensions() map[string][]string {
	return map[string][]string{
		"Python": {".py"}, "JavaScript": {".js", ".mjs", ".cjs"}, "TypeScript": {".ts", ".tsx"}, "Java": {".java"}, "Go": {".go"},
		"C": {".c", ".h"}, "C++": {".cc", ".cpp", ".cxx", ".hpp", ".hh", ".hxx"}, "C#": {".cs"}, "Rust": {".rs"}, "Kotlin": {".kt", ".kts"},
		"Swift": {".swift"}, "PHP": {".php"}, "Ruby": {".rb"}, "Scala": {".scala"}, "Dart": {".dart"}, "Elixir": {".ex", ".exs"},
		"Erlang": {".erl", ".hrl"}, "Haskell": {".hs"}, "Lua": {".lua"}, "R": {".r"}, "Julia": {".jl"}, "Perl": {".pl", ".pm"},
		"Objective-C": {".m", ".mm"}, "Shell": {".sh", ".bash", ".zsh"}, "PowerShell": {".ps1", ".psm1"}, "Groovy": {".groovy"},
		"Clojure": {".clj", ".cljs"}, "F#": {".fs", ".fsi", ".fsx"}, "OCaml": {".ml", ".mli"}, "Nim": {".nim"}, "Zig": {".zig"},
		"Solidity": {".sol"}, "Apex": {".cls", ".trigger"}, "ABAP": {".abap"}, "Fortran": {".f", ".f90", ".f95"}, "COBOL": {".cob", ".cbl"},
		"Visual Basic .NET": {".vb"}, "Assembly": {".asm", ".s"}, "SQL": {".sql"}, "PL/SQL": {".pls", ".pkb", ".pks"}, "T-SQL": {".tsql"},
		"HTML": {".html", ".htm"}, "CSS": {".css"}, "Sass": {".scss", ".sass"}, "YAML": {".yaml", ".yml"}, "JSON": {".json"},
		"TOML": {".toml"}, "HCL": {".hcl", ".tf", ".tfvars"}, "Protocol Buffers": {".proto"}, "Markdown": {".md"},
	}
}

func openURL(url string) {
	var cmd *exec.Cmd
	if runtime.GOOS == "darwin" {
		cmd = exec.Command("open", url)
	} else {
		cmd = exec.Command("xdg-open", url)
	}
	_ = cmd.Start()
}

func uiHTML() string {
	return `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1" />
	<title>LeanForge Intelligence Hub</title>
  <style>
		:root {
			--bg:#071726;
			--panel:#0f2436;
			--panel-2:#15324a;
			--text:#e4f2ff;
			--muted:#9ec4e4;
			--ok:#27c380;
			--warn:#f4b74a;
			--bad:#ef6a5b;
			--accent:#61dafb;
			--line:#24506f;
		}
		* { box-sizing: border-box; }
		body {
			margin:0;
			font-family: "Avenir Next", "Segoe UI", sans-serif;
			color:var(--text);
			background:
				radial-gradient(1400px 700px at 12% 0%, #174567 0%, #0d2740 38%, transparent 60%),
				radial-gradient(1200px 600px at 95% 10%, #103451 0%, transparent 55%),
				linear-gradient(180deg, #06111c 0%, #0b1d2e 100%);
			min-height:100vh;
		}
		.wrap { max-width:1220px; margin:26px auto 36px; padding:0 16px; }
		.hero {
			background: linear-gradient(135deg, rgba(10,42,67,.95), rgba(13,60,90,.82));
			border:1px solid var(--line);
			border-radius:16px;
			padding:18px;
			margin-bottom:14px;
		}
		h1 { margin:0; font-size:29px; letter-spacing:.2px; }
		.sub { margin-top:6px; color:var(--muted); font-size:13px; }
		.toolbar { display:flex; gap:8px; margin-top:14px; flex-wrap:wrap; }
		.grid { display:grid; grid-template-columns: repeat(auto-fit,minmax(260px,1fr)); gap:12px; }
		.card {
			background: linear-gradient(180deg, rgba(21,50,74,.95), rgba(12,31,47,.95));
			border:1px solid var(--line);
			border-radius:14px;
			padding:14px;
			box-shadow: 0 8px 24px rgba(3,12,20,.22);
		}
		.kpi { font-size:34px; font-weight:760; margin-top:4px; }
		.muted { color:var(--muted); font-size:12px; }
		.panel-title { font-weight:680; margin:0 0 8px; }
		.badge { padding:4px 10px; border-radius:999px; font-size:12px; display:inline-block; }
		.ok { background:#13412e; color:#9df3cc; }
		.warn { background:#463310; color:#ffd995; }
		.bad { background:#4d1f21; color:#ffb0a8; }
		.table { width:100%; border-collapse:collapse; font-size:12px; }
		.table th, .table td { text-align:left; padding:6px 4px; border-bottom:1px solid rgba(158,196,228,.16); }
		.table th { color:#b7d8f2; font-weight:650; }
		.list { margin:0; padding-left:18px; font-size:12px; line-height:1.5; }
		pre {
			white-space:pre-wrap;
			word-break:break-word;
			margin:0;
			background:#081825;
			border:1px solid rgba(158,196,228,.2);
			border-radius:10px;
			padding:10px;
			max-height:320px;
			overflow:auto;
			font-size:12px;
			color:#cbe9ff;
		}
		details { border:1px solid rgba(158,196,228,.2); border-radius:10px; padding:8px 10px; margin-top:8px; background:rgba(5,16,26,.35); }
		summary { cursor:pointer; font-size:12px; color:#b9d7ef; }
		.row { display:flex; align-items:center; justify-content:space-between; gap:8px; }
		.assist-grid { display:grid; grid-template-columns: repeat(auto-fit,minmax(220px,1fr)); gap:10px; }
		.assist { border:1px solid rgba(158,196,228,.2); border-radius:10px; padding:10px; background:rgba(9,23,36,.5); }
		.assist h4 { margin:0 0 4px; font-size:14px; }
		.pill { display:inline-block; margin-top:6px; padding:3px 8px; border-radius:999px; font-size:11px; background:rgba(97,218,251,.2); color:#bfefff; }
		button {
			background: linear-gradient(180deg, #68dcfb, #44c3ee);
			color:#08324a;
			border:0;
			border-radius:9px;
			padding:8px 11px;
			font-weight:700;
			cursor:pointer;
		}
		button.alt {
			background: transparent;
			color:#c4e8ff;
			border:1px solid rgba(158,196,228,.35);
		}
		@media (max-width: 700px) {
			h1 { font-size:24px; }
			.kpi { font-size:28px; }
		}
  </style>
</head>
<body>
  <div class="wrap">
		<div class="hero">
			<div class="row">
				<h1>LeanForge Intelligence Hub</h1>
				<span id="statusBadge" class="badge warn">loading</span>
			</div>
			<div class="sub">Unified view for machine readiness, engineering stack intelligence, assistant connection guidance, Renovate policy checks, and Backstage onboarding metadata.</div>
			<div class="toolbar">
				<button onclick="refreshAll()">Refresh All</button>
				<button class="alt" onclick="toggleRaw()">Toggle Raw JSON</button>
			</div>
    </div>

    <div class="grid">
			<div class="card"><div class="muted">Repository Quality</div><div id="qualityScore" class="kpi">-</div><div id="qualityMaturity" class="muted">-</div></div>
			<div class="card"><div class="muted">Engineering Stack Intelligence</div><div id="stackScore" class="kpi">-</div><div id="stackMaturity" class="muted">-</div></div>
			<div class="card"><div class="muted">Free-Only Policy Gate</div><div id="gate" class="kpi">-</div><div id="gateInfo" class="muted">-</div></div>
			<div class="card"><div class="muted">Detected Languages</div><div id="langCount" class="kpi">-</div><div class="muted">Top 50 language model support</div></div>
    </div>

		<div class="grid" style="margin-top:12px;">
			<div class="card">
				<div class="panel-title">Quality Drilldown</div>
				<table class="table" id="qualityTable"><thead><tr><th>Check</th><th>Pass</th><th>Weight</th><th>Impact</th></tr></thead><tbody></tbody></table>
				<details><summary>Recommendations</summary><ul id="qualityRecs" class="list"></ul></details>
			</div>
			<div class="card">
				<div class="panel-title">Engineering Stack Drilldown</div>
				<table class="table" id="stackTable"><thead><tr><th>Tool</th><th>Ready</th><th>Configured</th><th>Installed</th></tr></thead><tbody></tbody></table>
				<details><summary>Stack Actions</summary><ul id="stackRecs" class="list"></ul></details>
			</div>
			<div class="card">
				<div class="panel-title">Environment Snapshot</div>
				<pre id="statusJson"></pre>
				<details><summary>Cloud Posture</summary><pre id="cloudJson"></pre></details>
			</div>
		</div>

		<div class="grid" style="margin-top:12px;">
			<div class="card">
				<div class="panel-title">Assistant Connection Guide</div>
				<div id="assistants" class="assist-grid"></div>
				<details><summary>Starter Sequence</summary><pre id="connectorSequence"></pre></details>
			</div>
			<div class="card">
				<div class="panel-title">Renovate Scanner</div>
				<pre id="renovateSummary"></pre>
				<details><summary>Suggested Renovate Config</summary><pre id="renovateTemplate"></pre></details>
			</div>
		</div>

		<div class="grid" style="margin-top:12px;">
			<div class="card">
				<div class="panel-title">Backstage Catalog Generator</div>
				<pre id="backstageYaml"></pre>
			</div>
			<div class="card">
				<div class="panel-title">Capability Catalog</div>
				<pre id="catalogJson"></pre>
			</div>
			<div class="card" id="rawPane" style="display:none;">
				<div class="panel-title">Raw Data Bundle</div>
				<pre id="rawJson"></pre>
			</div>
    </div>
  </div>
  <script>
		async function fetchJson(url){
			const r = await fetch(url);
			return await r.json();
		}
		function badge(el, kind, txt){ el.className='badge '+kind; el.textContent=txt; }
		function boolDot(v){ return v ? 'yes' : 'no'; }
		function gateBadge(v){ return v ? 'ok' : 'bad'; }
		function toggleRaw(){
			const pane = document.getElementById('rawPane');
			pane.style.display = pane.style.display === 'none' ? 'block' : 'none';
		}
		function fillQualityRows(items){
			const body = document.querySelector('#qualityTable tbody');
			body.innerHTML = '';
			(items || []).forEach((it) => {
				const row = document.createElement('tr');
				row.innerHTML = '<td>' + it.id + '</td><td>' + (it.passed ? 'pass' : 'fail') + '</td><td>' + it.weight + '</td><td>' + it.impact + '</td>';
				body.appendChild(row);
			});
		}
		function fillStackRows(items){
			const body = document.querySelector('#stackTable tbody');
			body.innerHTML = '';
			(items || []).forEach((it) => {
				const row = document.createElement('tr');
				row.innerHTML = '<td>' + it.id + '</td><td>' + boolDot(it.ready) + '</td><td>' + boolDot(it.configured) + '</td><td>' + boolDot(it.installed) + '</td>';
				body.appendChild(row);
			});
		}
		function fillList(id, items, projector){
			const el = document.getElementById(id);
			el.innerHTML = '';
			(items || []).forEach((it) => {
				const li = document.createElement('li');
				li.textContent = projector(it);
				el.appendChild(li);
			});
			if (!items || items.length === 0) {
				const li = document.createElement('li');
				li.textContent = 'No actions required';
				el.appendChild(li);
			}
		}
		function renderAssistants(list){
			const wrap = document.getElementById('assistants');
			wrap.innerHTML = '';
			(list || []).forEach((a) => {
				const item = document.createElement('div');
				item.className = 'assist';
				item.innerHTML = '<h4>' + a.name + '</h4>'
					+ '<div class="muted">' + a.integration + '</div>'
					+ '<div class="pill">' + a.recommended_server + '</div>'
					+ '<div style="margin-top:6px;font-size:12px;line-height:1.4;">' + a.starter_prompt + '</div>';
				wrap.appendChild(item);
			});
		}

    async function refreshAll(){
			const [status, quality, stack, connector, catalog, renovate, backstage] = await Promise.all([
				fetchJson('/api/status'),
				fetchJson('/api/quality'),
				fetchJson('/api/stack'),
				fetchJson('/api/connector'),
				fetchJson('/api/catalog'),
				fetchJson('/api/renovate'),
				fetchJson('/api/backstage')
			]);

      document.getElementById('qualityScore').textContent = quality.score;
      document.getElementById('qualityMaturity').textContent = quality.maturity;
      document.getElementById('stackScore').textContent = stack.score;
      document.getElementById('stackMaturity').textContent = stack.maturity;
			document.getElementById('langCount').textContent = (quality.detected_languages || []).length;
      document.getElementById('gate').textContent = stack.gate_passed ? 'PASS' : 'FAIL';
			document.getElementById('gateInfo').textContent = stack.strict_free_only ? 'strict free-only enabled' : 'strict free-only disabled';

      document.getElementById('statusJson').textContent = JSON.stringify(status, null, 2);
      document.getElementById('cloudJson').textContent = JSON.stringify(quality.cloud_posture || {}, null, 2);

			fillQualityRows(quality.findings || []);
			fillStackRows(stack.findings || []);
			fillList('qualityRecs', quality.recommendations || [], (x) => x.id + ': ' + x.action);
			fillList('stackRecs', stack.recommendations || [], (x) => x.id + ': ' + x.action);

			renderAssistants(connector.assistants || []);
			document.getElementById('connectorSequence').textContent = JSON.stringify(connector.portable_cli_sequence || [], null, 2);

			document.getElementById('renovateSummary').textContent = JSON.stringify({
				ecosystems: renovate.ecosystems,
				score: renovate.score,
				config_present: renovate.config_present,
				findings: renovate.findings,
				recommendations: renovate.recommendations
			}, null, 2);
			document.getElementById('renovateTemplate').textContent = JSON.stringify(renovate.baseline_config || {}, null, 2);

			document.getElementById('backstageYaml').textContent = backstage.catalog_yaml || JSON.stringify(backstage, null, 2);
			document.getElementById('catalogJson').textContent = JSON.stringify({
				mode: catalog.mode,
				intent: catalog.intent,
				workflow_contract: catalog.workflow_contract,
				mcp_tools: (catalog.surfaces || {}).mcp_tools || []
			}, null, 2);

			document.getElementById('rawJson').textContent = JSON.stringify({status, quality, stack, connector, catalog, renovate, backstage}, null, 2);

			const statusKind = status.script_exists ? 'ok' : 'warn';
			const gateKind = gateBadge(stack.gate_passed);
			badge(document.getElementById('statusBadge'), gateKind === 'bad' ? 'bad' : statusKind, stack.gate_passed ? 'operational' : 'action required');
    }
    refreshAll();
  </script>
</body></html>`
}

func runMCP() {
	cmd := exec.Command("uv", "run", "python", "-m", "mcp_server.server")
	cmd.Dir = repoRoot()
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin
	if err := cmd.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
