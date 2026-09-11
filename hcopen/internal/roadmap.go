// Package internal
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package internal

import (
	"fmt"

	"path/filepath"
	"strings"

	"hwcloudcli/hcopen/internal/manifest"
	"hwcloudcli/hcopen/internal/render"
)

// RunRoadmap executes the `roadmap` command group.
func RunRoadmap(argv []string, opts Options, ctx Context) Result {
	action := ""
	if len(argv) > 0 {
		action = argv[0]
	}
	subject := ""
	if len(argv) > 1 {
		subject = argv[1]
	}

	knownActions := map[string]bool{"list": true, "search": true, "show": true, "export": true}

	if action == "" || action == "--help" {
		return Result{ExitCode: 0, Stdout: renderGroupHelp("roadmap"), Stderr: ""}
	}
	if !knownActions[action] {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("unknown roadmap command: %s\nTry: hcopen roadmap list\n", action)}
	}

	index, err := manifest.LoadSectionIndex(ctx.DataFS, "roadmap")
	if err != nil {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to load roadmap index: %v\n", err)}
	}
	baseManifest := baseManifestFrom(index)
	format := opts.Format

	switch action {
	case "list":
		items := manifest.ItemsFrom(index)
		env := render.CreateEnvelope("roadmap list", baseManifest, map[string]interface{}{"items": items})
		out := render.ToJSON(env)
		if format != "json" {
			out = render.RenderRoadmapList(items)
		}
		return Result{ExitCode: 0, Stdout: out, Stderr: ""}

	case "search":
		if subject == "" {
			return Result{ExitCode: 3, Stdout: "", Stderr: "roadmap search requires a keyword\n"}
		}
		items := manifest.SearchItems(manifest.ItemsFrom(index), subject, []string{
			"id", "slug", "title", "summary", "audience", "difficulty", "tags", "prerequisites", "related_icons", "related_skills",
		})
		env := render.CreateEnvelope("roadmap search", baseManifest, map[string]interface{}{"query": subject, "items": items})
		out := render.ToJSON(env)
		if format != "json" {
			out = render.RenderRoadmapList(items)
		}
		return Result{ExitCode: 0, Stdout: out, Stderr: ""}

	case "show", "export":
		if subject == "" {
			return Result{ExitCode: 3, Stdout: "", Stderr: fmt.Sprintf("%s requires a roadmap id\n", action)}
		}
		item, err := manifest.LoadSectionItem(ctx.DataFS, "roadmap", subject)
		if err != nil {
			return Result{ExitCode: 2, Stdout: "", Stderr: fmt.Sprintf("roadmap %s not found\n", subject)}
		}
		if action == "export" {
			return runRoadmapExport(item, subject, opts, ctx)
		}
		env := render.CreateEnvelope("roadmap show", item, map[string]interface{}{"item": item})
		out := render.ToJSON(env)
		if format != "json" {
			out = render.RenderRoadmapShow(item)
		}
		return Result{ExitCode: 0, Stdout: out, Stderr: ""}
	}

	return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("unknown roadmap command: %s\n", action)}
}

func runRoadmapExport(item map[string]interface{}, subject string, opts Options, ctx Context) Result {
	exportPath := resolveExportPath(ctx.CWD, opts.Out, fmt.Sprintf("%v.json", item["id"]))
	env := render.CreateEnvelope("roadmap export", item, map[string]interface{}{"item": item})
	if exportPath != "" {
		if err := writeFile(exportPath, render.ToJSON(env)); err != nil {
			return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to write roadmap export %s: %v\n", subject, err)}
		}
		exported := render.CreateEnvelope("roadmap export", item, map[string]interface{}{"item": item, "written_to": exportPath})
		return Result{ExitCode: 0, Stdout: render.ToJSON(exported), Stderr: ""}
	}
	return Result{ExitCode: 0, Stdout: render.ToJSON(env), Stderr: ""}
}

func baseManifestFrom(index map[string]interface{}) map[string]interface{} {
	return map[string]interface{}{
		"schema_version":  index["schema_version"],
		"content_version": index["content_version"],
		"generated_at":    index["generated_at"],
		"source":          index["source"],
	}
}

func resolveExportPath(cwd, out, defaultFileName string) string {
	if out == "" {
		return ""
	}
	resolved := resolvePath(cwd, out)
	if isDir(resolved) {
		return filepath.Join(resolved, defaultFileName)
	}
	return resolved
}

func renderGroupHelp(group string) string {
	switch group {
	case "roadmap":
		return strings.Join([]string{
			"hcopen roadmap - 学习路径",
			"",
			"用法:",
			"  hcopen roadmap list",
			"  hcopen roadmap show <id>",
			"  hcopen roadmap search <keyword>",
			"  hcopen roadmap export <id>",
			"",
		}, "\n")
	case "icon":
		return strings.Join([]string{
			"hcopen icon - 图标资源库",
			"",
			"用法:",
			"  hcopen icon list",
			"  hcopen icon show <id>",
			"  hcopen icon search <keyword>",
			"  hcopen icon download <id>",
			"  hcopen icon export <id>",
			"",
		}, "\n")
	case "template":
		return strings.Join([]string{
			"hcopen template - KooCLI 模板导出",
			"",
			"将 roadmap 导出为 KooCLI 兼容的模板 ZIP。",
			"",
			"用法:",
			"  hcopen template list",
			"  hcopen template export <id>  [--out <dir>]",
			"  hcopen template export all  [--out <dir>]",
			"",
		}, "\n")
	}
	return render.RenderHelp()
}
