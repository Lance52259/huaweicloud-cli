// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bufio"
    "fmt"
    "github.com/c-bata/go-prompt"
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
}

type completionInstaller interface {
    InstallCompletion(cmd string, bin string) error
    UninstallCompletion(cmd string, bin string) error
}

// 进行命令自动补全
func (complete *Complete) AutoCompletion() []prompt.Suggest {
    args := complete.Args
    currentArgs := complete.CurrentArgs
    TimeoutMap[config.ReadTimeout] = 500 * time.Millisecond
    TimeoutMap[config.ConnectTimeout] = 200 * time.Millisecond
    if len(args) > 1 {
        return complete.serviceAutoComplete()
    }
    if strings.HasPrefix(currentArgs, util.ParamOnePrefix) {
        if len(args) == 0 {
            // --help时补全参数
            return getPromptSuggest(paramCommand)
        }
        if strings.EqualFold(args[0], metaOperate) {
            // meta --clear时补全参数
            return []prompt.Suggest{{Text: clear, Description: util.GetMessage(util.MSG_META_USAGE_TIP)}}
        }
        return nil
    }
    // 获取所有服务
    var resultList []prompt.Suggest
    if serviceDefinitionList, _, err := getAllService(); err == nil {
        resultList = removeDupServiceSuggest(serviceDefinitionList)
    }
    resultList = append(resultList, systemCommandSuggest...)
    sortPromptSuggest(resultList)
    return resultList
}

func sortPromptSuggest(result []prompt.Suggest) {
    sort.Slice(result, func(i, j int) bool {
        return result[i].Text < result[j].Text
    })
}

func getPromptSuggest(paramCommand []string) []prompt.Suggest {
    var suggestList []prompt.Suggest
    for _, param := range paramCommand {
        if paramDescription, ok := config.ReservedParamOptions[param[2:]]; ok {
            suggestList = append(suggestList, prompt.Suggest{Text: param, Description: util.GetMessage(paramDescription)})
        }
    }
    return suggestList
}

func PrintAutoComplete(services []prompt.Suggest, currentArgs string) {
    w := os.Stdout
    var err error
    for _, service := range services {
        if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
            continue
        }
        if strings.Contains(currentArgs, util.EqualSign) {
            if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
                _, err = PrintfWithFormat(w, "%s\n", split[1])
            }
        } else {
            _, err = PrintfWithFormat(w, "%s\n", service.Text)
        }
        if err != nil {
            return
        }
    }
}

// 自动补全系统命令或服务接口参数
func (complete *Complete) serviceAutoComplete() []prompt.Suggest {
    if len(complete.Args) < 2 {
        return nil
    }
    // 获取系统命令及参数
    if util.IsElemInSlice(strings.ToLower(complete.Args[0]), systemOperates) {
        return complete.getSystemParam()
    }
    // 获取服务及接口参数
    return complete.getServiceParameter()
}

// 获取系统命令或参数
func (complete *Complete) getSystemParam() []prompt.Suggest {
    args := complete.Args
    currentArgs := complete.CurrentArgs
    serviceName := strings.ToLower(args[0])
    operationName := strings.ToLower(args[1])
    if len(args) == 2 {
        if strings.HasPrefix(currentArgs, util.ParamOnePrefix) {
            return getConfigureOrLogParam(serviceName, operationName)
        }
        if systemOperationSuggest, ok := systemOperationSuggests[serviceName]; ok {
            return systemOperationSuggest
        }
    }

    if len(args) == 3 && currentArgs == util.NullString {
        return getConfigureOrLogParam(serviceName, operationName)
    }
    return nil
}

// 获取configure或log的相关参数
func getConfigureOrLogParam(serviceName, apiName string) []prompt.Suggest {
    if serviceName == configureOperate {
        if confParameter, ok := confParameters[apiName]; ok {
            return getPromptSuggest(confParameter)
        }
    }
    if serviceName == logOperate {
        if logParameter, ok := logParameters[apiName]; ok {
            return getPromptSuggest(logParameter)
        }
    }
    return nil
}

// 获取服务接口或参数
func (complete *Complete) getServiceParameter() []prompt.Suggest {

    serviceName := strings.ToLower(complete.Args[0])
    currentArgs := complete.CurrentArgs
    operation := complete.Args[1]
    if len(complete.Args) == 2 {
        if strings.HasPrefix(currentArgs, util.ParamOnePrefix) {
            return complete.getServiceParam(serviceName, operation)
        }
        operationList, _, err := getServiceOperations(serviceName)
        if err != nil {
            return nil
        }
        serviceParamSlice := getParamSuggests(operationList)
        sortPromptSuggest(serviceParamSlice)
        return serviceParamSlice
    }

    if len(complete.Args) == 3 && currentArgs == util.NullString {
        return complete.getServiceParam(serviceName, operation)
    }
    return nil
}

// 拼接api接口名和版本号
func combApiAndVersion(apiName string, version string) string {
    return apiName + util.RefSeparator + version
}

// 获取服务参数列表
func (complete *Complete) getServiceParam(serviceName, operation string) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    standardService, category, err := isServiceValid(serviceName)
    if err != nil {
        return paramSlice
    }
    compCommand := &Command{service: standardService, serviceCategory: category, isAutoComplete: true}
    operationList, err := isOperationValid(compCommand, operation)
    if err != nil {
        return paramSlice
    }
    compCommand.isMultiple = operationList.IsMultiple
    err = hasDuplicateParam(complete.Parameter)
    if err != nil {
        return paramSlice
    }
    regionList, _, err := GetApiRegionList(compCommand.service, strings.Split(compCommand.operation, util.RefSeparator))
    if err != nil || regionList == nil {
        return paramSlice
    }
    region, regionIndex := getRegionForYaml(complete.Parameter, compCommand.service, compCommand.operation, true)
    if !util.IsElemInSlice(region, regionList.RegionList) {
        return complete.completeRegionValue(regionIndex, region, regionList)
    }
    // 根据region信息添加接口版本信息
    addApiVersionInfo(compCommand, region)
    compCommand.definition, err = getProductTemplate(compCommand, region)
    if err != nil {
        return paramSlice
    }
    // 排序
    sort.Sort(ParamSlice(compCommand.definition.Params))

    // 输入等号时提示参数值
    if strings.Contains(complete.CurrentArgs, util.EqualSign) {
        return complete.completeParamValues(compCommand)
    }
    // 处理参数，非必要参数不展示
    printHiddenParams, hasRegion, err := complete.getHiddenParams(compCommand.service)
    if err != nil {
        return paramSlice
    }
    if !hasRegion {
        // 添加默认参数region
        paramSlice = append(paramSlice, prompt.Suggest{Text: paramRegion, Description: "(required) [string] " + getRegionOrProjectUsage(config.Region)})
    }
    var description string
    for _, param := range compCommand.definition.Params {
        if param.ParamName == util.NullString || util.IsContainParam(param.ParamName, printHiddenParams) {
            continue
        }
        description = param.Usage
        if isNeedChangeDescription(&param, category) {
            description = getRegionOrProjectUsage(config.SystemProjectId)
        }
        if description != util.NullString && param.ParamType != util.NullString {
            description = "[" + param.ParamType + "] " + description
        }
        if description != util.NullString && param.Required {
            description = "(required) " + description
        }
        paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + param.ParamName, Description: description})
    }
    return paramSlice
}

// 当前region不正确时，提示正确的region值
func (complete *Complete) completeRegionValue(regionIndex int, region string, regionList *meta.ApiRegionList) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    if complete.isWrongRegionInLine(regionIndex, region) {
        // 若错误的region来自于当前输入行，则不再提示补全任何参数
        return paramSlice
    }
    regionKey := paramRegionEqual
    if regionIndex == config.CliRegionMark || strings.HasPrefix(paramRegionWithCliEqual, complete.CurrentArgs) {
        regionKey = paramRegionWithCliEqual
    }
    for _, value := range regionList.RegionList {
        paramSlice = append(paramSlice, prompt.Suggest{Text: regionKey + value})
    }
    sortPromptSuggest(paramSlice)
    return paramSlice
}

// 判断当前的错误的region是否是从当前命令行中获取的
func (complete *Complete) isWrongRegionInLine(regionIndex int, region string) bool {
    return (regionIndex >= 0 && paramRegionEqual+region != complete.CurrentArgs) ||
        (regionIndex == config.CliRegionMark && paramRegionWithCliEqual+region != complete.CurrentArgs)
}

// 自动补全当前参数的value值
func (complete *Complete) completeParamValues(compCommand *Command) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    if compCommand == nil || !isParam(complete.CurrentArgs) {
        return paramSlice
    }
    idx := strings.Index(complete.CurrentArgs, util.EqualSign)
    currentParamKey := complete.CurrentArgs[2:idx]
    if currentParamKey == config.Region {
        regionList, _, err := GetApiRegionList(compCommand.service, strings.Split(compCommand.operation, util.RefSeparator))
        if err == nil {
            for _, value := range regionList.RegionList {
                paramSlice = append(paramSlice, prompt.Suggest{Text: paramRegionEqual + value})
            }
            sortPromptSuggest(paramSlice)
        }
        return paramSlice
    }
    if compCommand.definition == nil || compCommand.definition.Params == nil {
        return paramSlice
    }
    for _, param := range compCommand.definition.Params {
        if paramMach, _ := checkIsParamObject(param.ParamName, replaceDigits(currentParamKey)); paramMach {
            return getParamValueFromYaml(param, complete.CurrentArgs[:idx+1])
        }
    }
    return paramSlice
}

// 自动补全时提示参数的value值选项，包括：bool类型，枚举类型，默认值
func getParamValueFromYaml(param meta.InnerParam, paramKey string) []prompt.Suggest {
    if param.ParamType == string(booleanType) {
        return []prompt.Suggest{{Text: paramKey + "true"}, {Text: paramKey + "false"}}
    }
    var paramSlice []prompt.Suggest
    if len(param.EnumValue) > 0 {
        for _, value := range param.EnumValue {
            enumStr, ok := value.(string)
            if ok {
                paramSlice = append(paramSlice, prompt.Suggest{Text: paramKey + enumStr})
            }
        }
        sortPromptSuggest(paramSlice)
        return paramSlice
    }
    if defaultStr, ok := param.Default.(string); ok && len(defaultStr) > 0 {
        return append(paramSlice, prompt.Suggest{Text: paramKey + defaultStr})
    }
    return paramSlice
}

// 自动补全时避免提示已输入参数
func (complete *Complete) getHiddenParams(service string) ([]string, bool, error) {
    var hasRegion bool
    printHiddenParams := hiddenParams
    if util.IsContainParam(service, denyAkSkService) {
        printHiddenParams = denyAkSkHiddenParams
    }
    // 命令行中已有参数不重复提示
    isHelp := util.IsHelp(complete.Parameter)
    for _, inputParam := range complete.Parameter {
        paramKey, paramValue := getParamDetail(inputParam)
        // 若当前输入行中有不规范参数，不再自动提示补全参数
        if paramValue == util.NullString && !isHelp && !isNoValueParam(inputParam) && inputParam != complete.CurrentArgs {
            return nil, hasRegion, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, paramKey))
        }
        if strings.Contains(paramKey, util.ParamArray) || strings.Contains(paramKey, util.ParamObject) {
            continue
        }
        printHiddenParams = append(printHiddenParams, paramKey)
        if paramKey == config.Region || paramKey == config.RegionWithCli {
            hasRegion = true
        }
    }
    return printHiddenParams, hasRegion, nil
}

func isNeedChangeDescription(param *meta.InnerParam, category string) bool {
    if param.ParamName == config.SystemProjectId {
        return true
    }
    return param.ParamName == userProjectId && param.Position == string(path) && !isSpecialCategory(category)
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
    if allArgsLen == 0 {
        return nil
    }
    current := args[allArgsLen-1]

    // 将args中以"-"为前缀的参数放至参数列表
    var paramArgs []string

    for i := allArgsLen - 1; i >= 0; i-- {
        if strings.HasPrefix(args[i], util.ParamOnePrefix) {
            paramArgs = append(paramArgs, args[i])
            args = append(args[:i], args[i+1:]...)
        }
    }

    if strings.HasSuffix(line, util.OneSpaceStr) {
        current = util.NullString
        args = args[1:]
    } else {
        if allArgsLen > 1 {
            args = args[1:]
        } else {
            return &Complete{}
        }
    }

    args, paramArgs = removeQuote(args, paramArgs)

    return &Complete{
        CurrentArgs: current,
        Args:        args,
        Parameter:   paramArgs,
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
    s := util.HCloud
    bin, err := getCliPath()
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_GET_BINARY_PATH_ERROR, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        util.UseError.Errorln(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_ENV_ERROR))
        return
    }
    for _, i := range installers {
        err := i.InstallCompletion(s, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    util.Infoln(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS))
}

// 关闭自动补全命令
func closeAutoComplete() {
    s := util.HCloud
    bin, err := getCliPath()
    if err != nil {
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_GET_BINARY_PATH_ERROR, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        util.UseError.Errorln(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR))
        return
    }
    for _, i := range installers {
        err := i.UninstallCompletion(s, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    util.Infoln(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_SUCCESS))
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
        return util.UseError.FomatError(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR))
    }
    err := appendContentToFile(b.shellPath, completeCmd)
    if err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_SET_COMMAND_AUTO_COMPLETE_ERROR, err.Error()))
    }
    return err
}

// 关闭自动补全
func (b bashInstaller) UninstallCompletion(cmd, bin string) error {
    completeCmd := b.cmd(cmd, bin)
    if !lineInFile(b.shellPath, completeCmd) {
        return util.UseError.FomatError(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR))
    }

    err := removeContentFromFile(b.shellPath, completeCmd)
    if err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_DIS_COMMAND_AUTO_COMPLETE_ERROR, err.Error()))
    }
    return err

}

func (bashInstaller) cmd(command, bin string) string {
    return fmt.Sprintf("complete -C %s %s", bin, command)
}

// 获取util.HCloud文件路径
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
        if renameErr := os.Rename(backup, name); renameErr != nil {
            err = renameErr
        }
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
            return util.NullString, err
        }
        prefix = prefix[:0]
    }
    return wf.Name(), nil
}
