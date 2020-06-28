package devstar

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
	"time"
)

var templateNameReg = regexp.MustCompile("[a-zA-Z0-1_ ]{1,32}")

func IsDevStarInitializr(command string) bool {
	return command == "initializr"
}

func ProcessInitializrCommand(initializrCmd []string)  {
	// hc.exe initializr --t spring boot
	cmd, param := getCmd(initializrCmd)
	if isGenerateCmd(cmd) {
		keywords := getParam(param)
		generate(keywords)
	} else if isTepmlateCmd(cmd) {
		keywords := getParam(param)
		list :=listTemplate(keywords)
		showDetail(list)
	} else if isHelp(cmd) {
		Help()
	} else {
		fmt.Println("Input error Please enter the command --h --help for help ")
	}
}

func getCmd(initializrCmd []string) (cmd string, param string) {
	if len(initializrCmd) > 3 {
		cmd = initializrCmd[2]
		for i, s := range initializrCmd {
			if i < 3 {
				continue
			}
			param = param + " " + s
		}
	} else if len(initializrCmd) == 3{
		cmd = initializrCmd[2]
	} else {
		fmt.Println("Please enter the command: ")
		line := getInputByScanner()
		fields := strings.Fields(line)
		cmd = fields[0]
		for i, s := range fields {
			if i < 3 {
				continue
			}
			param = param + " " + s
		}
	}
	return cmd, param
}

func isTepmlateCmd(command string) bool {
   return strings.EqualFold(command, "t") || strings.EqualFold(command, "template")
}

func isGenerateCmd(command string) bool {
	return strings.EqualFold(command, "g") || strings.EqualFold(command, "generate")
}

func isHelp(command string) bool {
	return strings.EqualFold(command, "h") || strings.EqualFold(command, "help")
}

func getParam(keywords string) string {
	if keywords == ""{
		fmt.Println("Please enter a template name to search for keywords")
		keywords = getInputByScanner()
		if !templateNameReg.MatchString(keywords){
			fmt.Println("The format is incorrect, please re-enter (only uppercase letters, lowercase letters, numbers, underscores and spaces)")
			keywords = getInputByScanner()
			if !templateNameReg.MatchString(keywords){
				return "";
			}
		}
	}
	return keywords;
}


func showDetail(list *Templates) {
	template := list.Templates[0]
	fmt.Println("Get the following template:")
	for i, s := range list.Templates {
		fmt.Print(" ")
		fmt.Println(i, " Name: " + s.Title, " Description: " + s.Description)
	}
	fmt.Println()
	if len(list.Templates) > 1 {
		fmt.Print("Select serial number: ")
		num := getInputByScanner()
		templateNum, err := strconv.Atoi(num)
		if err != nil {
			panic(err)
		}
		template = list.Templates[templateNum]
	}
	showDetial(template.Id)
}



func generate(keywords string) {
	list := listTemplate(keywords)
	fmt.Println("Get the following template:")
	for i, s := range list.Templates {
		fmt.Print(" ")
		fmt.Println(i, " Name: " + s.Title)
	}
	fmt.Println()
	template := list.Templates[0]
	if len(list.Templates) > 1 {
		fmt.Print("Select serial number: ")
		num := getInputByScanner()
		templateNum, err := strconv.Atoi(num)
		if err != nil {
			panic(err)
		}
		template = list.Templates[templateNum]
		fmt.Println()
	}


	param := new (JobParam)
	// 先声明map
	properties := make(map[string]string)
	t := detialTemplate(template.Id)
	if len(t.Properties) != 0{
		fmt.Println("Please input values for below parameters:")
		fmt.Println()
	}
	for i, s := range t.Properties {
		fmt.Print(i+1," " + s.Label + "[" + s.DefaultValue +"]")
		if len(s.Options) != 0{
			fmt.Print("（Only accept: ")
			for _, o := range s.Options {
				fmt.Print(o.Value + " ")
			}
			fmt.Print(")")
		}
		fmt.Print(":")
		value := getInputByScanner()
		if(value != ""){
			properties[s.Key] = value
		}
	}
	param.Repo_type = 1
	param.Application_name = "app"
	param.Template_id = template.Id
	param.Properties = properties

	jobId := runJob(*param)

	var status string
	fmt.Print("Generate from template .")
	var i = 0
	for {
		status = getJobStatus(jobId)
		if status == "success" || status == "error" {
			break;
		}
		if i > 60 {
			fmt.Println("Timeout, task ID ："+ jobId)
			break;
		}
		fmt.Print(".")
		time.Sleep(time.Duration(1)*time.Second)
		i++
	}

	println()
	if status == "error" {
		fmt.Println("failed Retrying...")
		regenerate(*param)
	}
	if status == "success"{
		downloadApp(jobId)
	}
	os.Exit(0)
}

func regenerate(param JobParam)  {
	jobId := runJob(param)

	var status string
	fmt.Print("Generate from template .")
	var i= 0
	for {
		status = getJobStatus(jobId)
		if status == "success" || status == "error" {
			break;
		}
		if i > 60 {
			fmt.Println("Timeout, task ID ："+ jobId)
			break;
		}
		fmt.Print(".")
		time.Sleep(time.Duration(1)*time.Second)
		i++
	}

	println()
	if status == "error" {
		println("failed. Please try again or contact the administrator")
	}
	if status == "success"{
		downloadApp(jobId)
	}
	os.Exit(0)
}

func showDetial(id string)  {
	t := detialTemplate(id)
	fmt.Println()
	fmt.Println("parameters:")
	fmt.Println()
	for i, s := range t.Properties {
		fmt.Print(i+1)
		fmt.Println(" " + s.Label + "[" + s.DefaultValue +"]")
	}
}