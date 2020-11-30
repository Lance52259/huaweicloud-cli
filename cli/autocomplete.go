// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bufio"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "os"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
    "time"
)

type Complete struct {
    CurrentArgs string
    Args        []string
    Parameter   []string
    compPoint   int
    compLine    string
}

type completionInstaller interface {
    InstallCompletion(cmd string, bin string) error
    UninstallCompletion(cmd string, bin string) error
}

// 进行命令自动补全
func AutoCompletion(complete *Complete) {
    args := complete.Args
    currentArgs := complete.CurrentArgs
    if args == nil {
        return
    }
    w := os.Stdout
    TimeoutMap[config.ReadTimeout] = 500 * time.Millisecond
    TimeoutMap[config.ConnectTimeout] = 200 * time.Millisecond
    // hcloud service  && hcloud --help
    if len(args) <= 1 {
        var services []string
        if strings.HasPrefix(currentArgs, config.ParamOnePrefix) {
            // --help时补全参数
            services = paramCommand
        } else {
            // 获取所有服务
            serviceList, _, _, err := getAllService()
            if err != nil {
                services = systemCommand
            } else {
                // 追加系统命令
                services = append(serviceList, systemCommand...)
            }
        }

        sort.Strings(services)

        for _, service := range services {
            if !strings.HasPrefix(strings.ToLower(service), strings.ToLower(currentArgs)) {
                continue
            }
            _, err := PrintfWithFormat(w, "%s\n", service)
            if err != nil {
                return
            }
        }
        return
    }

    serviceAutoComplete(complete)
}

// 自动补全系统命令或服务接口参数
func serviceAutoComplete(complete *Complete) {
    args := complete.Args
    currentArgs := complete.CurrentArgs
    w := os.Stdout
    if len(args) < 1 {
        return
    }
    serviceName := strings.ToLower(args[0])
    var paramSlice []string
    // 获取系统命令及参数
    if util.IsElemInSlice(serviceName, autoCompleteOperates) {
        paramSlice = getSystemParam(args, currentArgs, serviceName)
    } else {
        // 获取服务及接口参数
        paramSlice = getServiceParameter(args, currentArgs, serviceName, complete.Parameter)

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
    if len(args) == 2 {
        if systemOperation, ok := systemOperations[strings.ToLower(serviceName)]; ok {
            systemParamSlice = systemOperation
        }
    }
    if strings.HasPrefix(currentArgs, config.ParamOnePrefix) || (len(args) == 3 && currentArgs == util.NullString) {
        if serviceName == configureOperate {
            systemParamSlice = getConfigureParam(args)
        } else if serviceName == logOperate {
            systemParamSlice = getLogParam(args)
        }
    }

    return systemParamSlice
}

// 获取服务接口或参数
func getServiceParameter(args []string, currentArgs string, serviceName string, Parameter []string) []string {
    var ServiceParamSlice []string
    if len(args) == 2 {
        operations, _, err := getServiceOperations(serviceName)
        if err != nil {
            return nil
        }
        for apiName, versionList := range operations.ApiList {
            if !operations.IsMultiple || len(versionList) <= 1 {
                ServiceParamSlice = append(ServiceParamSlice, apiName)
                continue
            }
            for _, version := range versionList {
                targetApiNameAndVersion := spliceApiNameAndVersion(apiName, version)
                ServiceParamSlice = append(ServiceParamSlice, targetApiNameAndVersion)
            }
        }
    }
    if strings.HasPrefix(currentArgs, config.ParamOnePrefix) || (len(args) == 3 && currentArgs == util.NullString) {
        serviceParam, err := getServiceParam(args, Parameter)
        if err != nil {
            return nil
        }

        // 添加默认参数
        serviceParam = addDefaultParam(serviceParam)
        ServiceParamSlice = serviceParam
    }
    return ServiceParamSlice
}

// 拼接api接口名和版本号
func spliceApiNameAndVersion(apiName string, version string) string {
    if version != util.NullString {
        return apiName + refSeparator + version
    }
    return apiName
}

// 增加默认参数
func addDefaultParam(s []string) []string {
    var defaultParam []string
    // add param region
    defaultParam = append(defaultParam, paramRegion)
    return append(s, defaultParam...)
}

// 获取configure相关参数
func getConfigureParam(args []string) []string {
    if len(args) < 2 {
        return nil
    }
    apiName := args[1]
    if confParameter, ok := confParameters[strings.ToLower(apiName)]; ok {
        return confParameter
    }
    return nil
}

// 获取log相关参数
func getLogParam(args []string) []string {
    if len(args) < 2 {
        return nil
    }
    apiName := args[1]
    if logParameter, ok := logParameters[strings.ToLower(apiName)]; ok {
        return logParameter
    }
    return nil
}

// 获取服务参数列表
func getServiceParam(args []string, Parameter []string) ([]string, error) {
    if len(args) < 2 {
        return nil, util.CliError.FomatError(util.GetMessage(util.MSG_AUTO_COMPLETE_PARAM_ERROR, config.Language))
    }
    serviceName := args[0]
    operation := args[1]
    var command Command
    var err error
    var paramSlice []string

    region, _ := getRegionForYaml(Parameter, serviceName, operation, true)

    flag, isMultiple, standardOperation := isOperationValid(serviceName, operation)
    if !flag {
        return nil, nil
    }

    command.definition, err = getProductTemplate(serviceName, standardOperation, region, isMultiple)
    if err != nil {
        if config.LangCn == config.Language {
            return nil, err
        }
        config.Language = config.LangCn
        if command.definition, err = getProductTemplate(serviceName, standardOperation, region, isMultiple); err != nil {
            return nil, err
        }
    }
    // 处理参数，非必要参数不展示
    for _, param := range command.definition.Params {
        printHiddenParams := hiddenParams
        if util.IsContainParam(serviceName, denyAkSkService) {
            printHiddenParams = denyAkSkHiddenParams
        }
        if util.IsContainParam(param.ParamName, printHiddenParams) {
            continue
        }
        paramSlice = append(paramSlice, util.ParamPrefix+param.ParamName)
    }
    return paramSlice, nil
}

// 格式化输出
func PrintfWithFormat(w io.Writer, format string, args ...interface{}) (int, error) {
    return fmt.Fprint(w, fmt.Sprintf(format, args...))
}

// bash环境获取命令行输入信息
func ParseAutoCompletionForBash() *Complete {
    return ParseCompletion(os.Getenv(util.CompLine), os.Getenv(util.CompPoint))
}

// 解析命令行输入信息并对参数做预处理
func ParseCompletion(line, point string) *Complete {
    if line == util.NullString {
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

    // 将args中以"-"为前缀的参数放至参数列表
    var paramArgs []string

    for i := len(args) - 1; i >= 0; i-- {
        if strings.HasPrefix(args[i], config.ParamOnePrefix) {
            paramArgs = append(paramArgs, args[i])
            args = append(args[:i], args[i+1:]...)
        }
    }

    current := util.NullString
    if strings.HasSuffix(line, config.OneSpaceStr) {
        if allArgsLen == 1 {
            args = []string{}
        } else {
            args = args[1:]
        }
    } else {
        if allArgsLen > 1 {
            current = allArgsCurrent
            if len(args) == 1 {
                args = []string{util.NullString}
            } else {
                args = args[1:]
            }

        } else {
            fmt.Printf("Unexcepted args %v for line '%s'", args, line)
            return nil
        }
    }

    args, paramArgs = removeQuote(args, paramArgs)

    return &Complete{
        CurrentArgs: current,
        Args:        args,
        Parameter:   paramArgs,
        compPoint:   p,
        compLine:    line,
    }
}

// 去除服务、接口、以及region中的"及'
func removeQuote(args, paramArgs []string) ([]string, []string) {
    for i, arg := range args {
        arg = strings.Replace(arg, quoteSeparator, util.NullString, -1)
        args[i] = strings.Replace(arg, oneQuoteSeparator, util.NullString, -1)
    }

    for j, paramArg := range paramArgs {
        if strings.HasPrefix(paramArg, paramRegion) {
            paramArg = strings.Replace(paramArg, quoteSeparator, util.NullString, -1)
            paramArgs[j] = strings.Replace(paramArg, oneQuoteSeparator, util.NullString, -1)
            break
        }
    }
    return args, paramArgs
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

// 开启自动补全命令
func openAutoComplete() {
    s := hCloud
    bin, err := getCliPath()
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        util.UseError.Errorln(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_ENV_ERROR, config.Language))
        return
    }
    for _, i := range installers {
        err := i.InstallCompletion(s, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    util.Infoln(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS, config.Language))
}

// 关闭自动补全命令
func closeAutoComplete() {
    s := hCloud
    bin, err := getCliPath()
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        util.UseError.Errorln(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, config.Language))
        return
    }
    for _, i := range installers {
        err := i.UninstallCompletion(s, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    util.Infoln(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_SUCCESS, config.Language))
}

// (un)install in bashInstaller
// basically adds/remove from .bashrc:
// complete -C </path/to/completion/command> <command>
type bashInstaller struct {
    shellPath string
}

// 开启自动补全
func (b bashInstaller) InstallCompletion(cmd, bin string) error {
    completeCmd := b.cmd(cmd, bin)
    if lineInFile(b.shellPath, completeCmd) {
        return util.UseError.FomatError(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR, config.Language))
    }
    err := appendContentToFile(b.shellPath, completeCmd)
    if err != nil {
        return util.CliError.FomatError(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_ERROR, config.Language))
    }
    return err
}

// 关闭自动补全
func (b bashInstaller) UninstallCompletion(cmd, bin string) error {
    completeCmd := b.cmd(cmd, bin)
    if !lineInFile(b.shellPath, completeCmd) {
        return util.UseError.FomatError(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, config.Language))
    }

    err := removeContentFromFile(b.shellPath, completeCmd)
    if err != nil {
        return util.CliError.FomatError(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_ERROR, config.Language))
    }
    return err

}

func (bashInstaller) cmd(command, bin string) string {
    return fmt.Sprintf("complete -C %s %s", bin, command)
}

// 获取hcloud文件路径
func getCliPath() (string, error) {
    bin, err := os.Executable()
    if err != nil {
        return util.NullString, err
    }
    return filepath.Abs(bin)
}

// 获取bash目录下的.bashrc/.bash_profile/.bash_login/.profile文件
func getCompleteBash() (i []completionInstaller) {
    for _, rc := range [...]string{".bashrc", ".bash_profile", ".bash_login", ".profile"} {
        if file := checkFilePath(rc); file != util.NullString {
            i = append(i, bashInstaller{file})
            break
        }
    }
    return
}

// 获取bash工具的路径
func checkFilePath(name string) string {
    homePath, err := util.GetHomePath()
    if err != nil {
        return util.NullString
    }
    path := filepath.Join(homePath, name)
    if _, err := os.Stat(path); err != nil {
        return util.NullString
    }
    return path
}

// 判断 complete -C </path/to/completion/command> <command> 命令是否已经在文件里
func lineInFile(name string, lookFor string) bool {
    file, err := os.Open(name)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("Failed to open %s for %s.", name, err.Error()))
        return false
    }
    defer file.Close()
    r := bufio.NewReader(file)
    var prefix []byte
    for {
        line, isPrefix, err := r.ReadLine()
        if err == io.EOF || err != nil {
            util.CLIDebug("Failed to read:" + err.Error())
            return false
        }
        if isPrefix {
            prefix = append(prefix, line...)
            continue
        }
        line = append(prefix, line...)
        if string(line) == lookFor {
            return true
        }
        prefix = prefix[:0]
    }
}

// 将 complete -C </path/to/completion/command> <command> 写入到文件里
func appendContentToFile(name string, content string) error {
    file, err := os.OpenFile(name, os.O_RDWR|os.O_APPEND, 0)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("Failed to open %s for %s.", name, err.Error()))
        return err
    }
    defer file.Close()
    _, err = file.WriteString(fmt.Sprintf("\n%s\n", content))
    return err
}

// 将 complete -C </path/to/completion/command> <command> 从文件里删除
func removeContentFromFile(name string, content string) error {
    backup := name + meta.BckSuffix
    // 将文件内容复制到.bck 的备份文件中
    err := copyFile(name, backup)
    if err != nil {
        util.CLIDebug("Failed to copy file:" + err.Error())
        return err
    }
    // 将除content之外的内容复制到临时文件中
    temp, err := removeContentToTempFile(name, content)
    if err != nil {
        util.CLIDebug("Failed to remove content to temp file:" + err.Error())
        return err
    }
    // 将临时文件的内容复制回初始源文件中
    err = copyFile(temp, name)
    if err != nil {
        util.CLIDebug("Failed to copy temp file:" + err.Error())
        if renameErr := os.Rename(backup, name); renameErr != nil {
            util.CLIDebug("Failed to rename file:" + err.Error())
            err = renameErr
        }
        return err
    }
    // 删除备份文件
    err = os.Remove(backup)
    if err != nil {
        util.CLIDebug("Failed to remove file:" + err.Error())
        return err
    }
    return os.Remove(temp)
}

// 文件内容拷贝
func copyFile(src string, dst string) error {
    in, err := os.Open(src)
    if err != nil {
        return err
    }
    defer in.Close()
    out, err := os.Create(dst)
    if err != nil {
        return err
    }
    defer out.Close()
    _, err = io.Copy(out, in)
    return err
}

// 将原文件中的内容复制到临时文件里
func removeContentToTempFile(name, content string) (string, error) {
    backup := name + "_temp.bck"
    rf, err := os.Open(name)
    if err != nil {
        return util.NullString, err
    }
    defer rf.Close()
    // 创建一个新的,使用"_temp.bck"为后缀的临时文件
    wf, err := os.Create(backup)
    if err != nil {
        return util.NullString, err
    }
    defer wf.Close()

    r := bufio.NewReader(rf)
    var prefix []byte
    for {
        line, isPrefix, err := r.ReadLine()
        if err == io.EOF {
            break
        }
        if err != nil {
            return util.NullString, err
        }
        if isPrefix {
            prefix = append(prefix, line...)
            continue
        }
        line = append(prefix, line...)
        str := string(line)
        if str == content || str == util.NullString {
            continue
        }
        _, err = wf.WriteString(str + util.NewlineSeparator)
        if err != nil {
            return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_WRITE_CONTENT_TO_FILE_ERROR, config.Language))
        }
        prefix = prefix[:0]
    }
    return wf.Name(), nil
}
