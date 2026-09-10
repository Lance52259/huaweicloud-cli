// Package internal
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package internal

import (
	"fmt"

	"hwcloudcli/hcopen/internal/manifest"
	"hwcloudcli/hcopen/internal/render"
)

// RunIcon executes the `icon` command group.
func RunIcon(argv []string, opts Options, ctx Context) Result {
	action := ""
	if len(argv) > 0 {
		action = argv[0]
	}
	subject := ""
	if len(argv) > 1 {
		subject = argv[1]
	}

	knownActions := map[string]bool{"list": true, "search": true, "show": true, "export": true, "download": true}

	if action == "" || action == "--help" {
		return Result{ExitCode: 0, Stdout: renderGroupHelp("icon"), Stderr: ""}
	}
	if !knownActions[action] {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("unknown icon command: %s\nTry: hcopen icon download <id> --out <file>\n", action)}
	}

	index, err := manifest.LoadSectionIndex(ctx.DataFS, "icons")
	if err != nil {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to load icon index: %v\n", err)}
	}
	baseManifest := baseManifestFrom(index)
	format := opts.Format

	switch action {
	case "list":
		items := manifest.ItemsFrom(index)
		env := render.CreateEnvelope("icon list", baseManifest, map[string]interface{}{"items": items})
		out := render.ToJSON(env)
		if format != "json" {
			out = render.RenderIconList(items)
		}
		return Result{ExitCode: 0, Stdout: out, Stderr: ""}

	case "search":
		if subject == "" {
			return Result{ExitCode: 3, Stdout: "", Stderr: "icon search requires a keyword\n"}
		}
		items := manifest.SearchItems(manifest.ItemsFrom(index), subject, []string{
			"id", "name", "service", "meaning", "tags", "source_url",
		})
		env := render.CreateEnvelope("icon search", baseManifest, map[string]interface{}{"query": subject, "items": items})
		out := render.ToJSON(env)
		if format != "json" {
			out = render.RenderIconList(items)
		}
		return Result{ExitCode: 0, Stdout: out, Stderr: ""}

	case "show", "export", "download":
		if subject == "" {
			return Result{ExitCode: 3, Stdout: "", Stderr: fmt.Sprintf("%s requires an icon id\n", action)}
		}
		item, err := manifest.LoadSectionItem(ctx.DataFS, "icons", subject)
		if err != nil {
			return Result{ExitCode: 2, Stdout: "", Stderr: fmt.Sprintf("icon %s not found\n", subject)}
		}
		switch action {
		case "download":
			return runIconDownload(item, subject, opts, ctx)
		case "export":
			return runIconExport(item, subject, opts, ctx)
		default:
			env := render.CreateEnvelope("icon show", item, map[string]interface{}{"item": item})
			out := render.ToJSON(env)
			if format != "json" {
				out = render.RenderIconShow(item)
			}
			return Result{ExitCode: 0, Stdout: out, Stderr: ""}
		}
	}

	return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("unknown icon command: %s\n", action)}
}

func runIconDownload(item map[string]interface{}, subject string, opts Options, ctx Context) Result {
	variant := pickVariant(item, opts.Variant)
	if variant == nil {
		return Result{ExitCode: 3, Stdout: "", Stderr: fmt.Sprintf("icon %s has no downloadable variants\n", subject)}
	}
	assetPath, _ := variant["asset_path"].(string)
	outPath := resolveOutputPath(ctx.CWD, opts.Out, assetPath)
	size, err := copyFile(ctx.DataFS, assetPath, outPath)
	if err != nil {
		return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to write icon %s: %v\n", subject, err)}
	}
	download := map[string]interface{}{
		"icon_id": item["id"],
		"variant": map[string]interface{}{
			"id":           variant["id"],
			"format":       variant["format"],
			"style":        variant["style"],
			"size":         variant["size"],
			"download_url": variant["download_url"],
		},
		"written_to": outPath,
		"bytes":      size,
	}
	env := render.CreateEnvelope("icon download", item, map[string]interface{}{"download": download})
	out := render.ToJSON(env)
	if opts.Format != "json" {
		out = render.RenderDownload(download)
	}
	return Result{ExitCode: 0, Stdout: out, Stderr: ""}
}

func runIconExport(item map[string]interface{}, subject string, opts Options, ctx Context) Result {
	exportPath := resolveExportPath(ctx.CWD, opts.Out, fmt.Sprintf("%v.json", item["id"]))
	env := render.CreateEnvelope("icon export", item, map[string]interface{}{"item": item})
	if exportPath != "" {
		if err := writeFile(exportPath, render.ToJSON(env)); err != nil {
			return Result{ExitCode: 1, Stdout: "", Stderr: fmt.Sprintf("failed to write icon export %s: %v\n", subject, err)}
		}
		exported := render.CreateEnvelope("icon export", item, map[string]interface{}{"item": item, "written_to": exportPath})
		return Result{ExitCode: 0, Stdout: render.ToJSON(exported), Stderr: ""}
	}
	return Result{ExitCode: 0, Stdout: render.ToJSON(env), Stderr: ""}
}

func pickVariant(item map[string]interface{}, requested string) map[string]interface{} {
	variants, _ := item["variants"].([]interface{})
	if len(variants) == 0 {
		return nil
	}
	if requested == "" {
		if v, ok := variants[0].(map[string]interface{}); ok {
			return v
		}
		return nil
	}
	for _, raw := range variants {
		v, ok := raw.(map[string]interface{})
		if !ok || v == nil {
			continue
		}
		if fmt.Sprintf("%v", v["id"]) == requested || fmt.Sprintf("%v", v["format"]) == requested {
			return v
		}
	}
	if v, ok := variants[0].(map[string]interface{}); ok {
		return v
	}
	return nil
}
