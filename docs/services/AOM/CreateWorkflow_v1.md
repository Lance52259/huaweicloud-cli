# CreateWorkflow

该接口用于创建工作流（任务），返回工作流详情。任务类型取决于模板名称和'input'参数。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/workflow`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --input.{*}
    required    object    body    任务执行时需要的参数列表。
  --name
    required    string    body    工作流名称，需要满足中文、英文大小写、数字、中划线和下划线{1,64}。
  --task_type
    required    string    body    任务类型。package,script,job,cloud,standard,customize
  --template_id
    required    string    body    模板id。
  --type
    required    string    body    工作流类型，可以为cron、manual
  --description
    optional    string    body    工作流描述信息。
  --job_id
    optional    string    body    作业id。
  --job_name
    optional    string    body    作业名称。
  --quote.[N]
    optional    array<string>    body    引用，参数引用。
  --service_name
    optional    string    body    服务名称。
  --service_scenario
    optional    string    body    服务场景分类。
  --tags
    optional    object    body    标签键和值列表，标签键值对数量范围是0至20。
  --template_name
    optional    string    body    模板名称，示例：CMS::ECS::BulkyRunScript  CMS::ECS::BulkyStartECSInstances CMS::ECS::BulkyCleanDisks
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM CreateWorkflow/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM CreateWorkflow/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "description": "this is s workFlow",
    "input": {
      "{*}": "value"
    },
    "job_id": "string",
    "job_name": "string",
    "name": "workflowTest",
    "quote": [
      {}
    ],
    "service_name": "string",
    "service_scenario": "string",
    "tags": "testCMS=testCMS",
    "task_type": "package,script,job,cloud,standard,customize",
    "template_id": "string",
    "template_name": "CMS::ECS::BulkyRunScript",
    "type": "cron,manual"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM CreateWorkflow/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    工作流id，唯一标识，根据project_id和workflow_name生成。
  name
    string    工作流名称。
  type
    string    工作流类型，可以为cron、manual
  description
    string    工作流描述信息。
  tags.{*}
    string    标签键和值列表，标签键值对数量范围是0至20。
  create_time
    integer    工作流创建时间，为utc时间毫秒数。
  create_by
    string    工作流创人，从接口调用传入的token中获取。
  update_time
    integer    工作流更新时间，为utc时间毫秒数。
  update_by
    string    工作流更新人，从接口调用传入的token中获取。
  template_name
    string    模板名称。
  template_id
    string    模板id
  input.{*}
    object    任务执行时需要的参数列表。
  last_execution_id
    string    最近一次执行id，也是工作流id
  status
    string    任务状态，包含success，fail,executing
  citation_urns.[N]
    array<string>    工作流的引用。
  last_execution_end_time
    integer    最近一次执行结束时间，为utc时间毫秒数
  last_execution_start_time
    integer    最近一次执行开始时间，为utc时间毫秒数
  quote.[N]
    array<string>    引用，参数引用
  job_name
    string    作业名称
  job_id
    string    作业id
  service_scenario
    string    服务场景分类
  service_name
    string    服务名称
  task_type
    string    任务类型
  project_id
    string    functiongraph返回的PROJECT_ID
  workflow_id
    string    functiongraph返回的WORKFLOW_ID
  task_status
    string    任务状态
  nodes.[N].parent_node
    string    父亲节点的名称。
  nodes.[N].category
    string    节点类型。
  nodes.[N].description
    string    节点描述。
  nodes.[N].id
    string    节点id
  nodes.[N].ignore_error
    boolean    是否忽略错误
  nodes.[N].metadata.type
    string    节点类型。
  nodes.[N].metadata.configuration.{*}
    object    配置信息。
  nodes.[N].name
    string    节点名称,比如是Node。
  nodes.[N].task_name
    string    任务名称，节点上任务的名称。
  edit_time
    integer    编辑时间
  execution_action_rules.[N]
    array<string>    执行动作细粒度权限
  execution_permission.[N]
    array<string>    云服务权限
  global_parameters.[N]
    array<string>    全局参数
  is_delete
    boolean    逻辑删除
  steps.[N].id
    string    步骤id。
  steps.[N].name
    string    步骤名称。
  steps.[N].type
    string    步骤类型。
  steps.[N].input.{*}
    string    步骤参数。
  steps.[N].ignore_error
    boolean    是否自动忽略错误。
  steps.[N].description
    string    步骤说明。
  output
    string    任务输出
  trigger_id
    string    触发器id
  trigger_status
    string    触发器状态
  approve_id
    string    审批id
  template_i18n.en-us.{*}
    string    英文描述
  template_i18n.zh-cn.{*}
    string    中文描述
  enterprise_project_id
    string    任务所属的企业项目
  last_execute_by
    string    任务最后一次执行人
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "citation_urns": [],
  "create_by": "xxxx",
  "create_time": 1670328762884,
  "description": "",
  "edit_time": 0,
  "enterprise_project_id": "0",
  "execution_action_rules": [
    "ecs:cloudServers:start",
    "ecs:cloudServers:list"
  ],
  "execution_permission": [
    "CMS FullAccess",
    "ECS FullAccess",
    "AOM FullAccess"
  ],
  "id": "c15a19ce-110b-4822-862a-a29677dbed6c",
  "input": {
    "approve": {
      "group": "approve",
      "need_approve": "false"
    },
    "get_instances": {
      "frontend_info": "{\"cmdbApplicationId\":\"xxxxx627611xxxd\"}",
      "group": "ecs_instance",
      "selectedData": "",
      "type": "cmdb_dynamic_node"
    },
    "project_id": "2axxxxa54xxx73bxxxbfxxcf",
    "rate_control": {
      "group": "rate_control",
      "max": "1",
      "timeDelay": "10"
    },
    "region_id": "cn-north-7"
  },
  "is_delete": false,
  "last_execute_by": "xxx",
  "last_execution_end_time": 1670328823670,
  "last_execution_id": "adxxxxb-4894-4xxc-80xx-7xxx3de24b",
  "last_execution_start_time": 1670328772402,
  "name": "快速任务执行xxxx0123xx9",
  "nodes": [
    {
      "category": "service",
      "description": "Start the ECS instances",
      "id": "start-ecs-instances",
      "ignore_error": true,
      "metadata": {
        "configuration": {
          "dataInputPath": "",
          "dataOutputPath": "",
          "dataResultsPath": "",
          "func_app": "CMS",
          "func_urn": "urn:fss:cn-north-7:xxxxxec14exxxx79b44xxxx57:function:CMS:CMS_DEFAULT_JAVA_FUN_NAME",
          "func_version": "latest",
          "parameters": [
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.project_id",
              "showFormat": false,
              "value": "2a47xxxx487f837xxxxxfc1cf"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.region_id",
              "showFormat": false,
              "value": "cn-north-7"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.selectedData",
              "showFormat": false,
              "value": ""
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.frontend_info",
              "showFormat": false,
              "value": "{\"cmdbApplicationId\":\"xxxxxxx96627xxxxxa3cd\"}"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.type",
              "showFormat": false,
              "value": "cmdb_dynamic_node"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.group",
              "showFormat": false,
              "value": "ecs_instance"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.max",
              "showFormat": false,
              "value": "1"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.timeDelay",
              "showFormat": false,
              "value": "10"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.group",
              "showFormat": false,
              "value": "rate_control"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.executionId",
              "showFormat": false,
              "value": "$.executionId"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.workflowId",
              "showFormat": false,
              "value": "xxxx9ce-xxxx-4822-xxxx-a296xxxxxc"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.cmsTaskName2Distribute",
              "showFormat": false,
              "value": "CMS::ECS::StartECS"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.cmsAccessPodLb",
              "showFormat": false,
              "value": "0.0.0.0"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.workflowType",
              "showFormat": false,
              "value": "manual"
            },
            {
              "default": "",
              "format": "",
              "isEditor": false,
              "key": "properties.nodeId",
              "showFormat": false,
              "value": "start-ecs-instances"
            }
          ],
          "validator": true
        },
        "type": "operation"
      },
      "name": "startECSInstance",
      "task_name": "CMS::ECS::StartECS"
    }
  ],
  "project_id": "2axxxx5487f83xxxx891xxx1cf",
  "quote": [],
  "status": "success",
  "steps": [],
  "tags": {},
  "task_type": "cloud",
  "template_i18n": {
    "en-us": {
      "description": "Starting a HUAWEI CLOUD ECS Instance",
      "name": "Starting an ECS Instance"
    },
    "zh-cn": {
      "description": "启动华为云ECS实例",
      "name": "启动ECS实例"
    }
  },
  "template_id": "CMS::ECS::BulkyStartECSInstances",
  "template_name": "CMS::ECS::BulkyStartECSInstances",
  "type": "manual",
  "update_time": 1670328823794
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31001302",
  "error_msg": "Invalid input parameter.",
  "http_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009003",
  "error_msg": "auth failed.",
  "http_code": 401
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.31001305",
  "error_msg": "workflow internal server error.",
  "http_code": 500
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
