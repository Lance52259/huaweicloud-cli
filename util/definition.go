// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import "github.com/sirupsen/logrus"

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

var Language = LangCn

type AlignMode int

const (
    alignLeft AlignMode = iota
    AlignCentre
    alignRight
)

const (
    EqualSign           = "="
    ParamPrefix         = "--"
    AnonymousString     = "****"
    Asterisk            = "*"
    ParamArray          = "[N]"
    ParamObject         = "{*}"
    Separator           = "."
    NewlineSeparator    = "\n"
    Comma               = ","
    RefSeparator        = "/"
    ParamOnePrefix      = "-"
    NullString          = ""
    OneSpaceStr         = " "
    SpaceStr            = "  "
    binarySuffix        = ".exe"
    pathEnvironmentVar  = "PATH"
    ParamDebug          = "--debug"
    ParamDryRun         = "--dryrun"
    MaxUploadFileSize   = int64(20 * 1024 * 1024)
    MaxMetadataFileSize = int64(600 * 1024)
    CompLine            = "COMP_LINE"
    CompPoint           = "COMP_POINT"
    Tabs                = "\t"
    NoSpaceToWritStr    = "no space left on device"
    LangCn              = "cn"
    LangEn              = "en"
    hCloudOld           = ".hcloud.exe.old"
)

const (
    obsAuthPrefix       = "OBS"
    headerDate          = "Date"
    headerDateLower     = "date"
    headerDateObs       = "x-obs-date"
    headerContentType   = "content-type"
    HeaderHost          = "Host"
    headerContentMd5    = "content-md5"
    HeaderAuth          = "Authorization"
    headerPrefixObs     = "x-obs-"
    headerPrefixMetaObs = "x-obs-meta-"
    HeaderStsTokenObs   = "x-obs-security-token"
    obsHostPrefix       = "obs"
    InfoLevel           = "info"
    WarningLevel        = "warning"
    ErrorLevel          = "error"
    CliLogFileName      = "hcloud.log"
    CliLogConfigName    = "logConfig.json"
    saveAllFiles        = 0
)

var (
    RootPath = ""
    levelMap = map[int]logrus.Level{
        4: logrus.InfoLevel,
        3: logrus.WarnLevel,
        2: logrus.ErrorLevel,
    }
    ErrorCodeSlice = []string{"error_code", "error.code", "Error.Code", "errorCode", "errCode", "errorcode", "error.error_code", "details.code", "badRequest.code", "code"}
)
