// Package internal
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package internal

import (
	"archive/zip"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"hwcloudcli/hcopen/internal/manifest"
	"hwcloudcli/hcopen/internal/render"
)

// RunTemplate executes the `template` command group.
func RunTemplate(argv []string, opts Options, ctx Context) Result {
	action := ""
	if len(argv) > 0 {
		action = argv[0]
	}
	subject := ""
	if len(argv) > 1 {
		subject = argv[1]
	}

	knownActions := map[string]bool{"list": true, "export": true}

	if action == "" || action == "--help" {
		return Result{ExitCode: 0, Stdout: renderGroupHelp("template"), Stderr: ""}
	}
	if !knownActions[action] {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("unknown template command: %s\nTry: hcopen template list\n", action)}
	}

	format := opts.Format

	switch action {
	case "list":
		index, err := manifest.LoadSectionIndex(ctx.DataFS, "roadmap")
		if err != nil {
			return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to load roadmap index: %v\n", err)}
		}
		baseManifest := baseManifestFrom(index)
		items := manifest.ItemsFrom(index)
		projected := make([]interface{}, 0, len(items))
		for _, raw := range items {
			item, ok := raw.(map[string]interface{})
			if !ok || item == nil {
				continue
			}
			projected = append(projected, map[string]interface{}{
				"id":                item["id"],
				"title":             item["title"],
				"summary":           item["summary"],
				"difficulty":        item["difficulty"],
				"estimated_minutes": item["estimated_minutes"],
			})
		}
		env := render.CreateEnvelope("template list", baseManifest, map[string]interface{}{"items": projected})
		out := render.ToJSON(env)
		if format != "json" {
			out = render.RenderTemplateList(projected)
		}
		return Result{ExitCode: 0, Stdout: out, Stderr: ""}

	case "export":
		if subject == "" {
			return Result{ExitCode: 3, Stdout: "", Stderr: "template export requires a roadmap id or \"all\"\n"}
		}
		targetDir := ctx.CWD
		if opts.Out != "" {
			targetDir = resolvePath(ctx.CWD, opts.Out)
		}
		if subject == "all" {
			return runTemplateExportAll(targetDir, format, ctx)
		}
		return runTemplateExportOne(subject, targetDir, format, ctx)
	}

	return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("unknown template command: %s\n", action)}
}

func runTemplateExportOne(roadmapID, targetDir, format string, ctx Context) Result {
	item, err := manifest.LoadSectionItem(ctx.DataFS, "roadmap", roadmapID)
	if err != nil {
		return Result{ExitCode: 2, Stdout: "", Stderr: fmt.Sprintf("roadmap %s not found\n", roadmapID)}
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to create target dir: %v\n", err)}
	}
	zipName := fmt.Sprintf("%v-huaweicloud-cli-template.zip", item["id"])
	outputPath := filepath.Join(targetDir, zipName)
	bytes, err := buildTemplateZip(item, outputPath)
	if err != nil {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to write template zip: %v\n", err)}
	}
	result := map[string]interface{}{
		"template_id": item["id"],
		"title":       item["title"],
		"written_to":  outputPath,
		"bytes":       bytes,
	}
	if format == "json" {
		env := render.CreateEnvelope("template export", templateManifest(), map[string]interface{}{"export": result})
		return Result{ExitCode: 0, Stdout: render.ToJSON(env), Stderr: ""}
	}
	return Result{ExitCode: 0, Stdout: fmt.Sprintf("Exported huaweicloud-cli template: %s (%d bytes)\n", outputPath, bytes), Stderr: ""}
}

func runTemplateExportAll(targetDir, format string, ctx Context) Result {
	index, err := manifest.LoadSectionIndex(ctx.DataFS, "roadmap")
	if err != nil {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to load roadmap index: %v\n", err)}
	}
	items := manifest.ItemsFrom(index)
	if len(items) == 0 {
		return Result{ExitCode: 0, Stdout: "No roadmaps available to export.\n", Stderr: ""}
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to create target dir: %v\n", err)}
	}
	var results []interface{}
	hasError := false
	for _, raw := range items {
		item, ok := raw.(map[string]interface{})
		if !ok || item == nil {
			continue
		}
		roadmapID := fmt.Sprintf("%v", item["id"])
		full, err := manifest.LoadSectionItem(ctx.DataFS, "roadmap", roadmapID)
		if err != nil {
			hasError = true
			results = append(results, map[string]interface{}{"template_id": item["id"], "title": item["title"], "error": err.Error()})
			continue
		}
		zipName := fmt.Sprintf("%v-huaweicloud-cli-template.zip", full["id"])
		outputPath := filepath.Join(targetDir, zipName)
		bytes, err := buildTemplateZip(full, outputPath)
		if err != nil {
			hasError = true
			results = append(results, map[string]interface{}{"template_id": item["id"], "title": item["title"], "error": err.Error()})
			continue
		}
		results = append(results, map[string]interface{}{"template_id": item["id"], "title": item["title"], "written_to": outputPath, "bytes": bytes})
	}
	exitCode := 0
	if hasError {
		exitCode = 1
	}
	if format == "json" {
		env := render.CreateEnvelope("template export-all", templateManifest(), map[string]interface{}{"exports": results})
		return Result{ExitCode: exitCode, Stdout: render.ToJSON(env), Stderr: ""}
	}
	var lines []string
	for _, raw := range results {
		r, ok := raw.(map[string]interface{})
		if !ok || r == nil {
			continue
		}
		if e, ok := r["error"]; ok {
			lines = append(lines, fmt.Sprintf("  FAIL %v: %v", r["template_id"], e))
		} else {
			lines = append(lines, fmt.Sprintf("  OK   %v (%v bytes)", r["written_to"], r["bytes"]))
		}
	}
	return Result{ExitCode: exitCode, Stdout: fmt.Sprintf("Exported %d huaweicloud-cli template(s):\n%s\n", len(results), strings.Join(lines, "\n")), Stderr: ""}
}

func templateManifest() map[string]interface{} {
	return map[string]interface{}{
		"schema_version":  "1.0",
		"content_version": "",
		"generated_at":    time.Now().UTC().Format("2006-01-02T15:04:05Z"),
		"source":          map[string]interface{}{"site": "open.topxtopx.com", "route": "/openplatform/roadmap.html"},
	}
}

func buildTemplateZip(roadmap map[string]interface{}, outputPath string) (int64, error) {
	readme := generateHuaweicloudCliReadme(roadmap)
	script := generateHuaweicloudCliScript(roadmap)
	roadmapID := path.Base(fmt.Sprintf("%v", roadmap["id"]))

	f, err := os.Create(outputPath)
	if err != nil {
		return 0, err
	}
	w := zip.NewWriter(f)

	entries := []struct {
		name    string
		content string
	}{
		{"README.md", readme},
		{fmt.Sprintf("%s.sh", roadmapID), script},
	}
	for _, e := range entries {
		fw, err := w.Create(e.name)
		if err != nil {
			_ = w.Close()
			_ = f.Close()
			return 0, err
		}
		if _, err := fw.Write([]byte(e.content)); err != nil {
			_ = w.Close()
			_ = f.Close()
			return 0, err
		}
	}
	if err := w.Close(); err != nil {
		_ = f.Close()
		return 0, err
	}
	if err := f.Close(); err != nil {
		return 0, err
	}
	info, err := os.Stat(outputPath)
	if err != nil {
		return 0, err
	}
	return info.Size(), nil
}

func generateHuaweicloudCliReadme(roadmap map[string]interface{}) string {
	title := fmt.Sprintf("%v", roadmap["title"])
	summary := fmt.Sprintf("%v", roadmap["summary"])
	difficulty := fmt.Sprintf("%v", roadmap["difficulty"])
	estimated := fmt.Sprintf("%v", roadmap["estimated_minutes"])
	audience := joinStrings(roadmap["audience"])

	roadmapID := fmt.Sprintf("%v", roadmap["id"])
	steps := toSteps(roadmap["steps"])

	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("# %s\n\n", title))
	sb.WriteString("## Template Description\n\n")
	sb.WriteString(fmt.Sprintf("%s\n\n", summary))
	sb.WriteString(fmt.Sprintf("This template guides you through %d steps to complete the scenario.\n\n", len(steps)))
	sb.WriteString(fmt.Sprintf("**Difficulty:** %s\n", difficulty))
	sb.WriteString(fmt.Sprintf("**Estimated Time:** %s minutes\n", estimated))
	sb.WriteString(fmt.Sprintf("**Audience:** %s\n\n", audience))
	sb.WriteString("## Prerequisites\n\n")
	sb.WriteString("- huaweicloud-cli installed and configured with AK/SK\n")
	sb.WriteString("- Basic knowledge of Huawei Cloud services\n")
	for _, p := range splitStrings(roadmap["prerequisites"]) {
		sb.WriteString(fmt.Sprintf("- %s\n", p))
	}
	sb.WriteString("\n## Steps\n\n")
	for i, step := range steps {
		sb.WriteString(fmt.Sprintf("### Step %d: %s\n\n", i+1, step.title))
		sb.WriteString(fmt.Sprintf("%s\n\n", step.description))
		sb.WriteString(fmt.Sprintf("**Inputs:** %s\n", joinStrings(step.inputs)))
		sb.WriteString(fmt.Sprintf("**Outputs:** %s\n", joinStrings(step.outputs)))
		sb.WriteString(fmt.Sprintf("**Verification:** %s\n\n", joinStrings(step.verification)))
	}
	sb.WriteString("## How to Run\n\n```bash\n")
	sb.WriteString(fmt.Sprintf("bash %s.sh\n```\n\n", roadmapID))
	sb.WriteString("## Cleanup\n\nEach step in the script includes rollback guidance. Follow the cleanup instructions at each stage if needed.\n")
	return sb.String()
}

func generateHuaweicloudCliScript(roadmap map[string]interface{}) string {
	title := fmt.Sprintf("%v", roadmap["title"])
	summary := fmt.Sprintf("%v", roadmap["summary"])
	roadmapID := fmt.Sprintf("%v", roadmap["id"])
	steps := toSteps(roadmap["steps"])

	var sb strings.Builder
	sb.WriteString("#!/bin/bash\n\n")
	sb.WriteString(fmt.Sprintf("# %s\n", title))
	sb.WriteString(fmt.Sprintf("# %s\n", summary))
	sb.WriteString("#\n# Prerequisites:\n")
	for _, p := range splitStrings(roadmap["prerequisites"]) {
		sb.WriteString(fmt.Sprintf("#   - %s\n", p))
	}
	sb.WriteString("#\n# This script was generated by hcopen, based on open.topxtopx.com roadmaps.\n\nset -e\n\n")
	sb.WriteString(fmt.Sprintf("echo '=== %s: %s ==='\necho \"\"\n\n", roadmapID, title))
	for i, step := range steps {
		stepNum := i + 1
		sb.WriteString("# ---------------------------------------------------------------\n")
		sb.WriteString(fmt.Sprintf("# Step %d: %s\n", stepNum, step.title))
		sb.WriteString(fmt.Sprintf("# %s\n", step.intent))
		sb.WriteString("# ---------------------------------------------------------------\n")
		sb.WriteString("echo \"\"\n")
		sb.WriteString(fmt.Sprintf("echo \"--- Step %d: %s ---\"\n", stepNum, step.title))
		sb.WriteString(fmt.Sprintf("echo \"%s\"\necho \"\"\n\n", step.description))
		sb.WriteString(fmt.Sprintf("# Inputs: %s\n# Outputs: %s\n\n", joinStrings(step.inputs), joinStrings(step.outputs)))
		sb.WriteString("# >>>>> User action required <<<<<\n")
		sb.WriteString(fmt.Sprintf("# %s\n\n", joinStrings(step.verification)))
		sb.WriteString("if [ $? -ne 0 ]; then\n")
		sb.WriteString(fmt.Sprintf("  echo \"[ERROR] Step %d failed. See notes: %s\"\n  exit 1\nfi\n\n", stepNum, step.notes))
		sb.WriteString(fmt.Sprintf("echo \"[OK] Step %d completed.\"\n\n", stepNum))
	}
	sb.WriteString("echo \"\"\n")
	sb.WriteString(fmt.Sprintf("echo \"=== %s completed ===\"\n", title))
	return sb.String()
}

type stepInfo struct {
	title        string
	intent       string
	description  string
	notes        string
	inputs       interface{}
	outputs      interface{}
	verification interface{}
}

func toSteps(raw interface{}) []stepInfo {
	arr, _ := raw.([]interface{})
	steps := make([]stepInfo, 0, len(arr))
	for _, s := range arr {
		m, ok := s.(map[string]interface{})
		if !ok || m == nil {
			continue
		}
		steps = append(steps, stepInfo{
			title:        fmt.Sprintf("%v", m["title"]),
			intent:       fmt.Sprintf("%v", m["intent"]),
			description:  fmt.Sprintf("%v", m["description"]),
			notes:        fmt.Sprintf("%v", m["notes"]),
			inputs:       m["inputs"],
			outputs:      m["outputs"],
			verification: m["verification"],
		})
	}
	return steps
}

func joinStrings(raw interface{}) string {
	arr, _ := raw.([]interface{})
	parts := make([]string, 0, len(arr))
	for _, v := range arr {
		parts = append(parts, fmt.Sprintf("%v", v))
	}
	return strings.Join(parts, ", ")
}

func splitStrings(raw interface{}) []string {
	arr, _ := raw.([]interface{})
	parts := make([]string, 0, len(arr))
	for _, v := range arr {
		parts = append(parts, fmt.Sprintf("%v", v))
	}
	return parts
}
