# ShowTemplateDetail

查询模板详情

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v3/templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --template_id
    required    string    path    模板ID
  --template_type
    required    string    query    模板类型
  --source
    optional    string    query    接口调用方
```

## 请求示例

```bash
hcloud CodeArtsPipeline ShowTemplateDetail --cli-profile=profileName --template_id=value --template_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  create_time
    string    创建时间
  description
    string    模板描述
  domain_id
    string    租户ID
  domain_name
    string    租户名字
  flow
    object    编排flow详情，描述流水线内各阶段任务的串并行关系。map类型数据，key为阶段名字，默认第一阶段initial，最后阶段为final，其余名字以'state_数字'标识。value为该阶段内任务(以'Task_数字'标识)以及后续阶段的标识。本字段为描述流水线基础编排数据之一，建议可通过流水线真实界面基于模板创建接口中获取
  flow.{*}
    object    -
  flow.{*}.{*}
    string    -
  is_build_in
    boolean    是否内置模板
  is_watch
    boolean    是否关注
  last_modify_time
    string    修改时间
  parameter
    array    模板参数
  parameter.constraints
    array    array类型数据
  parameter.constraints.errormsg
    string    校验失败描述
  parameter.constraints.type
    string    校验规则类型
  parameter.constraints.value
    string    校验规则
  parameter.description
    string    流水线参数描述
  parameter.display_name
    string    流水线参数展示名字
  parameter.display_type
    string    流水线参数展示类型
  parameter.is_default
    boolean    是否默认参数
  parameter.is_static
    boolean    是否静态参数
  parameter.limits
    array    array类型数据
  parameter.limits.disable
    string    是否废弃
  parameter.limits.displayname
    string    语言展示名字
  parameter.limits.id
    string    策略ID
  parameter.limits.language
    string    扫描语言
  parameter.limits.name
    string    语言名字
  parameter.name
    string    流水线参数名字
  parameter.paramtype
    string    流水线参数类型
  parameter.required
    string    是否必须
  parameter.value
    string    流水线参数值
  parameter.visible
    string    是否可见
  project_id
    string    项目ID
  project_name
    string    项目名字
  region
    string    局点
  states
    object    编排State详情，map类型数据。本字段为描述流水线基础编排数据之一，建议可通过流水线真实界面基于模板创建接口中获取
  states.{*}
    string    -
  states.{*}.display_name
    string    任务在流水线页面展示名字
  states.{*}.dsl_method
    string    流水线可挂载任务类型
  states.{*}.execution_mode
    string    控制阶段下任务的串并行（type是task的execution_mode值为null，type是stage的execution_mode可选parallel（并行）或者serial（串行））
  states.{*}.is_execute
    boolean    是否执行
  states.{*}.is_manual_execution
    boolean    是否手动执行
  states.{*}.is_show_codehub_url
    boolean    是否显示代码仓URL
  states.{*}.job_id
    string    执行任务ID
  states.{*}.job_name
    string    执行任务名字
  states.{*}.job_parameter_validate
    boolean    任务参数是否校验
  states.{*}.module_or_template_id
    string    模板任务ID
  states.{*}.module_or_template_name
    string    模板任务名字
  states.{*}.name
    string    任务名字
  states.{*}.parameters
    object    任务参数，map类型数据
  states.{*}.parameters.{*}
    object    -
  states.{*}.project_id
    string    任务所属项目ID
  states.{*}.type
    string    任务类型
  template_id
    string    模板ID
  template_name
    string    模板名字
  template_type
    string    模板类型
  user_id
    string    用户ID
  user_name
    string    用户名字
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "在主机上部署springboot的jar包，并启动该服务",
  "domain_id": "",
  "domain_name": "",
  "flow": null,
  "is_build_in": true,
  "is_watch": false,
  "parameter": [
    {
      "$ref": "#/definitions/TemplateParam/example"
    }
  ],
  "project_id": null,
  "project_name": null,
  "region": "{region}",
  "states": null,
  "template_id": "6efb0b24e2e9489eb0e53ee12904a19e",
  "template_name": "SpringBoot应用部署",
  "template_type": "deployMan",
  "template_url": "https://example.com/workflow/edit/f1dc5d4081aa4f09aac716dbca803b93",
  "user_id": "",
  "user_name": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
