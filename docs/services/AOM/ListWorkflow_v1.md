# ListWorkflow

该接口可返回已经创建的任务列表，可按任务名称，任务状态，任务类型，执行人，更新时间为查询条件分页查询任务。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/workflow-list`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --sort_field
    required    string    body    排序字段，取值["create_time"，"last_execution_start_time"，"update_time"]。
  --sort_type
    required    string    body    排序类型，取值["ASC"，"DESC"]。
  --create_by
    optional    string    body    工作流创建人。
  --enterprise_project_id
    optional    string    body    企业项目id。
  --page
    optional    integer    body    查询当前的页数，默认值为0。
  --search
    optional    string    body    搜索内容，可以针对工作流名称和描述内容进行搜索。
  --search_time_end
    optional    integer    body    时间范围查询的结束时间。
  --search_time_start
    optional    integer    body    时间范围查询的开始时间。
  --size
    optional    integer    body    查询当前页的大小，默认值为10。
  --status
    optional    string    body    任务的状态 ["success","fail","executing","cancel","waitExecute","waitApproval","approvalFailed","pausing","canceling"]
  --tags.{*}
    optional    string    body    工作流标签，最多支持10个。
  --type
    optional    string    body    工作流分类，可以取值["cron","event","manual"]。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AOM ListWorkflow/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListWorkflow/v1 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "create_by": "kafatest",
    "enterprise_project_id": "xxxxxxxxxxxxxxx",
    "page": 1,
    "search": "searchTest",
    "search_time_end": 0,
    "search_time_start": 0,
    "size": 100,
    "sort_field": "create_time,last_execution_start_time,update_time",
    "sort_type": "DESC,ASC",
    "status": "string",
    "tags": {
      "{*}": "value"
    },
    "type": "cron,event,manual"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AOM ListWorkflow/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  elements.[N].id
    string    工作流id，唯一标识，根据project_id和workflow_name生成。
  elements.[N].name
    string    工作流名称。
  elements.[N].type
    string    工作流类型，可以为cron、manual
  elements.[N].description
    string    工作流描述信息。
  elements.[N].tags.{*}
    string    标签键和值列表，标签键值对数量范围是0至20。
  elements.[N].create_time
    integer    工作流创建时间，为utc时间毫秒数。
  elements.[N].create_by
    string    工作流创人，从接口调用传入的token中获取。
  elements.[N].update_time
    integer    工作流更新时间，为utc时间毫秒数。
  elements.[N].update_by
    string    工作流更新人，从接口调用传入的token中获取。
  elements.[N].template_name
    string    模板名称。
  elements.[N].template_id
    string    模板id
  elements.[N].input.{*}
    object    任务执行时需要的参数列表。
  elements.[N].last_execution_id
    string    最近一次执行id，也是工作流id
  elements.[N].status
    string    任务状态，包含success，fail,executing
  elements.[N].citation_urns.[N]
    array<string>    工作流的引用。
  elements.[N].last_execution_end_time
    integer    最近一次执行结束时间，为utc时间毫秒数
  elements.[N].last_execution_start_time
    integer    最近一次执行开始时间，为utc时间毫秒数
  elements.[N].quote.[N]
    array<string>    引用，参数引用
  elements.[N].job_name
    string    作业名称
  elements.[N].job_id
    string    作业id
  elements.[N].service_scenario
    string    服务场景分类
  elements.[N].service_name
    string    服务名称
  elements.[N].task_type
    string    任务类型
  elements.[N].project_id
    string    functiongraph返回的PROJECT_ID
  elements.[N].workflow_id
    string    functiongraph返回的WORKFLOW_ID
  elements.[N].task_status
    string    任务状态
  elements.[N].nodes.[N].parent_node
    string    父亲节点的名称。
  elements.[N].nodes.[N].category
    string    节点类型。
  elements.[N].nodes.[N].description
    string    节点描述。
  elements.[N].nodes.[N].id
    string    节点id
  elements.[N].nodes.[N].ignore_error
    boolean    是否忽略错误
  elements.[N].nodes.[N].metadata.type
    string    节点类型。
  elements.[N].nodes.[N].metadata.configuration.{*}
    object    配置信息。
  elements.[N].nodes.[N].name
    string    节点名称,比如是Node。
  elements.[N].nodes.[N].task_name
    string    任务名称，节点上任务的名称。
  elements.[N].edit_time
    integer    编辑时间
  elements.[N].execution_action_rules.[N]
    array<string>    执行动作细粒度权限
  elements.[N].execution_permission.[N]
    array<string>    云服务权限
  elements.[N].global_parameters.[N]
    array<string>    全局参数
  elements.[N].is_delete
    boolean    逻辑删除
  elements.[N].steps.[N].id
    string    步骤id。
  elements.[N].steps.[N].name
    string    步骤名称。
  elements.[N].steps.[N].type
    string    步骤类型。
  elements.[N].steps.[N].input.{*}
    string    步骤参数。
  elements.[N].steps.[N].ignore_error
    boolean    是否自动忽略错误。
  elements.[N].steps.[N].description
    string    步骤说明。
  elements.[N].output
    string    任务输出
  elements.[N].trigger_id
    string    触发器id
  elements.[N].trigger_status
    string    触发器状态
  elements.[N].approve_id
    string    审批id
  elements.[N].template_i18n.en-us.{*}
    string    英文描述
  elements.[N].template_i18n.zh-cn.{*}
    string    中文描述
  elements.[N].enterprise_project_id
    string    任务所属的企业项目
  elements.[N].last_execute_by
    string    任务最后一次执行人
  total_elements
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elements": [
    {
      "citation_urns": [],
      "create_by": "xxxx",
      "create_time": 16000000000,
      "description": "",
      "edit_time": 0,
      "enterprise_project_id": "0",
      "execution_action_rules": [
        "xxxxxxx",
        "xxxxxxx"
      ],
      "execution_permission": [
        "xxxxxxx",
        "xxxxxx"
      ],
      "id": "xxxxxx",
      "input": {
        "approve": {
          "group": "approve",
          "need_approve": "false"
        },
        "get_instances": {
          "ecs_id_list": "[xxxxxxx]",
          "frontend_info": "{xxxxxx}",
          "group": "ecs_instance",
          "type": "cmdb_manual"
        },
        "package": {
          "cmd_user": "xxxxx",
          "group": "package",
          "install_file_dir": "xxxxx",
          "install_script": "xxxx",
          "operate_type": "install",
          "package_basic_id": "xxxxxx",
          "package_name": "xxxxx",
          "package_version_id": "xxxxxx",
          "plat_form": "Linux",
          "pre_install_script": "",
          "software_list": "[xxxxxxx]",
          "time_out": "7200",
          "un_install_script": "",
          "version_number": "1"
        },
        "project_id": "xxxxxxx",
        "rate_control": {
          "group": "rate_control",
          "max": "0",
          "timeDelay": "0"
        },
        "region_id": "cn-north-7"
      },
      "is_delete": false,
      "last_execute_by": "xxxxxx",
      "last_execution_end_time": 1600000000,
      "last_execution_id": "xxxxxx",
      "last_execution_start_time": 1600000000,
      "name": "xxxxxx",
      "nodes": [
        {
          "category": "service",
          "description": "download obs plug and install plug",
          "id": "xxxxxx",
          "ignore_error": true,
          "metadata": {
            "configuration": {
              "dataInputPath": "",
              "dataOutputPath": "",
              "dataResultsPath": "",
              "func_app": "CMS",
              "func_urn": "xxxxxxx",
              "func_version": "latest",
              "parameters": [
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
                  "key": "properties.software_list",
                  "showFormat": false,
                  "value": "[xxxxxx]"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.pre_install_script",
                  "showFormat": false,
                  "value": ""
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.operate_type",
                  "showFormat": false,
                  "value": "install"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.un_install_script",
                  "showFormat": false,
                  "value": ""
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.version_number",
                  "showFormat": false,
                  "value": "1"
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
                  "key": "properties.install_script",
                  "showFormat": false,
                  "value": "xxxx"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.package_version_id",
                  "showFormat": false,
                  "value": "xxxxxx"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.package_basic_id",
                  "showFormat": false,
                  "value": "xxxxxx"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.package_name",
                  "showFormat": false,
                  "value": "xxxxx"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.install_file_dir",
                  "showFormat": false,
                  "value": "xxxx"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.plat_form",
                  "showFormat": false,
                  "value": "Linux"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.group",
                  "showFormat": false,
                  "value": "package"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.project_id",
                  "showFormat": false,
                  "value": "xxxxxx"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.region_id",
                  "showFormat": false,
                  "value": "cn-north-4"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.frontend_info",
                  "showFormat": false,
                  "value": "{xxxxxx}"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.ecs_id_list",
                  "showFormat": false,
                  "value": "[xxxxxx]"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.type",
                  "showFormat": false,
                  "value": "cmdb_manual"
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
                  "value": "xxxxxxx"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.cmsTaskName2Distribute",
                  "showFormat": false,
                  "value": "CMS::ECS::Package"
                },
                {
                  "default": "",
                  "format": "",
                  "isEditor": false,
                  "key": "properties.cmsAccessPodLb",
                  "showFormat": false,
                  "value": "xxxxxx"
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
                  "value": "package-manipulation"
                }
              ],
              "validator": true
            },
            "type": "operation"
          },
          "name": "package",
          "task_name": "CMS::ECS::Package"
        }
      ],
      "project_id": "xxxxxx",
      "quote": [],
      "status": "fail",
      "steps": [],
      "tags": {},
      "task_type": "package",
      "template_i18n": {
        "en-us": {
          "description": "download install plug or uninstall plug",
          "name": "Package"
        },
        "zh-cn": {
          "description": " ",
          "name": "文件管理"
        }
      },
      "template_id": "CMS::ECS::Package",
      "template_name": "CMS::ECS::Package",
      "type": "manual",
      "update_time": 1600000000
    }
  ],
  "total_elements": 1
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
