// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

// 表格一列显示数据的属性
type Column struct {
    Name    string    `yaml:"column"`
    Label   string    `yaml:"label"`
    ColPath string    `yaml:"colPath"`
    Align   AlignMode `yaml:"align"`
    Width   int       `yaml:"width"`
    Max     int       `yaml:"max"`
}

// table 打印格式
type TablePrintInfo struct {
    TablePath string   `yaml:"tablePath"` // 数据源
    Columns   []Column `yaml:"columns"`   // 展示在表格中的属性
}

type OutputDefinition struct {
    PrettyJson  string          `yaml:"prettyJson"`  // 简化json打印
    TableFormat *TablePrintInfo `yaml:"tableFormat"` // 表格打印
}

var Language = "cn"

type AlignMode int

const (
    alignLeft AlignMode = iota
    AlignCentre
    alignRight
)

const (
    EqualSign           = "="
    ParamPrefix         = "--"
    anonymousString     = "****"
    ParamArray          = "[N]"
    ParamObject         = "{*}"
    Separator           = "."
    NewlineSeparator    = "\n"
    Comma               = ","
    NullString          = ""
    SpaceStr            = "  "
    maxRecordCount      = 99
    maxUpdateFileSize   = int64(20 * 1024 * 1024)
    maxMetadataFileSize = int64(600 * 1024)
    CompLine            = "COMP_LINE"
    CompPoint           = "COMP_POINT"
    Tabs                = "\t"
)

var (
    sensitiveWords = []string{"access-key", "secret-key", "X-Auth-Token", "x-auth-token", "password"}
)
