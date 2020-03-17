package util

import (
	"log"
	"os"
	"strings"
	"time"
)

var (
	debugMode = false
	debugLog *log.Logger
	HistoryLogFile = "history.log"
)

func SetCLIWorkMode() {

	for _, s := range os.Args {
		if strings.HasPrefix(s, "--debug") {
			debugMode = true
			break
		}
	}

	debugLog = log.New(os.Stdout, "[debug info] ", log.LstdFlags)
}

func MakeDirIfNotExist(dir string) {
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		err = os.MkdirAll(dir, 0755)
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

func GetSeparator() string {
	var sep string

	if IsWindows() {
		sep = "\\"
	} else {
		sep = "/"
	}

	return sep
}

func GetCliName(cmd string) string {
	sep := GetSeparator()
	arr := strings.Split(cmd, sep)

	return arr[len(arr) - 1]
}

func isContainSensitiveWords(key string) bool {
	sensitiveWords := []string {"access-key", "secret-key", "X-Auth-Token", "password"}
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
		if (idx > 2) && (idx < len(commandStr) - 1) {
			key := commandStr[2:idx]
			if isContainSensitiveWords(key) {
				return key + "=" + "****"
			}
		}
	}

	return commandStr
}

func RecordCommand(commandStr []string, result string) (err error){
	historyPath := GetLogPath() + HistoryLogFile

	fd, err := os.OpenFile(historyPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	if nil != err {
		return err
	}
	defer fd.Close()
	spaceStr := " "
	str := time.Now().Format("2006-01-02 15:04:05.000")
	str += spaceStr
	str += GetCliName(commandStr[0]) + spaceStr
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
	if IsDebug()  {
		debugLog.Println(str)
	}
}
