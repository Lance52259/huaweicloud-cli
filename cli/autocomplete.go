/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package cli

import (
    "bufio"
    "errors"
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
)

type Complete struct {
    CurrentArgs string
    Args        []string
    Parameter   []string
    compPoint   int
    compLine    string
}

type completionInstaller interface {
    GetBashName() string
    InstallCompletion(cmd string, bin string) error
    UninstallCompletion(cmd string, bin string) error
}

func AutoCompletion(complete *Complete) {
    args := complete.Args
    currentArgs := complete.CurrentArgs
    if args == nil {
        return
    }
    w := os.Stdout
    // hcloud service  && hcloud --help
    if len(args) <= 1 {
        var services []string
        if strings.HasPrefix(currentArgs, config.ParamOnePrefix) {
            // get --help command
            services = paramCommand

            if len(args) == 1 && args[0] == metaOperate {
                // get meta param
                services = meta.MetaOption
            }
        } else {
            // get all service name
            serviceList, _, _, err := getAllService()
            if err != nil {
                services = systemCommand
            } else {
                // append system command
                services = append(serviceList, systemCommand...)
            }

        }

        sort.Strings(services)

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

    serviceAutoComplete(complete)
}

// 获取服务接口及参数
func serviceAutoComplete(complete *Complete) {
    args := complete.Args
    currentArgs := complete.CurrentArgs
    w := os.Stdout
    serviceName := strings.ToLower(args[0])
    var paramSlice []string
    // get system service and operation parameter
    if serviceName == configureOperate || serviceName == metaOperate || serviceName == autoCompleteOperate {
        paramSlice = getSystemParam(args, currentArgs, serviceName)
    } else {
        // get service and operation parameter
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
        for systemCmd, systemOperation := range systemOperations {
            if strings.EqualFold(systemCmd, serviceName) {
                systemParamSlice = systemOperation
            }
        }
    }
    if serviceName == configureOperate && (strings.HasPrefix(currentArgs, config.ParamOnePrefix) || (len(args) == 3 && currentArgs == config.NullString)) {
        systemParamSlice = getConfigureParam(args)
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
            if len(versionList) > 1 && operations.IsMultiple {
                for _, version := range versionList {
                    if version != config.NullString {
                        ServiceParamSlice = append(ServiceParamSlice, apiName+refSeparator+version)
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
        serviceParam, err := getServiceParam(args, Parameter)
        if err != nil {
            return nil
        }

        // add default param
        serviceParam = addDefaultParam(serviceParam)
        ServiceParamSlice = serviceParam
    }
    return ServiceParamSlice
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
    apiName := args[1]
    for confCmd, confParameter := range confParameters {
        if strings.EqualFold(confCmd, apiName) {
            return confParameter
        }
    }
    return nil
}

// 获取服务参数列表
func getServiceParam(args []string, Parameter []string) ([]string, error) {
    if args == nil || len(args) < 2 {
        return nil, errors.New(util.GetMessage(util.MSG_AUTO_COMPLETE_PARAM_ERROR, config.Language))
    }
    serviceName := args[0]
    operation := args[1]
    var command Command
    var err error
    var paramSlice []string

    region := getRegionForYaml(Parameter, serviceName)

    flag, isMultiple, standardOperation := isOperationValid(serviceName, operation)
    if !flag {
        return nil, err
    }

    command.definition, err = getProductTemplate(serviceName, standardOperation, region, isMultiple)
    if err != nil {
        if config.LangCn == config.Language {
            return nil, err
        }
        // operation does`nt support en, try get cn again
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
        paramSlice = append(paramSlice, config.ParamPrefix+param.Alias)
    }
    return paramSlice, nil
}

func PrintfWithFormat(w io.Writer, format string, args ...interface{}) (int, error) {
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

    // 将args中以"-"为前缀的参数放至参数列表
    var paramArgs []string

    for i := len(args) - 1; i >= 0; i-- {
        if strings.HasPrefix(args[i], config.ParamOnePrefix) {
            paramArgs = append(paramArgs, args[i])
            args = append(args[:i], args[i+1:]...)
        }
    }

    current := config.NullString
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
                args = []string{config.NullString}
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
        arg = strings.Replace(arg, quoteSeparator, config.NullString, -1)
        args[i] = strings.Replace(arg, oneQuoteSeparator, config.NullString, -1)
    }

    for j, paramArg := range paramArgs {
        if strings.HasPrefix(paramArg, paramRegion) {
            paramArg = strings.Replace(paramArg, quoteSeparator, config.NullString, -1)
            paramArgs[j] = strings.Replace(paramArg, oneQuoteSeparator, config.NullString, -1)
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

// enable command auto-Complete
func openAutoComplete() {
    s := hCloud
    bin, err := getCliPath()
    if err != nil {
        _ = util.RecordCommand(os.Args, config.Failed)
        util.Errorln(util.GetMessageWithOneParam(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        _ = util.RecordCommand(os.Args, config.Failed)
        util.Errorln(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_ENV_ERROR, config.Language))
        return
    }
    for _, i := range installers {
        err := i.InstallCompletion(s, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    _ = util.RecordCommand(os.Args, config.Success)
    util.Infoln(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS, config.Language))
}

// disable command auto-Complete
func closeAutoComplete() {
    s := hCloud
    bin, err := getCliPath()
    if err != nil {
        _ = util.RecordCommand(os.Args, config.Failed)
        util.Errorln(util.GetMessageWithOneParam(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        _ = util.RecordCommand(os.Args, config.Failed)
        util.Errorln(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, config.Language))
        return
    }
    for _, i := range installers {
        err := i.UninstallCompletion(s, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    _ = util.RecordCommand(os.Args, config.Success)
    util.Infoln(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_SUCCESS, config.Language))
}

// (un)install in bashInstaller
// basically adds/remove from .bashrc:
// complete -C </path/to/completion/command> <command>
type bashInstaller struct {
    shellPath string
}

func (b bashInstaller) GetBashName() string {
    return Bash
}

func (b bashInstaller) InstallCompletion(cmd, bin string) error {
    completeCmd := b.cmd(cmd, bin)
    if lineInFile(b.shellPath, completeCmd) {
        return fmt.Errorf(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR, config.Language))
    }
    err := appendContentToFile(b.shellPath, completeCmd)
    if err != nil {
        return fmt.Errorf(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_ERROR, config.Language))
    }
    return err
}

func (b bashInstaller) UninstallCompletion(cmd, bin string) error {
    completeCmd := b.cmd(cmd, bin)
    if !lineInFile(b.shellPath, completeCmd) {
        return fmt.Errorf(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, config.Language))
    }

    err := removeContentFromFile(b.shellPath, completeCmd)
    if err != nil {
        return fmt.Errorf(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_ERROR, config.Language))
    }
    return err

}

func (bashInstaller) cmd(command, bin string) string {
    return fmt.Sprintf("complete -C %s %s", bin, command)
}

// get binaryPath: hcloud
func getCliPath() (string, error) {
    bin, err := os.Executable()
    if err != nil {
        return config.NullString, err
    }
    return filepath.Abs(bin)
}

// get .bashrc/.bash_profile/.bash_login/.profile in bash
func getCompleteBash() (i []completionInstaller) {
    for _, rc := range [...]string{".bashrc", ".bash_profile", ".bash_login", ".profile"} {
        if file := checkFilePath(rc); file != config.NullString {
            i = append(i, bashInstaller{file})
            break
        }
    }
    return
}

// get bash tool path
func checkFilePath(name string) string {
    path := filepath.Join(util.GetHomePath(), name)
    if _, err := os.Stat(path); err != nil {
        return config.NullString
    }
    return path
}

// 判断 complete -C </path/to/completion/command> <command> 命令是否已经在文件里
func lineInFile(name string, lookFor string) bool {
    file, err := os.Open(name)
    if err != nil {
        return false
    }
    defer file.Close()
    r := bufio.NewReader(file)
    prefix := []byte{}
    for {
        line, isPrefix, err := r.ReadLine()
        if err == io.EOF || err != nil {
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
        return err
    }
    defer file.Close()
    _, err = file.WriteString(fmt.Sprintf("\n%s\n", content))
    return err
}

// 将 complete -C </path/to/completion/command> <command> 从文件里删除
func removeContentFromFile(name string, content string) error {
    backup := name + ".bck"
    // 将文件内容复制到.bck 的备份文件中
    err := copyFile(name, backup)
    if err != nil {
        return err
    }
    // 将除content之外的内容复制到临时文件中
    temp, err := removeContentToTempFile(name, content)
    if err != nil {
        return err
    }
    // 将临时文件的内容复制回初始源文件中
    err = copyFile(temp, name)
    if err != nil {
        return err
    }
    // 删除备份文件
    err = os.Remove(backup)
    if err != nil {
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
        return config.NullString, err
    }
    defer rf.Close()
    // 创建一个新的,使用"_temp.bck"为后缀的临时文件
    wf, err := os.Create(backup)
    if err != nil {
        return config.NullString, err
    }
    defer wf.Close()

    r := bufio.NewReader(rf)
    prefix := []byte{}
    for {
        line, isPrefix, err := r.ReadLine()
        if err == io.EOF {
            break
        }
        if err != nil {
            return config.NullString, err
        }
        if isPrefix {
            prefix = append(prefix, line...)
            continue
        }
        line = append(prefix, line...)
        str := string(line)
        if str == content || str == config.NullString {
            continue
        }
        _, err = wf.WriteString(str + util.NewlineSeparator)
        if err != nil {
            return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_WRITE_CONTENT_TO_FILE_ERROR, config.Language))
        }
        prefix = prefix[:0]
    }
    return wf.Name(), nil
}
