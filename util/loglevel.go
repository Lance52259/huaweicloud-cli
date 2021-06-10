// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "fmt"
    "github.com/sirupsen/logrus"
    "io/ioutil"
    "log"
    "os"
    "path/filepath"
    "strings"
    "time"
)

var (
    DebugMode       = false
    DryRunMode      = false
    InteractiveMode = false
    debugLog        *log.Logger
    CliLog          *logrus.Logger
    CliFileAbsPath  = ""
    CliHome         = ""
)

type CliLogger struct {
    MaxFileSize        int64        `json:"maxFileSize"`
    MaxFileNum         int          `json:"maxFileNum"`
    LogLevel           logrus.Level `json:"logLevel"`
    LogRetentionPeriod int          `json:"logRetentionPeriod"`
    Path               string       `json:"-"`
}

// 初始化logger相关参数
func NewDefaultLogger(logPath string) *CliLogger {
    return &CliLogger{
        Path:               logPath,
        MaxFileSize:        20,
        LogRetentionPeriod: 90,
        MaxFileNum:         saveAllFiles,
        LogLevel:           logrus.ErrorLevel,
    }
}

type cliLogFormat struct {
    serviceName string
    apiName     string
}

func (cf *cliLogFormat) Format(entry *logrus.Entry) ([]byte, error) {
    s := fmt.Sprintf("%s %s [%s][%s] - %s\n",
        entry.Time.Format("2006-01-02 15:04:05.000"),
        strings.ToUpper(entry.Level.String()),
        cf.serviceName,
        cf.apiName,
        entry.Message,
    )
    return []byte(s), nil
}

// 设置日志格式、级别、输出方式
func NewCliLogger(outPut *CliLogger) {
    if outPut == nil {
        return
    }
    mf := &cliLogFormat{}
    CliLog = logrus.New()
    CliLog.SetOutput(outPut)
    CliLog.SetFormatter(mf)
    CliLog.SetLevel(outPut.LogLevel)
    CliLog.SetReportCaller(true)
}

func SetCliLoggerFormat(serviceName, apiName string) {
    cliFormat := &cliLogFormat{}
    cliFormat.serviceName = serviceName
    cliFormat.apiName = apiName
    if CliLog != nil {
        CliLog.SetFormatter(cliFormat)
    }
}

func (cl *CliLogger) Write(bytes []byte) (int, error) {
    // 创建log目录
    if err := MakeDirIfNotExist(cl.Path); err != nil {
        Warnln(GetMessageWithOneParam(MSG_WRITE_LOG_TO_FILE_ERROR, err.Error()))
        return len(bytes), nil
    }
    filename := filepath.Join(cl.Path, CliLogFileName)

    // 检查 log.file的大小是否超过限制
    if info, err := os.Stat(filename); err == nil {
        if cl.MaxFileSize != 0 && info.Size() > cl.MaxFileSize*1024*1024 {
            t := time.Now().Format("20060102150405")
            RenamePath(filename, filename+Separator+t)
        }
    }

    // 检查是否超过日志文件保存个数
    cl.removeUnnecessaryFile()

    // 追加日志内容
    logfile, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0600)
    if err != nil {
        Warnln(GetMessageWithOneParam(MSG_WRITE_LOG_TO_FILE_ERROR, err.Error()))
        return 0, nil
    }
    defer logfile.Close()

    _, err = logfile.Write(bytes)
    if err != nil {
        Warnln(GetMessageWithOneParam(MSG_WRITE_LOG_TO_FILE_ERROR, err.Error()))
        return 0, nil
    }

    return len(bytes), nil
}

// 删除无需保留的日志文件
func (cl *CliLogger) removeUnnecessaryFile() {
    if cl.MaxFileNum <= 0 && cl.LogRetentionPeriod <= 0 {
        return
    }
    logFile, err := ioutil.ReadDir(cl.Path)
    if err != nil {
        if !os.IsNotExist(err) {
            Warnln(GetMessageWithOneParam(MSG_REMOVE_LOG_TO_FILE_ERROR, err.Error()))
        }
        return
    }

    var fileList []string
    for _, fi := range logFile {
        if fi.IsDir() || !strings.HasPrefix(fi.Name(), CliLogFileName) {
            continue
        }
        nameList := strings.Split(fi.Name(), Separator)
        if len(nameList) == 3 {
            oldTime := time.Now().AddDate(0, 0, -cl.LogRetentionPeriod)
            if fi.ModTime().Before(oldTime) {
                RemovePath(filepath.Join(cl.Path, fi.Name()))
            } else {
                fileList = append(fileList, filepath.Join(cl.Path, fi.Name()))
            }
        }
    }

    if cl.MaxFileNum > 0 && len(fileList) > cl.MaxFileNum-1 {
        RemovePath(fileList[:len(fileList)-cl.MaxFileNum+1]...)
    }
}

// 设置日志级别
func (cl *CliLogger) SetLevel(level int) {
    cl.LogLevel = levelMap[level]
}

// 记录INFO级别日志
func CliLogInfo(msg ...interface{}) {
    if CliLog == nil {
        return
    }
    CliLog.Info(msg...)
}

// 记录INFO级别日志并且debug打印
func CliLogInfoAndDebug(msg ...interface{}) {
    CLIDebug(fmt.Sprintf("%s", msg...))
    if CliLog == nil {
        return
    }
    CliLog.Info(msg...)
}

// 记录WARNING级别日志
func CliLogWarning(msg ...interface{}) {
    if CliLog == nil {
        return
    }
    CliLog.Warn(msg...)
}

// 记录ERROR级别日志
func CliLogError(msg ...interface{}) {
    if CliLog == nil {
        return
    }
    CliLog.Error(msg...)
}

// 记录ERROR级别日志、错误打印
func CliLogErrorAndErrorln(msg ...interface{}) {
    Errorln(msg...)
    if CliLog == nil {
        return
    }
    CliLog.Error(msg...)
}

// 记录ERROR级别日志、普通打印
func CliLogErrorAndPrintln(msg ...interface{}) {
    fmt.Println(msg...)
    if CliLog == nil {
        return
    }
    CliLog.Error(msg...)
}

// 设置debug, dry-run模式
func SetCLIWorkMode(commandStr []string) {
    DebugMode = false
    DryRunMode = false
    for i := 0; i < len(commandStr); i++ {
        if strings.EqualFold(commandStr[i], ParamDebug) {
            DebugMode = true
        } else if strings.EqualFold(commandStr[i], ParamDryRun) {
            DryRunMode = true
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
                return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_MAKE_DIR_PERMISSION_ERROR, dir))
            }
            if strings.Contains(err.Error(), NoSpaceToWritStr) {
                return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_MAKE_DIR_NO_SPACE_ERROR, dir))
            }
            return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_MAKE_DIR_NOT_EXIST_ERROR, dir, err.Error()))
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
        CLIDebug("Failed to obtain the CLI path.")
        return err
    }
    cliName := filepath.Base(cmd)
    CLIDebug("CliName is " + cliName)
    if !strings.HasSuffix(cliName, binarySuffix) && IsWindows() {
        cliName = cliName + binarySuffix
    }
    CliFileAbsPath = filepath.Join(CliHome, cliName)
    // 在cliHome下 查找文件是否存在
    _, err = os.Stat(CliFileAbsPath)
    if err == nil || !os.IsNotExist(err) {
        RemovePath(filepath.Join(CliHome, hCloudOld))
        return nil
    }
    CLIDebug(CliFileAbsPath + " does not exist.")
    // 不存在则需从path中查找 windows不区分大小写，linux为大写PATH
    pathArray := strings.Split(os.Getenv(pathEnvironmentVar), string(os.PathListSeparator))
    for _, path := range pathArray {
        CliHome = path
        CliFileAbsPath = filepath.Join(CliHome, cliName)
        _, err := os.Stat(CliFileAbsPath)

        if err == nil || !os.IsNotExist(err) {
            RemovePath(filepath.Join(CliHome, hCloudOld))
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
    if !IsDebug() {
        return
    }
    for _, tag := range []string{string(OpenApiError), string(UseError), string(CliError)} {
        if strings.Contains(str, tag) {
            str = tag + strings.ReplaceAll(str, tag, NullString)
            break
        }
    }
    if os.Getenv(CompLine) == NullString && os.Getenv(CompPoint) == NullString {
        debugLog.Println(str)
    }
}
