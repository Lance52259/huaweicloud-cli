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

        for _, s := range commandStr {
                if strings.HasPrefix(s, "--debug") {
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
        //执行命令时的绝对路径
        dir, _ := filepath.Abs(filepath.Dir(cmd))
        if IsDebug() {
                fmt.Printf("命令路径=%v", dir)
                fmt.Println()
        }
        arr := strings.Split(cmd, string(os.PathSeparator))
        cliName := arr[len(arr)-1]
        CliHome = dir + string(os.PathSeparator)
        CliFileAbsPath = dir + string(os.PathSeparator) + cliName
        //在cliHome下 查找文件是否存在
        _, err := os.Stat(CliFileAbsPath)
        if err == nil {
                if IsDebug() {
                        fmt.Printf("cliName=%v,cmdHome=%v,cliFilePath=%v", cliName, dir, CliFileAbsPath)
                        fmt.Println()
                }
                return
        }
        if !os.IsNotExist(err) {
                return
        }
        if IsDebug() {
                fmt.Printf("Get home of %s from path", cliName)
                fmt.Println()
        }
        //不存在则需从path中查找 windows不区分大小写，linux为大写PATH
        path := os.Getenv("PATH")
        pathArray := strings.Split(path, string(os.PathListSeparator))
        for _, value := range pathArray {
                CliHome = value
                CliFileAbsPath = CliHome + string(os.PathSeparator) + cliName
                if IsDebug() {
                        fmt.Printf("Find in path:%v", value)
                        fmt.Println()
                }
                _, err := os.Stat(CliFileAbsPath)
                if err == nil {
                        if IsDebug() {
                                fmt.Printf("Get the file in path %v", value)
                                fmt.Println()
                        }
                        return
                }
                if !os.IsNotExist(err) {
                        if IsDebug() {
                                fmt.Printf("Get the file in path %v", value)
                                fmt.Println()
                        }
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
                        str += time.Now().Format("2006-01-02 15:04:05.000") + " [WARNING] log file is full\n"
                } else if fileInfo.Size() >= LogFileSize*80/100 {
                        str += time.Now().Format("2006-01-02 15:04:05.000") + " [WARNING] the size of log file is over than 80% of specified size\n"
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
