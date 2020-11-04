// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package devstar

type Templates struct {
    Count     int
    Templates []Template
}

type Template struct {
    Id          string
    Title       string
    Description string
    Properties  []Propertie
}

type Option struct {
    Value string
}

type Propertie struct {
    Key          string
    DefaultValue string
    Label        string
    RegTip       string
    Options      []Option
}

type JobParam struct {
    ApplicationName string            `json:"application_name"`
    RepoType        int               `json:"repo_type"`
    TemplateId      string            `json:"template_id"`
    Properties      map[string]string `json:"properties"`
}

type JobResult struct {
    JobId string `json:"job_id"`
}

type Job struct {
    JobResult string `json:"job_result"`
}
