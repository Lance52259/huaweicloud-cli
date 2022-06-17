// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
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
)

type completionInstaller interface {
    InstallCompletion(cmd string, bin string) error
    UninstallCompletion(cmd string, bin string) error
}

// 开启自动补全命令
func openAutoComplete() {
    installers, bin, err := getInstallers()
    if err != nil {
        util.Errorln(util.AddCliErrorTag(err))
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return
    }
    if len(installers) <= 0 {
        util.Errorln(util.AddUseErrorTag(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_ENV_ERROR)))
        return
    }
    for _, i := range installers {
        err = i.InstallCompletion(util.CliShortName, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    util.Infoln(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS))
}

// 获取cli工具的绝对路径和用户的环境文件
func getInstallers() ([]completionInstaller, string, error) {
    var err error
    var installers []completionInstaller
    var bin string
    bin, err = getCliPath()
    if err != nil {
        return installers, bin, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_GET_BINARY_PATH_ERROR, util.CliShortName))
    }
    installers, err = getCompleteBash()
    if err != nil {
        return installers, bin, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_GET_CURRENT_USER_HOME_ERROR, err.Error()))
    }
    return installers, bin, nil
}

// 关闭自动补全命令
func closeAutoComplete() {
    installers, bin, err := getInstallers()
    if err != nil {
        util.Errorln(util.AddCliErrorTag(err))
        util.CliLogError(fmt.Sprint(util.CliError, err.Error()))
        return
    }
    if len(installers) <= 0 {
        util.Errorln(util.AddUseErrorTag(util.GetMessageWithOneParam(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, util.CliShortName)))
        return
    }
    for _, i := range installers {
        err = i.UninstallCompletion(util.CliShortName, bin)
        if err != nil {
            util.Errorln(err)
            return
        }
    }
    util.Infoln(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_SUCCESS))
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
        return util.AddUseErrorTag(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_SETTED_ERROR))
    }
    err := appendContentToFile(b.shellPath, completeCmd)
    if err != nil {
        return util.AddCliErrorTag(util.GetMessageWithOneParam(util.MSG_SET_COMMAND_AUTO_COMPLETE_ERROR, err.Error()))
    }
    return err
}

// 关闭自动补全
func (b bashInstaller) UninstallCompletion(cmd, bin string) error {
    completeCmd := b.cmd(cmd, bin)
    if !lineInFile(b.shellPath, completeCmd) {
        return util.AddUseErrorTag(util.GetMessageWithOneParam(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, util.CliShortName))
    }

    err := removeContentFromFile(b.shellPath, completeCmd)
    if err != nil {
        return util.AddCliErrorTag(util.GetMessageWithOneParam(util.MSG_DIS_COMMAND_AUTO_COMPLETE_ERROR, err.Error()))
    }
    return err

}

func (bashInstaller) cmd(command, bin string) string {
    return fmt.Sprintf("complete -C %s %s", bin, command)
}

// 自动补全帮助信息
func autoCompleteHelp(write io.Writer) {
    config.ShowCliInfo(write)
    completeTip := util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIP)
    completeCommand := util.CliShortName + " auto-complete <operation>"
    fmt.Fprint(write, config.FormatPrint(config.FormatWithOperations, completeTip, completeCommand, config.AvailableOperation))
    for _, completeOperation := range config.CompleteCmd {
        util.NoteWrite(write, util.SpaceStr+completeOperation)
    }
}

// 自动补全级命令帮助信息
func autoCompleteOperationHelp(operation string, write io.Writer) {
    config.ShowCliInfo(write)
    util.WritePrint(write, "%s%s\n", config.Description, config.Colon)
    if operationFunc, ok := autoCompleteOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

func autoCompleteOnHelp(write io.Writer) {
    completeOnTip := util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)
    completeOnCommand := util.CliShortName + " auto-complete on"
    fmt.Fprint(write, config.FormatPrintWithOutParam(completeOnTip, completeOnCommand))
}

func autoCompleteOffHelp(write io.Writer) {
    completeOffTip := util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)
    completeOffCommand := util.CliShortName + " auto-complete off"
    fmt.Fprint(write, config.FormatPrintWithOutParam(completeOffTip, completeOffCommand))
}

// 获取cli二进制文件路径
func getCliPath() (string, error) {
    bin, err := os.Executable()
    if err != nil {
        return util.NullString, err
    }
    return filepath.Abs(bin)
}

// 获取bash目录下的.bashrc/.bash_profile/.bash_login/.profile文件
func getCompleteBash() (i []completionInstaller, err error) {
    homePath, err := util.GetHomePath()
    if err != nil {
        return
    }
    for _, rc := range [...]string{".bashrc", ".bash_profile", ".bash_login", ".profile"} {
        if file := checkFilePath(homePath, rc); file != util.NullString {
            i = append(i, bashInstaller{file})
            return
        }
    }
    return
}

// 获取bash工具的路径
func checkFilePath(homePath, name string) string {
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
        util.CLIDebug(fmt.Sprintf("Failed to open %s. Cause: %s", name, err.Error()))
        return false
    }
    defer file.Close()
    r := bufio.NewReader(file)
    var prefix []byte
    for {
        line, isPrefix, err := r.ReadLine()
        if err != nil {
            util.CLIDebug(fmt.Sprintf("Failed to read %s. Cause: %s", name, err.Error()))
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
    err := util.CopyFile(name, backup)
    if err != nil {
        return err
    }
    // 将除content之外的内容复制到临时文件中
    temp, err := removeContentToTempFile(name, content)
    if err != nil {
        return err
    }
    // 将临时文件的内容复制回初始源文件中
    err = util.CopyFile(temp, name)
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
