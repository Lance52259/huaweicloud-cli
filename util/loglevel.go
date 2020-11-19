// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "fmt"
    "log"
    "os"
    "path/filepath"
    "strings"
)

var (
    DebugMode      = false
    DryRunMode     = false
    debugLog       *log.Logger
    CliFileAbsPath = ""
    CliHome        = ""
)

// 设置debug, dry-run模式
func SetCLIWorkMode(commandStr []string) {
    for i := 0; i < len(commandStr); i++ {
        if commandStr[i] == ParamDebug {
            DebugMode = true
            continue
        }
        if commandStr[i] == ParamDryRun {
            DryRunMode = true
            continue
        }
        if DebugMode && DryRunMode {
            break
        }
    }
    debugLog = log.New(os.Stdout, "[debug info] ", log.LstdFlags)
}

// 当不存在dir时创建一个名为dir的目录
func MakeDirIfNotExist(dir string) error {
    if _, err := os.Stat(dir); os.IsNotExist(err) {
        // 给当前用户读写执行权限，不给group和other任何权限
        err = os.MkdirAll(dir, 0700)
        if err != nil {
            if os.IsPermission(err) {
                return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_MAKE_DIR_PERMISSION_ERROR, Language, GetMetadataFilePath()))
            }
            if strings.Contains(err.Error(), NoSpaceToWritStr) {
                return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_MAKE_DIR_NO_SPACE_ERROR, Language, GetMetadataFilePath()))
            }
            return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_MAKE_DIR_NOT_EXIST_ERROR, Language, GetMetadataFilePath(), err.Error()))
        }
    }
    return nil
}

// 获取cli命令文件的绝对路径
func SetCliAbsPath() error {
    cmd := os.Args[0]
    var err error
    // 执行命令时的绝对路径
    CliHome, err = filepath.Abs(filepath.Dir(cmd))
    if err != nil {
        return err
    }
    arr := strings.Split(cmd, string(os.PathSeparator))
    cliName := arr[len(arr)-1]
    CLIDebug(fmt.Sprintf("cliname=%s", cliName))
    if !strings.HasSuffix(cliName, binarySuffix) && IsWindows() {
        cliName = cliName + binarySuffix
    }
    CliFileAbsPath = CliHome + string(os.PathSeparator) + cliName
    // 在cliHome下 查找文件是否存在
    _, err = os.Stat(CliFileAbsPath)
    if err == nil || !os.IsNotExist(err) {
        return nil
    }
    CLIDebug(fmt.Sprintf("%s not exist.", CliFileAbsPath))
    // 不存在则需从path中查找 windows不区分大小写，linux为大写PATH
    pathArray := strings.Split(os.Getenv(pathEnvironmentVar), string(os.PathListSeparator))
    for _, path := range pathArray {
        CliHome = path
        CliFileAbsPath = CliHome + string(os.PathSeparator) + cliName
        _, err := os.Stat(CliFileAbsPath)

        if err == nil || !os.IsNotExist(err) {
            return nil
        }
    }
    return fmt.Errorf("can't find the hcloud cli tool")
}

// 判断是否是debug模式
func IsDebug() bool {
    return DebugMode
}

// 判断是否是dry-run模式
func IsDryRun() bool {
    return DryRunMode
}

// debug模式下输出debug信息
func CLIDebug(str string) {
    if IsDebug() {
        if os.Getenv(CompLine) == NullString && os.Getenv(CompPoint) == NullString {
            debugLog.Println(str)
        }
    }
}

func GetMetadataFilePath() string {
    if IsWindows() {
        return GetMessage(MSG_MEAT_DATA_WINDOWS_FILE_PATH_TIP, Language)
    } else if IsMacOS() {
        return GetMessage(MSG_MEAT_DATA_MAC_FILE_PATH_TIP, Language)
    }
    return GetMessage(MSG_MEAT_DATA_LINUX_FILE_PATH_TIP, Language)
}
