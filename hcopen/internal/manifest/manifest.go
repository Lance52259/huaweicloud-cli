// Package manifest
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package manifest

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"strings"
)

// LoadJSON loads and parses a JSON file from the given filesystem.
func LoadJSON(fsys fs.FS, p string) (map[string]interface{}, error) {
	bytes, err := fs.ReadFile(fsys, p)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	if err := json.Unmarshal(bytes, &result); err != nil {
		return nil, err
	}
	return result, nil
}

// LoadSectionIndex loads <section>/index.json.
func LoadSectionIndex(fsys fs.FS, section string) (map[string]interface{}, error) {
	return LoadJSON(fsys, fmt.Sprintf("%s/index.json", section))
}

// LoadSectionItem loads <section>/<id>.json.
func LoadSectionItem(fsys fs.FS, section, id string) (map[string]interface{}, error) {
	return LoadJSON(fsys, fmt.Sprintf("%s/%s.json", section, id))
}

// SearchableText flattens an arbitrary value into a searchable string.
func SearchableText(value interface{}) string {
	if value == nil {
		return ""
	}
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return fmt.Sprintf("%v", v)
	case bool:
		return fmt.Sprintf("%v", v)
	case []interface{}:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, SearchableText(item))
		}
		return strings.Join(parts, " ")
	case map[string]interface{}:
		parts := make([]string, 0, len(v))
		for _, item := range v {
			parts = append(parts, SearchableText(item))
		}
		return strings.Join(parts, " ")
	default:
		return fmt.Sprintf("%v", v)
	}
}

// GetValueByPath resolves a dotted path expression against a map.
func GetValueByPath(obj map[string]interface{}, expr string) interface{} {
	var current interface{} = obj
	for _, key := range strings.Split(expr, ".") {
		if current == nil {
			return nil
		}
		m, ok := current.(map[string]interface{})
		if !ok {
			return nil
		}
		current = m[key]
	}
	return current
}

// SearchItems filters items by a case-insensitive substring query across the
// given fields. When fields is empty, the whole item is searched.
func SearchItems(items []interface{}, query string, fields []string) []interface{} {
	needle := strings.ToLower(strings.TrimSpace(query))
	if needle == "" {
		return nil
	}
	var result []interface{}
	for _, item := range items {
		m, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		var haystack string
		if len(fields) > 0 {
			parts := make([]string, 0, len(fields))
			for _, field := range fields {
				parts = append(parts, SearchableText(GetValueByPath(m, field)))
			}
			haystack = strings.Join(parts, " ")
		} else {
			haystack = SearchableText(m)
		}
		if strings.Contains(strings.ToLower(haystack), needle) {
			result = append(result, item)
		}
	}
	return result
}

// ItemsFrom extracts the "items" array from a manifest map.
func ItemsFrom(manifest map[string]interface{}) []interface{} {
	items, _ := manifest["items"].([]interface{})
	return items
}
