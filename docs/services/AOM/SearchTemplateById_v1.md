# SearchTemplateById

该接口可根据执行方案id查询执行方案详情。（注：接口目前开放的region为：华北-北京四,华东-上海一,华东-上海二,华南-广州）。

- 云服务：AOM（AOM）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cms/template/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --template_id
    required    string    path    方案id。
  --share_type
    required    string    query    模板共享类型，默认为private。可选public private
```

## 请求示例

```bash
hcloud AOM SearchTemplateById/v1 --cli-profile=profileName --project_id=value --template_id=value --share_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  approve_info.topic_selected
    string    审批人主题选择。
  approve_info.need_approve
    boolean    是否审核,默认是不审核，true，false。
  approve_info.smn_urn_list
    string    审批主题urn集合。
  create_by
    string    模板创建人，从接口调用传入的token中获取。
  create_time
    integer    模板创建时间，为utc时间毫秒数。
  enterprise_project_id
    string    企业项目id
  id
    string    模板id，唯一标识，根据project_id和template_name生成。
  is_collect
    boolean    模板是否收藏，不允许更新模板时修改，更改收藏状态调用单独的更新模板收藏状态接口
  is_publish
    boolean    是否发布成服务
  job_id
    string    作业id
  job_version
    integer    作业版本
  name
    string    模板名称
  need_synchronize
    boolean    是否需要同步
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
  parameters.[N]
    array<string>    全局参数
  project_id
    string    项目id
  quote.[N]
    array<string>    引用参数
  rate_control.have_rate_control
    boolean    是否分批发布，默认值是false。
  rate_control.time_delay
    integer    每批间隔。
  rate_control.max
    integer    每批支持的最大实例数。
  share_type
    string    默认模板为public，自定义模板为private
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
  update_by
    string    模板更新人，从接口调用传入的token中获取。
  update_time
    integer    模板更新时间，为utc时间毫秒数。
  version
    string    模板版本
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "approve_info": {
    "need_approve": false
  },
  "create_by": "xxxxxxxxx",
  "create_time": 1600026634837,
  "enterprise_project_id": "0",
  "id": "xxxxxx",
  "is_collect": false,
  "is_publish": false,
  "job_id": "xxxxxx",
  "job_version": 1,
  "name": "1",
  "need_synchronize": false,
  "nodes": [
    {
      "category": "pause",
      "description": "xxxxxx",
      "id": "xxxxxx",
      "ignore_error": false,
      "metadata": {
        "type": "pause"
      },
      "name": "xxx",
      "task_name": "CMS::PAUSE"
    }
  ],
  "parameters": [
    {
      "default_value": "",
      "description": "",
      "encryption": false,
      "hint": "",
      "id": "xxxxxx",
      "param_group": "",
      "param_name": "xxx",
      "param_type": "STRING",
      "quote_param": false,
      "required": true
    },
    {
      "default_value": "",
      "description": "xxxxxx",
      "encryption": false,
      "hint": "xxxxxxx",
      "id": "xxxxxxx",
      "param_group": "",
      "param_name": "xxx",
      "param_type": "STRING",
      "quote_param": false,
      "required": true
    }
  ],
  "project_id": "xxxxxx",
  "quote": [],
  "rate_control": {
    "have_rate_control": false,
    "max": 0,
    "time_delay": 0
  },
  "share_type": "private",
  "steps": [
    {
      "description": "xxxxxx",
      "id": "xxxxxx",
      "ignore_error": false,
      "input": {},
      "name": "xxx",
      "type": "pause"
    }
  ],
  "update_by": "xxx",
  "update_time": 1600026634837,
  "version": "v1"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AOM.31001202",
  "error_msg": "Invalid plan parameter.",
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
