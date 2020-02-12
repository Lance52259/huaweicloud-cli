package util

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type Verbosity int

const (
	Debug    Verbosity = iota // 0
	Info                      // 1
	Warning                   // 2
	Error                     // 3
	Critical                  // 4
	None                      // 5
)

var (
	verbosity = checkVerbosity()
	GlobalLogFd *os.File
)

/**
 * convert verbosity level to int
 *   debug, info, warning, error, critical, none
 */
func checkVerbosity() (f func() Verbosity) {
	parsed := false
	level := Info
	f = func() Verbosity {
		if parsed {
			return level
		}

		debug := "info"
		for _, s := range os.Args {
			if strings.HasPrefix(s, "--debug") {
				debug = s[8:]
				break
			}
		}
		if len(debug) > 0 {
			switch debug {
			case "debug":
				level = Debug
			case "info":
				level = Info
			case "warning":
				level = Warning
			case "error":
				level = Error
			case "critical":
				level = Critical
			case "none":
				level = None
			}
		}
		parsed = true
		return level
	}
	return
}

func IsDebug() bool {
	level := verbosity()
	return level == Debug
}

func setLogFd(fd *os.File)  {
	GlobalLogFd = fd
}

func getLogFd() *os.File {
	return GlobalLogFd
}

func GetLogPath(filename string) (historyPath string) {
	if IsWindows() {
		historyPath = GetHomePath() + "\\.hcloud\\" + filename
	} else {
		/* linux下不存在该目录时，需要新建目录 */
		dir := GetHomePath() + "/.hcloud/"
		if _, err := os.Stat(dir); os.IsNotExist(err) {
			err = os.MkdirAll(dir, 0755)
			if err != nil {
				panic(err)
			}
		}
		historyPath = dir + filename
	}
	return historyPath
}

func GetCliName(cmd string) string {
	var sep string

	if IsWindows() {
		sep = "\\"
	} else {
		sep = "/"
	}

	arr := strings.Split(cmd, sep)

	return arr[len(arr) - 1]
}

func RecordCommand(commandStr []string, result string) (err error){
	historyPath := GetLogPath("history.log")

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
		str += commandStr[i] + " "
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

func OpenCliLogFile() error {
	logPath := GetLogPath("hcloud.log")

	fd, err := os.OpenFile(logPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0666)
	if nil != err {
		return err
	}

	setLogFd(fd)
	return nil
}

func CloseCliLogFile() {
	fd := getLogFd()
	fd.Close()
}

func shortName(file string, separator byte) (short string){
	short = file
	for i := len(file) - 1; i > 0; i-- {
		if file[i] == separator {
			short = file[i+1:]
			break
		}
	}
	return short
}

func logPrint(inStr string, logLevel string) {
	fd := getLogFd()
	outStr := "[" + time.Now().Format("2006-01-02 15:04:05.000") + "]"
	outStr += logLevel
	if pc, file, line, ok := runtime.Caller(2); ok {
        outStr += "[" + shortName(file, '/') + "," + strconv.FormatInt(int64(line), 10) + "," + shortName(runtime.FuncForPC(pc).Name(), '.') + "]"
	}
	outStr += inStr
	outStr += "\n"
	_, err := fd.Write([]byte(outStr))
	if nil != err {
		fmt.Println(err)
		return
	}
}

func LogDebug(str string) {
	if verbosity() <= Debug {
		logPrint(str, "[DEBUG]")
	}
}

func LogInfo(str string) {
	if verbosity() <= Info {
		logPrint(str, "[INFO]")
	}
}

func LogWarning(str string) {
	if verbosity() <= Warning {
		logPrint(str, "[WARNING]")
	}
}

func LogError(str string) {
	if verbosity() <= Error {
		logPrint(str, "[ERROR]")
	}
}

func LogCritical(str string) {
	if verbosity() <= Critical {
		logPrint(str, "[CRITICAL]")
	}
}