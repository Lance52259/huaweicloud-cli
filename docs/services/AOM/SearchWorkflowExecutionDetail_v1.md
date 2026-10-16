# SearchWorkflowExecutionDetail

该接口可获取任务的执行详情，可指定工作流ID和执行ID去查询对应的任务，返回任务执行详情。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cms/workflow/{{workflow_id}}/executions/{{execution_id}}/status`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --execution_id
    required    string    path    工作流执行ID。
  --workflow_id
    required    string    path    工作流ID，唯一标识，根据project_id和workflow_name生成。
```

## 请求示例

```bash
hcloud AOM SearchWorkflowExecutionDetail/v1 --cli-profile=profileName --project_id=value --execution_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  workflow_id
    string    流程定义ID。
  execution_id
    string    流程执行实例ID。
  status
    string    流程实例执行状态。
  begin_time
    integer    流程实例创建时间，格式：UTC时间戳
  end_time
    integer    流程实例结束时间，格式：UTC时间戳
  last_update_time
    integer    流程实例上次更新时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间。
  execution_result_list.[N].node_id
    string    流程节点ID。
  execution_result_list.[N].begin_time
    integer    节点开始执行时间。
  execution_result_list.[N].end_time
    integer    节点执行结束时间。
  execution_result_list.[N].function_execution_id
    string    FunctionGraph的执行id。
  execution_result_list.[N].output
    object    节点输出。
  execution_result_list.[N].status
    string    节点状态。
  approve_user_name_list.[N]
    array<string>    审批用户列表
  project_id
    string    租户从IAM申请到的projectid，一般为32位字符串。
  workflow_edit_time
    integer    执行workflow的更新时间
  last_record_id_with_snapshot
    string    执行快照
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approve_user_name_list": [],
  "begin_time": 1670311148207,
  "end_time": 1670311151857,
  "execution_id": "xxxxx",
  "execution_result_list": [
    {
      "begin_time": 1670311148207,
      "end_time": 1670311151857,
      "function_execution_id": "xxxxx",
      "node_id": "run-script",
      "output": {
        "fail": [
          {
            "agent_state": "ONLINE",
            "availability_zone": "cn-north-7b",
            "charging_mode": "0",
            "code": "0",
            "current_project": true,
            "enterprise_project_id": "0",
            "error_msg": "",
            "execute_time": "130",
            "exit_code": "1",
            "fixed_ip_list": [
              "192.0.0.0"
            ],
            "floating_ip_List": [
              "192.0.0.0"
            ],
            "id": "xxxxxxxx",
            "instance_status": "ACTIVE",
            "ip": "192.0.0.0",
            "log": "/usr/local/uniagentd/tmp/tmp_1670311150998271_de7b35a0-dc43-45e0-a712-d6b26844be1c: \u003e-\n  line 1: cd: /xxx/xxx: Not a directory\n",
            "name": "xxxx",
            "os_type": "Linux",
            "start_time": "1670311150773",
            "tags": [],
            "vpc_id": "xxxxxx"
          }
        ],
        "in_execution": [],
        "not_performed": [],
        "success": []
      },
      "status": "success"
    }
  ],
  "last_record_id_with_snapshot": "xxxxxxx",
  "project_id": "xxxxxx",
  "status": "fail",
  "workflow_edit_time": 1670311089444,
  "workflow_id": "xxxxxx",
  "workflow_snapshot": {
    "citation_urns": [],
    "create_by": "xxxxxx",
    "create_time": 1670310945971,
    "description": "",
    "edit_time": 1670311089444,
    "enterprise_project_id": "0",
    "execution_action_rules": [
      "ecs:cloudServers:list",
      "ecs:cloudServers:vnc"
    ],
    "execution_permission": [
      "CMS FullAccess",
      "ECS FullAccess",
      "AOM FullAccess"
    ],
    "id": "xxxxxxx",
    "input": {
      "approve": {
        "group": "approve",
        "need_approve": "false"
      },
      "get_instances": {
        "ecs_id_list": "[\"xxxxx\"]",
        "group": "ecs_instance",
        "type": "manual"
      },
      "notice": {
        "group": "notice"
      },
      "project_id": "xxxxxxx",
      "rate_control": {
        "group": "rate_control",
        "max": "0",
        "timeDelay": "0"
      },
      "region_id": "cn-north-7",
      "script_param": {
        "cmd_user": "root",
        "group": "script",
        "name": "xxxx",
        "scriptSelected": "null",
        "script_content": "xxxx",
        "script_id": "xxxxx",
        "script_type": "SHELL",
        "script_version_id": "xxxxxx",
        "sensitive_param": false,
        "sourceId": "script",
        "time_out": "7200",
        "version_number": "1.0"
      },
      "trigger": {
        "group": "trigger",
        "period": "[\"7\"]",
        "policy": "periodic",
        "scheduled_time": "15:19:03",
        "time_zone": "Asia/Shanghai"
      }
    },
    "is_delete": false,
    "last_execution_end_time": 0,
    "last_execution_id": "xxxxxx",
    "last_execution_start_time": 1670311148207,
    "name": "xxxxxx",
    "nodes": [
      {
        "category": "service",
        "description": "Run script on ECS",
        "id": "run-script",
        "ignore_error": true,
        "metadata": {
          "configuration": {
            "dataInputPath": "",
            "dataOutputPath": "",
            "dataResultsPath": "",
            "func_app": "CMS",
            "func_urn": "xxxxxx",
            "func_version": "latest",
            "parameters": [
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.project_id",
                "showFormat": false,
                "value": "xxxxxxx"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.sourceId",
                "showFormat": false,
                "value": "script"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.cmd_user",
                "showFormat": false,
                "value": "root"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.sensitive_param",
                "showFormat": false,
                "value": "false"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.script_content",
                "showFormat": false,
                "value": "xxxx"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.version_number",
                "showFormat": false,
                "value": "1.0"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.script_id",
                "showFormat": false,
                "value": "xxxxxx"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.script_version_id",
                "showFormat": false,
                "value": "xxxxx"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.time_out",
                "showFormat": false,
                "value": "7200"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.name",
                "showFormat": false,
                "value": "zzy"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.script_type",
                "showFormat": false,
                "value": "SHELL"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.scriptSelected",
                "showFormat": false,
                "value": "null"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.group",
                "showFormat": false,
                "value": "script"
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
                "key": "properties.ecs_id_list",
                "showFormat": false,
                "value": "[\"xxxxxx\"]"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.type",
                "showFormat": false,
                "value": "manual"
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
                "value": "0"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.timeDelay",
                "showFormat": false,
                "value": "0"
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
                "value": "xxxxx"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.cmsTaskName2Distribute",
                "showFormat": false,
                "value": "CMS::ECS::runScript"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.cmsAccessPodLb",
                "showFormat": false,
                "value": "xxxxx"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.workflowType",
                "showFormat": false,
                "value": "cron"
              },
              {
                "default": "",
                "format": "",
                "isEditor": false,
                "key": "properties.nodeId",
                "showFormat": false,
                "value": "run-script"
              }
            ],
            "validator": true
          },
          "type": "operation"
        },
        "name": "runScript",
        "task_name": "CMS::ECS::runScript"
      }
    ],
    "project_id": "xxxx",
    "quote": [],
    "status": "executing",
    "steps": [],
    "tags": {},
    "task_type": "script",
    "template_i18n": {
      "en-us": {
        "description": "Running Scripts for Instances in Batches",
        "name": "Script Management"
      },
      "zh-cn": {
        "description": "对实例批量执行脚本",
        "name": "脚本管理"
      }
    },
    "template_id": "CMS::ECS::BulkyRunScript",
    "template_name": "CMS::ECS::BulkyRunScript",
    "trigger_id": "xxx",
    "trigger_status": "active",
    "type": "cron",
    "update_by": "cx",
    "update_time": 1670311149466
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31001403",
  "error_message": "param error.",
  "htp_code": "400"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009004",
  "error_message": "auth failed.",
  "http_code": "401"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AOM.31001405",
  "error_message": "internal server error.",
  "http_code": "500"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
