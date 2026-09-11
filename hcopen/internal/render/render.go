// Package render
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package render

import (
	"encoding/json"
	"fmt"
	"strings"
)

// CreateEnvelope builds the standard output envelope, mirroring the JS
// createEnvelope({ command, manifest, data }) behaviour.
func CreateEnvelope(command string, manifest map[string]interface{}, data map[string]interface{}) map[string]interface{} {
	env := map[string]interface{}{}
	if v, ok := manifest["schema_version"]; ok && v != nil {
		env["schema_version"] = v
	} else {
		env["schema_version"] = "1.0"
	}
	env["content_version"] = manifest["content_version"]
	env["generated_at"] = manifest["generated_at"]
	env["source"] = manifest["source"]
	env["command"] = command
	for k, v := range data {
		env[k] = v
	}
	return env
}

// ToJSON marshals a value to pretty-printed JSON with a trailing newline.
func ToJSON(value interface{}) string {
	bytes, _ := json.MarshalIndent(value, "", "  ")
	return string(bytes) + "\n"
}

// RenderHelp prints the top-level help text.
func RenderHelp() string {
	return strings.Join([]string{
		"hcopen - 华为云开放能力官网 CLI",
		"",
		"用法:",
		"  hcopen <command> <subcommand> [options]",
		"",
		"命令:",
		"  roadmap   学习路径和最佳实践",
		"  icon      图标资源库",
		"  template  KooCLI 模板导出",
		"",
		"常用选项:",
		"  --json            输出 JSON",

		"  --out <file>       下载到指定文件",
		"",
	}, "\n")
}

// RenderRoadmapList renders a human-readable roadmap catalog.
func RenderRoadmapList(items []interface{}) string {
	lines := []string{"Roadmap catalog:"}
	if len(items) == 0 {
		lines = append(lines, "  (empty)")
		return strings.Join(lines, "\n") + "\n"
	}
	for _, raw := range items {
		item, ok := raw.(map[string]interface{})
		if !ok || item == nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("  - %v: %v", item["id"], item["title"]))
	}
	return strings.Join(lines, "\n") + "\n"
}

// RenderRoadmapShow renders a single roadmap with its steps.
func RenderRoadmapShow(item map[string]interface{}) string {
	lines := []string{
		fmt.Sprintf("Roadmap: %v", item["title"]),
		fmt.Sprintf("ID: %v", item["id"]),
		fmt.Sprintf("Summary: %v", item["summary"]),
		fmt.Sprintf("Difficulty: %v", item["difficulty"]),
		"",
		"Steps:",
	}
	steps, _ := item["steps"].([]interface{})
	for _, raw := range steps {
		step, ok := raw.(map[string]interface{})
		if !ok || step == nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("  %v. %v", step["id"], step["title"]))
	}
	return strings.Join(lines, "\n") + "\n"
}

// RenderIconList renders a human-readable icon catalog.
func RenderIconList(items []interface{}) string {
	lines := []string{"Icon catalog:"}
	if len(items) == 0 {
		lines = append(lines, "  (empty)")
		return strings.Join(lines, "\n") + "\n"
	}
	for _, raw := range items {
		item, ok := raw.(map[string]interface{})
		if !ok || item == nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("  - %v: %v (%v)", item["id"], item["name"], item["service"]))
	}
	return strings.Join(lines, "\n") + "\n"
}

// RenderIconShow renders a single icon with variants.
func RenderIconShow(item map[string]interface{}) string {
	lines := []string{
		fmt.Sprintf("Icon: %v", item["name"]),
		fmt.Sprintf("ID: %v", item["id"]),
		fmt.Sprintf("Service: %v", item["service"]),
		fmt.Sprintf("Meaning: %v", item["meaning"]),
	}
	if lic, ok := item["license"].(map[string]interface{}); ok {
		lines = append(lines, fmt.Sprintf("License: %v", lic["type"]))
	}
	lines = append(lines, "", "Variants:")
	variants, _ := item["variants"].([]interface{})
	for _, raw := range variants {
		v, ok := raw.(map[string]interface{})
		if !ok || v == nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("  - %v %v %v -> %v", v["format"], v["style"], v["size"], v["download_url"]))
	}
	return strings.Join(lines, "\n") + "\n"
}

// RenderDownload renders a download result.
func RenderDownload(download map[string]interface{}) string {
	return fmt.Sprintf("Downloaded %v -> %v\n", download["icon_id"], download["written_to"])
}

// RenderTemplateList renders a human-readable template catalog.
func RenderTemplateList(items []interface{}) string {
	lines := []string{"KooCLI-compatible templates (from roadmaps):"}
	if len(items) == 0 {
		lines = append(lines, "  (empty)")
		return strings.Join(lines, "\n") + "\n"
	}
	for _, raw := range items {
		item, ok := raw.(map[string]interface{})
		if !ok || item == nil {
			continue
		}
		lines = append(lines, fmt.Sprintf("  - %v: %v (%v, ~%vmin)", item["id"], item["title"], item["difficulty"], item["estimated_minutes"]))
	}
	return strings.Join(lines, "\n") + "\n"
}
