// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package devstar

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/util"
    "io"
    "regexp"
    "strconv"
    "strings"
    "time"
)

const (
    templateCmd = "template"
    generateCmd = "generate"
    helpCmd     = "help"
    success     = "success"
    failed      = "error"
    timeout     = 60
    obsRepoType = 1
)

var templateNameReg = regexp.MustCompile("[a-zA-Z0-9_ ]{1,32}")

func ProcessInitializrCommand(initializrCmd []string, write io.Writer) {
    // hc.exe initializr --t spring boot
    cmd, param := getCmd(initializrCmd)
    if isGenerateCmd(cmd) {
        keywords := getParam(param)
        generate(keywords)
    } else if isTemplateCmd(cmd) {
        keywords := getParam(param)
        list, err := listTemplate(keywords)
        if err != nil {
            return
        }
        showDetail(list)
    } else if isHelp(cmd) {
        Help()
    } else {
        util.WritePrint(write, "%s\n", "Input error Please enter the command 'initializr help' for help ")
    }
}

func getCmd(initializrCmd []string) (cmd string, param string) {
    if len(initializrCmd) == 4 {
        cmd = initializrCmd[2]
        params := strings.Split(initializrCmd[3], util.EqualSign)
        if len(params) == 2 {
            param = params[1]
        }
    } else if len(initializrCmd) == 3 {
        cmd = initializrCmd[2]
    }
    return cmd, param
}

func isTemplateCmd(command string) bool {
    return strings.EqualFold(command, "t") || strings.EqualFold(command, templateCmd)
}

func isGenerateCmd(command string) bool {
    return strings.EqualFold(command, "g") || strings.EqualFold(command, generateCmd)
}

func isHelp(command string) bool {
    return strings.EqualFold(command, "h") || strings.EqualFold(command, helpCmd)
}

func getParam(keywords string) string {
    if keywords == util.NullString {
        fmt.Println("Please enter a template name to search for keywords")
        keywords = getInputByScanner()
        if !templateNameReg.MatchString(keywords) {
            fmt.Println("The format is incorrect, please re-enter (only uppercase letters, lowercase letters, numbers, underscores and spaces)")
            keywords = getInputByScanner()
            if !templateNameReg.MatchString(keywords) {
                return ""
            }
        }
    }
    return keywords
}

func showDetail(list *Templates) {
    template := list.Templates[0]
    fmt.Println("Get the following template:")
    for i, s := range list.Templates {
        fmt.Print(util.OneSpaceStr)
        fmt.Println(i, " Name: "+s.Title, " Description: "+s.Description)
    }
    fmt.Println()
    if len(list.Templates) > 1 {
        fmt.Print("Select serial number: ")
        num := getInputByScanner()
        templateNum, err := strconv.Atoi(num)
        if err != nil {
            util.Errorln(err)
            return
        } else if templateNum < 0 {
            util.Errorln("Selected Serial Number should be greater than 0")
            return
        } else if templateNum > len(list.Templates)-1 {
            util.Errorln(fmt.Sprintf("The index is out of range. Length: %v; index: %v", len(list.Templates), templateNum))
            return
        }
        template = list.Templates[templateNum]
    }
    showDetial(template.Id)
}

func generate(keywords string) {
    template, err := displayAndSelectTemplate(keywords)
    if err != nil {
        return
    }

    properties, err := getDetailTemplate(template)
    if err != nil {
        return
    }

    generateTemplate(template, properties)
}

func generateTemplate(template Template, properties map[string]string) {
    param := new(JobParam)
    param.RepoType = obsRepoType
    param.ApplicationName = "app"
    param.TemplateId = template.Id
    param.Properties = properties
    jobId, err := runJob(*param)
    if err != nil {
        return
    }
    var status string
    fmt.Print("Generate from template .")
    var i = 0
    for {
        status = getJobStatus(jobId)
        if status == success || status == failed {
            break
        }
        if i > timeout {
            fmt.Println("Timeout, task ID ：" + jobId)
            break
        }
        fmt.Print(util.Separator)
        time.Sleep(time.Duration(1) * time.Second)
        i++
    }
    fmt.Println()
    if status == failed {
        fmt.Println("failed. Please try again or contact the administrator")
    } else if status == success {
        downloadApp(jobId)
    }
}

func getDetailTemplate(template Template) (map[string]string, error) {
    properties := make(map[string]string)
    t, err := detailTemplate(template.Id)
    if err != nil {
        return properties, err
    }
    if len(t.Properties) != 0 {
        fmt.Println("Please input values for below parameters:")
        fmt.Println()
    }
    for i, s := range t.Properties {
        fmt.Print(i+1, util.OneSpaceStr+s.Label+util.LeftBracket+s.DefaultValue+util.RightBracket)
        if len(s.Options) != 0 {
            fmt.Print("(Only accept: ")
            for _, o := range s.Options {
                fmt.Print(o.Value + util.OneSpaceStr)
            }
            fmt.Print(")")
        }
        fmt.Print(config.Colon)
        if value := getInputByScanner(); value != util.NullString {
            properties[s.Key] = value
        }
    }
    return properties, nil
}

func displayAndSelectTemplate(keywords string) (Template, error) {
    list, err := listTemplate(keywords)
    if err != nil {
        return Template{}, err
    }
    fmt.Println("Get the following template:")
    for i, s := range list.Templates {
        fmt.Print(util.OneSpaceStr)
        fmt.Println(i, " Name: "+s.Title)
    }
    fmt.Println()
    template := list.Templates[0]
    if len(list.Templates) > 1 {
        fmt.Print("Select serial number: ")
        num := getInputByScanner()
        templateNum, err := strconv.Atoi(num)
        if err != nil {
            util.Errorln(err)
            return Template{}, err
        }
        template = list.Templates[templateNum]
        fmt.Println()
    }
    return template, nil
}

func showDetial(id string) {
    t, err := detailTemplate(id)
    if err != nil {
        return
    }
    fmt.Println()
    fmt.Println("parameters:")
    fmt.Println()
    for i, s := range t.Properties {
        fmt.Print(i + 1)
        fmt.Println(util.OneSpaceStr + s.Label + util.LeftBracket + s.DefaultValue + util.RightBracket)
    }
}
