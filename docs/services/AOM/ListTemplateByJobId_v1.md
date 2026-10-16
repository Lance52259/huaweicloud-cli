# ListTemplateByJobId

该接口可根据作业ID查询执行方案，分页返回执行方案列表。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cms/template-list/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --job_id
    required    string    path    作业id。
  --order_by_column
    required    string    body    需要排序的字段(默认为更新时间),支持字段有name，create_time，update_time。
  --name
    optional    string    body    方案名称
  --page_num
    optional    integer    body    page_num为正整数
  --page_size
    optional    integer    body    每页显示的条数
  --sort_order
    optional    string    body    排序规则(默认降序) 传入升序或降序，升序：ASC，降序：DESC。
```

## 请求示例

1. 执行 `hcloud AOM ListTemplateByJobId/v1 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AOM ListTemplateByJobId/v1 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "name": "value",
    "order_by_column": "value",
    "page_num": 1,
    "page_size": 1,
    "sort_order": "value"
  },
  "path": {
    "job_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud AOM ListTemplateByJobId/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_elements
    integer    总数
  elements.[N].approve_info.topic_selected
    string    审批人主题选择。
  elements.[N].approve_info.need_approve
    boolean    是否审核,默认是不审核，true，false。
  elements.[N].approve_info.smn_urn_list
    string    审批主题urn集合。
  elements.[N].create_by
    string    模板创建人，从接口调用传入的token中获取。
  elements.[N].create_time
    integer    模板创建时间，为utc时间毫秒数。
  elements.[N].enterprise_project_id
    string    企业项目id
  elements.[N].id
    string    模板id，唯一标识，根据project_id和template_name生成。
  elements.[N].is_collect
    boolean    模板是否收藏，不允许更新模板时修改，更改收藏状态调用单独的更新模板收藏状态接口
  elements.[N].is_publish
    boolean    是否发布成服务
  elements.[N].job_id
    string    作业id
  elements.[N].job_version
    integer    作业版本
  elements.[N].name
    string    模板名称
  elements.[N].need_synchronize
    boolean    是否需要同步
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
  elements.[N].parameters.[N]
    array<string>    全局参数
  elements.[N].project_id
    string    项目id
  elements.[N].quote.[N]
    array<string>    引用参数
  elements.[N].rate_control.have_rate_control
    boolean    是否分批发布，默认值是false。
  elements.[N].rate_control.time_delay
    integer    每批间隔。
  elements.[N].rate_control.max
    integer    每批支持的最大实例数。
  elements.[N].share_type
    string    默认模板为public，自定义模板为private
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
  elements.[N].update_by
    string    模板更新人，从接口调用传入的token中获取。
  elements.[N].update_time
    integer    模板更新时间，为utc时间毫秒数。
  elements.[N].version
    string    模板版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "elements": [
    {
      "approve_info": {
        "need_approve": false
      },
      "create_by": "xxxxx",
      "create_time": 1600073877378,
      "enterprise_project_id": "0",
      "id": "xxxxxx",
      "is_collect": false,
      "is_publish": false,
      "job_id": "xxxxx",
      "job_version": 1,
      "name": "t1",
      "need_synchronize": false,
      "nodes": [
        {
          "category": "service",
          "description": "",
          "id": "xxxxx",
          "ignore_error": false,
          "metadata": {
            "configuration": {
              "parameters": {
                "get_instances": "{xxxxx}",
                "project_id": "{{project_id}}",
                "region_id": "{{region_id}}",
                "script_param": "{xxxx}"
              }
            },
            "type": "operation"
          },
          "name": "1",
          "task_name": "CMS::ECS::runScript"
        },
        {
          "category": "service",
          "description": "",
          "id": "xxxxx",
          "ignore_error": false,
          "metadata": {
            "configuration": {
              "parameters": {
                "get_instances": "{xxxxx}",
                "package": "{xxxxxx}",
                "project_id": "{{project_id}}",
                "region_id": "{{region_id}}"
              }
            },
            "type": "operation"
          },
          "name": "xxx",
          "task_name": "CMS::ECS::Package"
        }
      ],
      "parameters": [],
      "project_id": "xxxxx",
      "quote": [],
      "rate_control": {
        "have_rate_control": false,
        "max": 0,
        "time_delay": 0
      },
      "share_type": "private",
      "steps": [
        {
          "description": "",
          "id": "xxxxx",
          "ignore_error": false,
          "input": {
            "get_instances": "{xxxxx}",
            "script_param": "{xxxxx}"
          },
          "name": "xxxx",
          "type": "script"
        },
        {
          "description": "",
          "id": "xxxxx",
          "ignore_error": false,
          "input": {
            "get_instances": "{xxxxx}",
            "package": "{xxxxx}"
          },
          "name": "2",
          "type": "package"
        }
      ],
      "update_by": "xxxxx",
      "update_time": 1600073877378,
      "version": "v1"
    }
  ],
  "total_elements": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31001202",
  "error_msg": " parameter invalid.",
  "http_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AOM.31009002",
  "error_message": "auth failed.",
  "http_code": "401"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
