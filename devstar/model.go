// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package devstar

type Templates struct {
	Count int
	Templates []Template
}

type Template struct {
	Id string
	Title string
	Description string
	Properties []Propertie
}

type Option struct {
	Value string
}

type Propertie struct {
	Key string
	DefaultValue string
	Label string
	RegTip string
	Options []Option
}

type JobParam struct {
	Application_name string `json:"application_name"`
	Repo_type int `json:"repo_type"`
	Template_id string `json:"template_id"`
	Properties map[string]string `json:"properties"`
}

type JobResult struct {
	Job_id string
}

type Job struct {
	Job_result string
}
