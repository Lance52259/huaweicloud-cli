package cli

import (
    "bufio"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "io"
    "os"
    "path/filepath"
)

type completionInstaller interface {
    GetBashName() string
    InstallCompletion(cmd string, bin string) error
    UninstallCompletion(cmd string, bin string) error
}

// enable command auto-Complete
func openAutoComplete(singleCmd []string) {
    s := Hcloud
    bin, err := getCliPath()
    if err != nil {
        _ = util.RecordCommand(os.Args, config.Failed)
        fmt.Println(util.GetMessage1(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        _ = util.RecordCommand(os.Args, config.Failed)
        fmt.Println(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_ENV_ERROR, config.Language))
        return
    }
    for _, i := range installers {
        err := i.InstallCompletion(s, bin)
        if err != nil {
            fmt.Println(err)
            return
        }
    }
    _ = util.RecordCommand(os.Args, config.Success)
    fmt.Println(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS, config.Language))
}

// disable command auto-Complete
func closeAutoComplete(singleCmd []string) {
    s := Hcloud
    bin, err := getCliPath()
    if err != nil {
        _ = util.RecordCommand(os.Args, config.Failed)
        fmt.Println(util.GetMessage1(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        _ = util.RecordCommand(os.Args, config.Failed)
        fmt.Println(util.GetMessage(util.MSG_COMMAND_AUTO_COMPLETE_UNSET_ERROR, config.Language))
        return
    }
    for _, i := range installers {
        err := i.UninstallCompletion(s, bin)
        if err != nil {
            fmt.Println(err)
            return
        }
    }
    _ = util.RecordCommand(os.Args, config.Success)
    fmt.Println(util.GetMessage(util.MSG_DIS_COMMAND_AUTO_COMPLETE_SUCCESS, config.Language))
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
        return "", err
    }
    return filepath.Abs(bin)
}

// get .bashrc/.bash_profile/.bash_login/.profile in bash
func getCompleteBash() (i []completionInstaller) {
    for _, rc := range [...]string{".bashrc", ".bash_profile", ".bash_login", ".profile"} {
        if file := checkFilePath(rc); file != "" {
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
        return ""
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
        return "", err
    }
    defer rf.Close()
    // 创建一个新的,使用"_temp.bck"为后缀的临时文件
    wf, err := os.Create(backup)
    if err != nil {
        return "", err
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
            return "", err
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
            panic(util.GetMessage(util.MSG_WRITE_CONTENT_TO_FILE_ERROR, config.Language))
        }
        prefix = prefix[:0]
    }
    return wf.Name(), nil
}
