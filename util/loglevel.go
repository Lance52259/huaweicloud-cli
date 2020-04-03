package util

import (
        "log"
        "os"
        "strings"
        "time"
)

var (
        debugMode      = false
        debugLog       *log.Logger
        HistoryLogFile = "history.log"
        LogFileSize    = int64(100 * 1024 * 1024)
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
//通过命令行第一个参数 命令获取cliName和cliHome(所在目录)
func GetCliNameAndHome(cmd string) (cliName, cliHome string) {
        arr := strings.Split(cmd, string(os.PathSeparator))
        cliName = arr[len(arr)-1]
        cliHome = strings.TrimSuffix(cmd,string(os.PathSeparator) + cliName)
        return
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
        cliName, _ := GetCliNameAndHome(commandStr[0])
        str += cliName + spaceStr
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
