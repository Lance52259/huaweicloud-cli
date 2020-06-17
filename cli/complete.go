package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "os"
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
        _ = util.RecordCommand(os.Args, "failed")
        fmt.Println(util.GetMessage1(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        _ = util.RecordCommand(os.Args, "failed")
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
    _ = util.RecordCommand(os.Args, "success")
    fmt.Println(util.GetMessage(util.MSG_SET_COMMAND_AUTO_COMPLETE_SUCCESS, config.Language))
}

// disable command auto-Complete
func closeAutoComplete(singleCmd []string) {
    s := Hcloud
    bin, err := getCliPath()
    if err != nil {
        _ = util.RecordCommand(os.Args, "failed")
        fmt.Println(util.GetMessage1(util.MSG_GET_BINARY_PATH_ERROR, config.Language, s))
        return
    }
    installers := getCompleteBash()
    if len(installers) <= 0 {
        _ = util.RecordCommand(os.Args, "failed")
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
    _ = util.RecordCommand(os.Args, "success")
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
