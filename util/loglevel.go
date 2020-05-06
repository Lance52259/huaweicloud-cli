package util

import (
        "fmt"
        "log"
        "os"
        "path/filepath"
        "strings"
        "time"
)

var (
        debugMode      = false
        debugLog       *log.Logger
        HistoryLogFile = "history.log"
        LogFileSize    = int64(100 * 1024 * 1024)
        CliFileAbsPath = ""
        CliHome        = ""
)

func SetCLIWorkMode(commandStr []string) {
        /* 设置debug模式*/
        for i := 0; i < len(commandStr); i++ {
                if "--debug" == commandStr[i] {
                        debugMode = true
                        break
                }
        }

        debugLog = log.New(os.Stdout, "[debug info] ", log.LstdFlags)
}

func MakeDirIfNotExist(dir string) {
        if _, err := os.Stat(dir); os.IsNotExist(err) {
                //给当前用户读写执行权限，不给group和other任何权限
                err = os.MkdirAll(dir, 0700)
                if err != nil {
                        panic(err)
                }
        }
}

func GetLogPath() (logPath string) {
        if IsWindows() {
                logPath = GetHomePath() + "\\.hcloud\\"
        } else {
                /* linux下不存在该目录时，需要新建目录 */
                dir := GetHomePath() + "/.hcloud/"
                MakeDirIfNotExist(dir)
                logPath = dir
        }
        return logPath
}

//获取cli命令文件的绝对路径
func SetCliAbsPath() () {
        cmd := os.Args[0]
        var err error
        //执行命令时的绝对路径
        CliHome, err = filepath.Abs(filepath.Dir(cmd))
        if err != nil {
                panic("Get cmd abs path error!")
        }
        arr := strings.Split(cmd, string(os.PathSeparator))
        cliName := arr[len(arr)-1]
        CLIDebug(fmt.Sprintf("cliname=%s", cliName))
        if !strings.HasSuffix(cliName,".exe") && IsWindows() {
              cliName=cliName+".exe"
        }
        CliFileAbsPath = CliHome + string(os.PathSeparator) + cliName
        //在cliHome下 查找文件是否存在
        _, err = os.Stat(CliFileAbsPath)
        if err == nil {
                return
        }
        if !os.IsNotExist(err) {
                return
        }
        CLIDebug(fmt.Sprintf("%s not exist.", CliFileAbsPath))
        //不存在则需从path中查找 windows不区分大小写，linux为大写PATH
        pathArray := strings.Split(os.Getenv("PATH"), string(os.PathListSeparator))
        for _, path := range pathArray {
                CliHome = path
                CLIDebug(fmt.Sprintf("Find %s in %s", cliName, path))
                CliFileAbsPath = CliHome + string(os.PathSeparator) + cliName
                _, err := os.Stat(CliFileAbsPath)
                if err == nil {
                        return
                }
                if !os.IsNotExist(err) {
                        return
                }
        }
        panic("Can't find the cli home!")
}

func isContainSensitiveWords(key string) bool {
        sensitiveWords := []string{"access-key", "secret-key", "X-Auth-Token", "password"}
        for index := 0; index < len(sensitiveWords); index++ {
                if strings.Contains(key, sensitiveWords[index]) {
                        return true
                }
        }

        return false
}

func sensitiveWordsAnonymization(commandStr string) string {

        if strings.HasPrefix(commandStr, "--") {
                idx := strings.Index(commandStr, "=")
                if (idx > 2) && (idx < len(commandStr)-1) {
                        key := commandStr[2:idx]
                        if isContainSensitiveWords(key) {
                                return key + "=" + "****"
                        }
                }
        }

        return commandStr
}

func IsLogFull() bool {
        historyPath := GetLogPath() + HistoryLogFile
        fileInfo, err := os.Stat(historyPath)
        if nil != err {
                return false
        }
        return fileInfo.Size() >= LogFileSize
}

func RecordCommand(commandStr []string, result string) (err error) {
        var str string
        historyPath := GetLogPath() + HistoryLogFile
        fileInfo, err := os.Stat(historyPath)
        if nil == err {
                if fileInfo.Size() >= LogFileSize {
                        fmt.Println("[ERROR] log file is full")
                        str += time.Now().Format("2006-01-02 15:04:05.000") + " [ERROR] log file is full\n"
                } else if fileInfo.Size() >= LogFileSize*80/100 {
                        fmt.Println("[WARNING] the size of log file is over than 80% of the Max size[100M] size")
                        str += time.Now().Format("2006-01-02 15:04:05.000") + " [WARNING] the size of log file is over than 80% of the Max size[100M]\n"
                }
        }

        fd, err := os.OpenFile(historyPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
        if nil != err {
                return err
        }
        defer fd.Close()
        spaceStr := " "
        str += time.Now().Format("2006-01-02 15:04:05.000")
        str += spaceStr
        str += CliFileAbsPath + spaceStr
        for i := 1; i < len(commandStr); i++ {
                str += sensitiveWordsAnonymization(commandStr[i]) + " "
        }
        str += spaceStr + spaceStr + spaceStr + spaceStr
        str += result
        str += "\n"

        _, err = fd.Write([]byte(str))
        if nil != err {
                return err
        }
        return nil
}

func IsDebug() bool {
        return debugMode
}

func CLIDebug(str string) {
        if IsDebug() {
                debugLog.Println(str)
        }
}
