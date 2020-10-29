// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "bytes"
    "fmt"
    "io/ioutil"
    "log"
    "os"
    "path/filepath"
    "strings"
    "time"
)

var (
    DebugMode      = false
    debugLog       *log.Logger
    HistoryLogFile = "history.log"
    CliFileAbsPath = ""
    CliHome        = ""
)

// 设置debug模式
func SetCLIWorkMode(commandStr []string) {
    for i := 0; i < len(commandStr); i++ {
        if commandStr[i] == "--debug" {
            DebugMode = true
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
            return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_FAILED_ERROR, Language, dir))
        }
    }
    return nil
}
// 获取日志文件路径
func GetLogPath() (logPath string, err error) {
    if IsWindows() {
        logPath = GetHomePath() + "\\.hcloud\\"
    } else {
        /* linux下不存在该目录时，需要新建目录 */
        logPath = GetHomePath() + "/.hcloud/"
    }
    return logPath, MakeDirIfNotExist(logPath)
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
    if !strings.HasSuffix(cliName, ".exe") && IsWindows() {
        cliName = cliName + ".exe"
    }
    CliFileAbsPath = CliHome + string(os.PathSeparator) + cliName
    // 在cliHome下 查找文件是否存在
    _, err = os.Stat(CliFileAbsPath)
    if err == nil || !os.IsNotExist(err) {
        return nil
    }
    CLIDebug(fmt.Sprintf("%s not exist.", CliFileAbsPath))
    // 不存在则需从path中查找 windows不区分大小写，linux为大写PATH
    pathArray := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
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

// 判断是都包含敏感字段
func isContainSensitiveWords(key string) bool {
    for _, sensitiveWord := range sensitiveWords {
        if strings.Contains(key, sensitiveWord) {
            return true
        }
    }
    return false
}

// 敏感数据脱敏处理
func sensitiveWordsAnonymization(commandStr string) string {
    if strings.HasPrefix(commandStr, ParamPrefix) {
        idx := strings.Index(commandStr, EqualSign)
        if (idx > 2) && (idx < len(commandStr)-1) {
            key := commandStr[2:idx]
            if isContainSensitiveWords(key) {
                return commandStr[:idx] + EqualSign + anonymousString
            }
        }
    }
    return commandStr
}

// 记录命令行执行结果
func RecordCommand(commandStr []string, result string) (err error) {
    var str string
    logPath, err := GetLogPath()
    if err != nil {
        CLIDebug("Make local history log dir err.")
        return err
    }
    historyPath := logPath + HistoryLogFile

    fd, err := os.OpenFile(historyPath, os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
    if err != nil {
        CLIDebug("Open local history log file err.")
        return fmt.Errorf(GetMessage(MSG_HISTORY_FILE_RECORD_ERROR, Language))
    }
    defer fd.Close()
    historyCmdBytes, err := ioutil.ReadAll(fd)
    if err != nil {
        CLIDebug("Read local history log file err.")
        return fmt.Errorf(GetMessage(MSG_HISTORY_FILE_RECORD_ERROR, Language))
    }
    var lines int
    indexes := make(map[int]int)
    for i, d := range historyCmdBytes {
        if d == '\n' {
            lines++
            indexes[lines] = i
        }
    }
    var hisStr string
    if lines > maxRecordCount {
        begin := indexes[lines-maxRecordCount]
        hisStr = string(historyCmdBytes[begin+1:])
    } else {
        hisStr = string(historyCmdBytes[:])
    }
    var buffer bytes.Buffer
    str += fmt.Sprintf("%s %s ", time.Now().Format("2006-01-02 15:04:05.000"), CliFileAbsPath)
    for i := 1; i < len(commandStr); i++ {
        buffer.WriteString(sensitiveWordsAnonymization(commandStr[i]) + " ")
    }
    str += fmt.Sprintf("%s    %s\n", buffer.String(), result)
    err = os.Truncate(historyPath, 0)
    if err != nil {
        CLIDebug("Refresh local history log file err.")
        return fmt.Errorf(GetMessage(MSG_HISTORY_FILE_RECORD_ERROR, Language))
    }
    _, err = fd.Write([]byte(hisStr + str))
    if err != nil {
        CLIDebug("Write local history log file err.")
        return fmt.Errorf(GetMessage(MSG_HISTORY_FILE_RECORD_ERROR, Language))
    }
    return nil
}
// 判断是否是debug模式
func IsDebug() bool {
    return DebugMode
}

// debug模式下输出debug信息
func CLIDebug(str string) {
    if IsDebug() {
        if os.Getenv(CompLine) == NullString && os.Getenv(CompPoint) == NullString {
            debugLog.Println(str)
        }
    }
}
