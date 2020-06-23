package cli

import (
    "errors"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "os"
    "strconv"
    "strings"
)

type Complete struct {
    CurrentArgs string
    Args        []string
    Parameter   []string
    compPoint   int
    compLine    string
}

func AutoCompletion(Complete *Complete) {
    args := Complete.Args
    currentArgs := Complete.CurrentArgs
    if args == nil {
        return
    }
    w := os.Stdout
    // hcloud service  && hcloud --help
    if len(args) <= 1 {
        var services []string
        if strings.HasPrefix(currentArgs, config.ParamOnePrefix) {
            if len(args) == 1 && args[0] == META {
                // get meta param
                services = meta.MetaOption
            } else {
                // get --help command
                services = paramCommand
            }
        } else {
            // get all service name
            serviceList, _, err := getAllService()
            if err != nil {
                return
            }

            // append system command
            services = append(serviceList, systemCommand...)
        }
        for _, service := range services {
            if !strings.HasPrefix(strings.ToLower(service), strings.ToLower(currentArgs)) {
                continue
            }
            _, err := PrintfWithFormat(w, "%s\n", strings.ToLower(service))
            if err != nil {
                return
            }
        }
        return
    }

    serviceAutoComplete(args, currentArgs)
}

// 获取服务接口及参数
func serviceAutoComplete(args []string, currentArgs string) {
    w := os.Stdout
    serviceName := strings.ToLower(args[0])
    var paramSlice []string
    // get system service and operation parameter
    if serviceName == CONFIGURE || serviceName == META || serviceName == AUTOCOMPLETE {
        paramSlice = getSystemParam(args, currentArgs, serviceName)
    } else {
        //get service and operation parameter
        paramSlice = getServiceParameter(args, currentArgs, serviceName)
    }

    if len(paramSlice) == 0 {
        return
    }

    for _, cmd := range paramSlice {
        if !strings.HasPrefix(strings.ToLower(cmd), strings.ToLower(currentArgs)) {
            continue
        }
        _, err := PrintfWithFormat(w, "%s\n", cmd)

        if err != nil {
            return
        }
    }
}

// 获取系统命令或参数
func getSystemParam(args []string, currentArgs string, serviceName string) []string {
    var systemParamSlice []string
    switch serviceName {
    case CONFIGURE:
        if len(args) == 2 {
            systemParamSlice = config.ConfigureCmd
        }
        if strings.HasPrefix(currentArgs, config.ParamOnePrefix) || (len(args) == 3 && currentArgs == config.NullString) {
            systemParamSlice = getConfigureParam(args)
        }
    case META:
        if len(args) == 2 {
            systemParamSlice = meta.MetaOption
        }
    case AUTOCOMPLETE:
        if len(args) == 2 {
            systemParamSlice = autoCompleteParam
        }
    }
    return systemParamSlice
}

// 获取服务接口或参数
func getServiceParameter(args []string, currentArgs string, serviceName string) []string {
    var ServiceParamSlice []string
    if len(args) == 2 {
        operations, _, err := getServiceOperations(serviceName)
        if err != nil {
            return []string{}
        }
        for apiName, versionList := range operations {
            if len(versionList) > 1 && IsMultipleService {
                for _, version := range versionList {
                    if version != config.NullString {
                        ServiceParamSlice = append(ServiceParamSlice, apiName+REF_SEPARATOR+version)
                        continue
                    }
                    ServiceParamSlice = append(ServiceParamSlice, apiName)
                }
                continue
            }
            ServiceParamSlice = append(ServiceParamSlice, apiName)
        }
    }
    if strings.HasPrefix(currentArgs, config.ParamOnePrefix) || (len(args) == 3 && currentArgs == config.NullString) {
        serviceParam, err := getServiceParam(args)
        if err != nil {
            return []string{}
        }
        // add default param
        serviceParam = addDefaultParam(serviceParam)
        ServiceParamSlice = serviceParam
    }
    return ServiceParamSlice
}

// 删除切片内第i个元素
func removeParam(s []string, i int) []string {
    if i < 0 || i >= len(s) {
        return s
    }
    if i == len(s)-1 {
        s = s[:i]
    } else {
        s = append(s[:i], s[i+1:]...)
    }
    return s
}

// 增加默认参数
func addDefaultParam(s []string) []string {
    var defaultParam []string
    // add param region
    defaultParam = append(defaultParam, paramRegion)
    // add tab output param
    defaultParam = append(defaultParam, outputCols)
    defaultParam = append(defaultParam, outputRows)

    return append(s, defaultParam...)
}

// 获取configure相关参数
func getConfigureParam(args []string) []string {
    apiName := args[1]
    for confCmd, confParameter := range ConfParameters {
        if strings.EqualFold(confCmd, apiName) {
            return confParameter
        }
    }
    return []string{}
}

// 获取服务参数列表
func getServiceParam(args []string) ([]string, error) {
    if args == nil || len(args) < 2 {
        return []string{}, errors.New(util.GetMessage(util.MSG_AUTO_COMPLETE_PARAM_ERROR, config.Language))
    }
    serviceName := args[0]
    operation := args[1]
    var command Command
    var err error
    var paramSlice []string
    command.definition, err = getProductTemplate(serviceName, operation)
    if err != nil {
        if config.LANG_CN == config.Language {
            return []string{}, err
        }
        // operation does`nt support en, try get cn again
        config.Language = config.LANG_CN
        if command.definition, err = getProductTemplate(serviceName, operation); nil != err {
            return []string{}, err
        }
    }
    // 处理参数，非必要参数不展示
    for _, param := range command.definition.Params {
        if isHiddenParam(param.ParamName) {
            continue
        }
        paramSlice = append(paramSlice, config.ParamPrefix+param.Alias)
    }
    return paramSlice, nil
}

func PrintfWithFormat(w io.Writer, format string, args ...interface{}) (n int, err error) {
    return fmt.Fprint(w, fmt.Sprintf(format, args...))
}

// bash环境获取命令行输入信息
func ParseAutoCompletionForBash() *Complete {
    return ParseCompletion(os.Getenv("COMP_LINE"), os.Getenv("COMP_POINT"))
}

func ParseCompletion(line, point string) *Complete {
    if line == config.NullString {
        return nil
    }

    p, err := strconv.Atoi(point)

    if err != nil {
        return nil
    }

    if p >= len(line) {
        p = len(line)
    }

    args := parseLineForAutoCompletion(line, p)

    allArgsLen := len(args)
    allArgsCurrent := args[len(args)-1]

    //将args中以"-"为前缀的参数放至参数列表
    var paramArgs []string

    for i := len(args) - 1; i >= 0; i-- {
        if strings.HasPrefix(args[i], "-") {
            paramArgs = append(paramArgs, args[i])
            args = removeParam(args, i)
        }
    }

    current := ""
    if strings.HasSuffix(line, " ") {
        if allArgsLen == 1 {
            args = []string{}
        } else {
            args = args[1:]
        }
    } else {
        if allArgsLen > 1 {
            current = allArgsCurrent
            if len(args) == 1 {
                args = []string{""}
            } else {
                args = args[1:]
            }

        } else {
            fmt.Printf("Unexcepted args %v for line '%s'", args, line)
            return nil
        }
    }

    return &Complete{
        CurrentArgs: current,
        Args:        args,
        Parameter:   paramArgs,
        compPoint:   p,
        compLine:    line,
    }
}

// 解析命令行信息
func parseLineForAutoCompletion(line string, point int) []string {
    var param []rune
    args := make([]string, 0)
    for _, char := range line[:point] {
        switch char {
        case ' ', '\t':
            if param != nil {
                args = append(args, string(param))
            }
            param = nil
        default:
            param = append(param, char)
        }
    }

    return append(args, string(param))
}
