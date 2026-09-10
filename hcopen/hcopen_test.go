// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package hcopen_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"hwcloudcli/hcopen"
	"hwcloudcli/hcopen/internal"
)

func ctx(t *testing.T) internal.Context {
	t.Helper()
	cwd, err := os.MkdirTemp("", "hcopen-test-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(cwd) })
	return internal.Context{CWD: cwd, DataFS: hcopen.DataRoot()}
}

func parseJSON(t *testing.T, stdout string) map[string]interface{} {
	t.Helper()
	var m map[string]interface{}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &m); err != nil {
		t.Fatalf("invalid JSON: %v\n%s", err, stdout)
	}
	return m
}

func TestRoadmapList(t *testing.T) {
	r := internal.RunRoadmap([]string{"list"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	if p["command"] != "roadmap list" {
		t.Errorf("command=%v", p["command"])
	}
	items, _ := p["items"].([]interface{})
	if len(items) != 1 {
		t.Fatalf("items=%d", len(items))
	}
	first, _ := items[0].(map[string]interface{})
	if first["id"] != "ai-agent-roadmap" {
		t.Errorf("id=%v", first["id"])
	}
}

func TestRoadmapShow(t *testing.T) {
	r := internal.RunRoadmap([]string{"show", "ai-agent-roadmap"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	if p["command"] != "roadmap show" {
		t.Errorf("command=%v", p["command"])
	}
	item, _ := p["item"].(map[string]interface{})
	steps, _ := item["steps"].([]interface{})
	if len(steps) < 3 {
		t.Errorf("steps=%d", len(steps))
	}
}

func TestRoadmapSearch(t *testing.T) {
	r := internal.RunRoadmap([]string{"search", "agent"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	items, _ := p["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("items=%d", len(items))
	}
}

func TestIconList(t *testing.T) {
	r := internal.RunIcon([]string{"list"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	items, _ := p["items"].([]interface{})
	if len(items) != 2 {
		t.Fatalf("items=%d", len(items))
	}
}

func TestIconShow(t *testing.T) {
	r := internal.RunIcon([]string{"show", "open-capability"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	item, _ := p["item"].(map[string]interface{})
	lic, _ := item["license"].(map[string]interface{})
	if lic["type"] != "proprietary" {
		t.Errorf("license=%v", lic["type"])
	}
}

func TestIconSearch(t *testing.T) {
	r := internal.RunIcon([]string{"search", "portal"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	items, _ := p["items"].([]interface{})
	if len(items) != 1 {
		t.Errorf("items=%d", len(items))
	}
}

func TestIconDownload(t *testing.T) {
	c := ctx(t)
	outPath := filepath.Join(c.CWD, "downloaded.svg")
	r := internal.RunIcon([]string{"download", "open-capability"}, internal.Options{Format: "json", Out: outPath}, c)
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	download, _ := p["download"].(map[string]interface{})
	if download["icon_id"] != "open-capability" {
		t.Errorf("icon_id=%v", download["icon_id"])
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "<svg") {
		t.Errorf("not svg: %s", data)
	}
}

func TestTemplateList(t *testing.T) {
	r := internal.RunTemplate([]string{"list"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	if p["command"] != "template list" {
		t.Errorf("command=%v", p["command"])
	}
	items, _ := p["items"].([]interface{})
	if len(items) != 1 {
		t.Fatalf("items=%d", len(items))
	}
}

func TestTemplateExportOne(t *testing.T) {
	c := ctx(t)
	r := internal.RunTemplate([]string{"export", "ai-agent-roadmap"}, internal.Options{Format: "json", Out: c.CWD}, c)
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	exp, _ := p["export"].(map[string]interface{})
	if exp["template_id"] != "ai-agent-roadmap" {
		t.Errorf("template_id=%v", exp["template_id"])
	}
	written, _ := exp["written_to"].(string)
	if _, err := os.Stat(written); err != nil {
		t.Errorf("zip not found: %v", err)
	}
	if !strings.HasSuffix(written, "-koocli-template.zip") {
		t.Errorf("zip name=%s", written)
	}
}

func TestTemplateExportAll(t *testing.T) {
	c := ctx(t)
	r := internal.RunTemplate([]string{"export", "all"}, internal.Options{Format: "json", Out: c.CWD}, c)
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	exports, _ := p["exports"].([]interface{})
	if len(exports) != 1 {
		t.Fatalf("exports=%d", len(exports))
	}
}

func TestRoadmapNotFound(t *testing.T) {
	r := internal.RunRoadmap([]string{"show", "nonexistent"}, internal.Options{}, ctx(t))
	if r.ExitCode != 2 {
		t.Errorf("exit=%d", r.ExitCode)
	}
}

func TestIconUnknownCommand(t *testing.T) {
	r := internal.RunIcon([]string{"out"}, internal.Options{}, ctx(t))
	if r.ExitCode != 1 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stderr, "unknown icon command") {
		t.Errorf("stderr=%s", r.Stderr)
	}
}

func TestTemplateExportMissingId(t *testing.T) {
	r := internal.RunTemplate([]string{"export"}, internal.Options{}, ctx(t))
	if r.ExitCode != 3 {
		t.Errorf("exit=%d", r.ExitCode)
	}
}

func TestRoadmapExport(t *testing.T) {
	c := ctx(t)
	outPath := filepath.Join(c.CWD, "roadmap.json")
	r := internal.RunRoadmap([]string{"export", "ai-agent-roadmap"}, internal.Options{Format: "json", Out: outPath}, c)
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	p := parseJSON(t, string(data))
	item, _ := p["item"].(map[string]interface{})
	if item["id"] != "ai-agent-roadmap" {
		t.Errorf("id=%v", item["id"])
	}
}

func TestIconExport(t *testing.T) {
	c := ctx(t)
	outPath := filepath.Join(c.CWD, "icon.json")
	r := internal.RunIcon([]string{"export", "open-capability"}, internal.Options{Format: "json", Out: outPath}, c)
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatal(err)
	}
	p := parseJSON(t, string(data))
	item, _ := p["item"].(map[string]interface{})
	if item["id"] != "open-capability" {
		t.Errorf("id=%v", item["id"])
	}
}

func TestRoadmapHelp(t *testing.T) {
	r := internal.RunRoadmap([]string{"--help"}, internal.Options{}, ctx(t))
	if r.ExitCode != 0 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stdout, "hcopen roadmap") {
		t.Errorf("stdout missing help text: %s", r.Stdout)
	}
}

func TestIconHelp(t *testing.T) {
	r := internal.RunIcon([]string{"--help"}, internal.Options{}, ctx(t))
	if r.ExitCode != 0 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stdout, "hcopen icon") {
		t.Errorf("stdout missing help text: %s", r.Stdout)
	}
}

func TestTemplateHelp(t *testing.T) {
	r := internal.RunTemplate([]string{"--help"}, internal.Options{}, ctx(t))
	if r.ExitCode != 0 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stdout, "hcopen template") {
		t.Errorf("stdout missing help text: %s", r.Stdout)
	}
}

func TestRoadmapUnknownCommand(t *testing.T) {
	r := internal.RunRoadmap([]string{"unknown"}, internal.Options{}, ctx(t))
	if r.ExitCode != 1 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stderr, "unknown roadmap command") {
		t.Errorf("stderr=%s", r.Stderr)
	}
}

func TestTemplateUnknownCommand(t *testing.T) {
	r := internal.RunTemplate([]string{"unknown"}, internal.Options{}, ctx(t))
	if r.ExitCode != 1 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stderr, "unknown template command") {
		t.Errorf("stderr=%s", r.Stderr)
	}
}

func TestRoadmapListText(t *testing.T) {
	r := internal.RunRoadmap([]string{"list"}, internal.Options{Format: "text"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "ai-agent-roadmap") {
		t.Errorf("stdout missing roadmap id: %s", r.Stdout)
	}
}

func TestIconListText(t *testing.T) {
	r := internal.RunIcon([]string{"list"}, internal.Options{Format: "text"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "open-capability") {
		t.Errorf("stdout missing icon id: %s", r.Stdout)
	}
}

func TestTemplateListText(t *testing.T) {
	r := internal.RunTemplate([]string{"list"}, internal.Options{Format: "text"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "ai-agent-roadmap") {
		t.Errorf("stdout missing roadmap id: %s", r.Stdout)
	}
}

func TestRoadmapSearchNoResult(t *testing.T) {
	r := internal.RunRoadmap([]string{"search", "zzznotexist"}, internal.Options{Format: "json"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	p := parseJSON(t, r.Stdout)
	items, _ := p["items"].([]interface{})
	if len(items) != 0 {
		t.Errorf("items=%d, expected 0", len(items))
	}
}

func TestIconDownloadNotFound(t *testing.T) {
	r := internal.RunIcon([]string{"download", "nonexistent"}, internal.Options{}, ctx(t))
	if r.ExitCode != 2 {
		t.Errorf("exit=%d", r.ExitCode)
	}
}

func TestRunWithFS(t *testing.T) {
	c := ctx(t)
	err := hcopen.RunWithFS([]string{"roadmap", "list", "--json"}, c.DataFS, c.CWD)
	if err != nil {
		t.Errorf("err=%v", err)
	}
}

func TestRunWithFSEmptyArgs(t *testing.T) {
	c := ctx(t)
	err := hcopen.RunWithFS([]string{}, c.DataFS, c.CWD)
	if err != nil {
		t.Errorf("err=%v", err)
	}
}

func TestRoadmapEmptyAction(t *testing.T) {
	r := internal.RunRoadmap([]string{}, internal.Options{}, ctx(t))
	if r.ExitCode != 0 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stdout, "hcopen roadmap") {
		t.Errorf("stdout missing help: %s", r.Stdout)
	}
}

func TestIconEmptyAction(t *testing.T) {
	r := internal.RunIcon([]string{}, internal.Options{}, ctx(t))
	if r.ExitCode != 0 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stdout, "hcopen icon") {
		t.Errorf("stdout missing help: %s", r.Stdout)
	}
}

func TestTemplateEmptyAction(t *testing.T) {
	r := internal.RunTemplate([]string{}, internal.Options{}, ctx(t))
	if r.ExitCode != 0 {
		t.Errorf("exit=%d", r.ExitCode)
	}
	if !strings.Contains(r.Stdout, "hcopen template") {
		t.Errorf("stdout missing help: %s", r.Stdout)
	}
}

func TestRoadmapShowText(t *testing.T) {
	r := internal.RunRoadmap([]string{"show", "ai-agent-roadmap"}, internal.Options{Format: "text"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "ai-agent-roadmap") {
		t.Errorf("stdout missing id: %s", r.Stdout)
	}
}

func TestIconShowText(t *testing.T) {
	r := internal.RunIcon([]string{"show", "open-capability"}, internal.Options{Format: "text"}, ctx(t))
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "open-capability") {
		t.Errorf("stdout missing id: %s", r.Stdout)
	}
}

func TestTemplateExportText(t *testing.T) {
	c := ctx(t)
	r := internal.RunTemplate([]string{"export", "ai-agent-roadmap"}, internal.Options{Format: "text", Out: c.CWD}, c)
	if r.ExitCode != 0 {
		t.Fatalf("exit=%d stderr=%s", r.ExitCode, r.Stderr)
	}
	if !strings.Contains(r.Stdout, "Exported") {
		t.Errorf("stdout missing export msg: %s", r.Stdout)
	}
}
