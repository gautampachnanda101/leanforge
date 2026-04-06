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
	case "quality-model":
		runQualityModel()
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
	fmt.Println("  version        Show version")
	fmt.Println("  status         Check machine setup prerequisites")
	fmt.Println("  setup          Run machine-setup.sh")
	fmt.Println("  ask            Natural language command routing")
	fmt.Println("  quality        Repo quality intelligence scorecard")
	fmt.Println("  stack          Free engineering stack readiness")
	fmt.Println("  quality-model  Portable quality model metadata")
	fmt.Println("  ui             Launch lightweight local web UI")
	fmt.Println("  git-status     Show git status")
	fmt.Println("  git-commits    Show recent commits")
	fmt.Println("  git-show       Show commit details")
	fmt.Println("  git-history    Show file history")
	fmt.Println("  git-blame      Show line blame")
	fmt.Println("  search         Fast repo search via rg")
	fmt.Println("  mcp            Run Python MCP server")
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
	case strings.Contains(question, "stack") || strings.Contains(question, "renovate") || strings.Contains(question, "sonar") || strings.Contains(question, "trivy") || strings.Contains(question, "zap"):
		runStack([]string{})
	case strings.Contains(question, "model") || strings.Contains(question, "portable") || strings.Contains(question, "multicloud") || strings.Contains(question, "multilanguage"):
		runQualityModel()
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
		gitArgs = append([]string{"show", "--no-patch", "--stat", "--format=fuller", *commit})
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
		"repo_path":      repo,
		"model_version":  "leanforge-portable-v1",
		"portable_concepts": map[string]any{
			"dimensions": []string{"maintainability", "reliability", "security", "operability", "delivery_health", "ai_readiness"},
			"top_languages_supported": 50,
			"multi_cloud_ready": true,
		},
		"score":          score,
		"maturity":       maturity,
		"checks_passed":  passed,
		"checks_total":   len(checks),
		"portable_dimensions": portableDimensions(repo, checks),
		"detected_languages":  detectLanguages(repo, 50),
		"cloud_posture":       detectCloudPosture(repo),
		"engineering_stack_intelligence": computeStackIntelligence(repo, !*noRec, !*allowPaid),
		"findings":       findings,
		"recommendations": recs,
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
		"repo_path":      repo,
		"model_version":  "leanforge-portable-v1",
		"portable_concepts": map[string]any{
			"dimensions": []string{"maintainability", "reliability", "security", "operability", "delivery_health", "ai_readiness"},
			"top_languages_supported": 50,
			"multi_cloud_ready": true,
		},
		"score":          score,
		"maturity":       maturity,
		"checks_passed":  passed,
		"checks_total":   len(checks),
		"portable_dimensions": portableDimensions(repo, checks),
		"detected_languages":  detectLanguages(repo, 50),
		"cloud_posture":       detectCloudPosture(repo),
		"engineering_stack_intelligence": stack,
		"findings":             findings,
		"recommendations":      recs,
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
  <title>LeanForge UI</title>
  <style>
    :root { --bg:#0b1220; --panel:#131c2f; --text:#e8eefc; --muted:#9fb0d0; --ok:#2ac47f; --warn:#f3b13f; --bad:#ef5a5a; --accent:#4cc9f0; }
    body { margin:0; font-family: ui-sans-serif, -apple-system, Segoe UI, Roboto, sans-serif; color:var(--text); background:radial-gradient(1200px 700px at 10% 10%, #1a2540 0%, var(--bg) 60%); }
    .wrap { max-width:1100px; margin:24px auto; padding:0 16px; }
    h1 { margin:0 0 12px; font-size:28px; }
    .grid { display:grid; grid-template-columns: repeat(auto-fit,minmax(280px,1fr)); gap:12px; }
    .card { background:linear-gradient(180deg, #18253d, var(--panel)); border:1px solid #233455; border-radius:12px; padding:14px; }
    .kpi { font-size:30px; font-weight:700; }
    .muted { color:var(--muted); font-size:12px; }
    pre { white-space:pre-wrap; word-break:break-word; background:#0e1628; border-radius:10px; padding:10px; max-height:300px; overflow:auto; }
    .row { display:flex; align-items:center; justify-content:space-between; gap:8px; }
    .badge { padding:3px 8px; border-radius:999px; font-size:12px; }
    .ok { background:#123826; color:#86f0bd; }
    .warn { background:#3e2b12; color:#ffd48b; }
    .bad { background:#40181b; color:#ff9d9d; }
    button { background:var(--accent); color:#062332; border:0; border-radius:8px; padding:8px 10px; font-weight:700; cursor:pointer; }
  </style>
</head>
<body>
  <div class="wrap">
    <div class="row">
      <h1>LeanForge Fast UI</h1>
      <button onclick="refreshAll()">Refresh</button>
    </div>
    <div class="grid">
      <div class="card"><div class="muted">Repo Quality Score</div><div id="qualityScore" class="kpi">-</div><div id="qualityMaturity" class="muted"></div></div>
      <div class="card"><div class="muted">Free Stack Score</div><div id="stackScore" class="kpi">-</div><div id="stackMaturity" class="muted"></div></div>
      <div class="card"><div class="muted">Free-Only Gate</div><div id="gate" class="kpi">-</div><div id="gateInfo" class="muted"></div></div>
    </div>
    <div class="grid" style="margin-top:12px;">
      <div class="card"><div class="row"><strong>Status</strong><span id="statusBadge" class="badge warn">loading</span></div><pre id="statusJson"></pre></div>
      <div class="card"><strong>Top Languages</strong><pre id="langJson"></pre></div>
      <div class="card"><strong>Cloud Posture</strong><pre id="cloudJson"></pre></div>
    </div>
  </div>
  <script>
    async function fetchJson(url){ const r=await fetch(url); return await r.json(); }
    function badge(el, kind, txt){ el.className='badge '+kind; el.textContent=txt; }
    async function refreshAll(){
      const [status, quality, stack] = await Promise.all([fetchJson('/api/status'), fetchJson('/api/quality'), fetchJson('/api/stack')]);
      document.getElementById('qualityScore').textContent = quality.score;
      document.getElementById('qualityMaturity').textContent = quality.maturity;
      document.getElementById('stackScore').textContent = stack.score;
      document.getElementById('stackMaturity').textContent = stack.maturity;
      document.getElementById('gate').textContent = stack.gate_passed ? 'PASS' : 'FAIL';
      document.getElementById('gateInfo').textContent = stack.strict_free_only ? 'strict free-only enabled' : 'strict free-only disabled';
      document.getElementById('statusJson').textContent = JSON.stringify(status, null, 2);
      document.getElementById('langJson').textContent = JSON.stringify(quality.detected_languages || [], null, 2);
      document.getElementById('cloudJson').textContent = JSON.stringify(quality.cloud_posture || {}, null, 2);
      badge(document.getElementById('statusBadge'), status.script_exists ? 'ok':'warn', status.script_exists ? 'ready':'partial');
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
