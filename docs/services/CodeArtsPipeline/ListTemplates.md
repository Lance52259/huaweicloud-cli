# ListTemplates

查询模板列表，支持分页查询,支持模板名字模糊查询

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`GET /v3/templates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --is_build_in
    required    string    query    是否内置模板
  --template_type
    required    string    query    模板类型
  --asc
    optional    string    query    是否正序
  --limit
    optional    integer    query    每页显示的条目数量
  --name
    optional    string    query    模板名称，匹配规则为模糊匹配
  --offset
    optional    integer    query    偏移量,表示从此偏移量开始查询,offset大于等于0
  --sort
    optional    string    query    排序字段
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "asc": "value",
    "is_build_in": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value",
    "template_type": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  content
    array    模板数据，list类型数据。
  content.can_delete
    boolean    是否可以删除
  content.can_update
    boolean    是否可以修改
  content.create_time
    string    创建时间
  content.description
    string    模板描述
  content.domain_id
    string    租户ID
  content.domain_name
    string    租户名字
  content.flow
    object    编排flow详情，描述流水线内各阶段任务的串并行关系。map类型数据，key为阶段名字，默认第一阶段initial，最后阶段为final，其余名字以'state_数字'标识。value为该阶段内任务(以'Task_数字'标识)以及后续阶段的标识。本字段为描述流水线基础编排数据之一，建议可通过流水线真实界面基于模板创建接口中获取
  content.flow.{*}
    object    -
  content.flow.{*}.{*}
    string    -
  content.is_build_in
    boolean    是否内置模板
  content.is_watch
    boolean    是否关注
  content.last_modify_time
    string    修改时间
  content.need_hub
    boolean    是否需要代码仓库
  content.parameter
    array    模板参数
  content.parameter.constraints
    array    array类型数据
  content.parameter.constraints.errormsg
    string    校验失败描述
  content.parameter.constraints.type
    string    校验规则类型
  content.parameter.constraints.value
    string    校验规则
  content.parameter.description
    string    流水线参数描述
  content.parameter.display_name
    string    流水线参数展示名字
  content.parameter.display_type
    string    流水线参数展示类型
  content.parameter.is_default
    boolean    是否默认参数
  content.parameter.is_static
    boolean    是否静态参数
  content.parameter.limits
    array    array类型数据
  content.parameter.limits.disable
    string    是否废弃
  content.parameter.limits.displayname
    string    语言展示名字
  content.parameter.limits.id
    string    策略ID
  content.parameter.limits.language
    string    扫描语言
  content.parameter.limits.name
    string    语言名字
  content.parameter.name
    string    流水线参数名字
  content.parameter.paramtype
    string    流水线参数类型
  content.parameter.required
    string    是否必须
  content.parameter.value
    string    流水线参数值
  content.parameter.visible
    string    是否可见
  content.project_id
    string    项目ID
  content.project_name
    string    项目名字
  content.region
    string    系统模板region为Cloud Pipeline。自定义模板region为实际region
  content.states
    object    编排State详情，map类型数据。本字段为描述流水线基础编排数据之一，建议可通过流水线真实界面基于模板创建接口中获取
  content.states.{*}
    string    -
  content.states.{*}.display_name
    string    任务在流水线页面展示名字
  content.states.{*}.dsl_method
    string    流水线可挂载任务类型
  content.states.{*}.execution_mode
    string    控制阶段下任务的串并行（type是task的execution_mode值为null，type是stage的execution_mode可选parallel（并行）或者serial（串行））
  content.states.{*}.is_execute
    boolean    是否执行
  content.states.{*}.is_manual_execution
    boolean    是否手动执行
  content.states.{*}.is_show_codehub_url
    boolean    是否显示代码仓URL
  content.states.{*}.job_id
    string    执行任务ID
  content.states.{*}.job_name
    string    执行任务名字
  content.states.{*}.job_parameter_validate
    boolean    任务参数是否校验
  content.states.{*}.module_or_template_id
    string    模板任务ID
  content.states.{*}.module_or_template_name
    string    模板任务名字
  content.states.{*}.name
    string    任务名字
  content.states.{*}.parameters
    object    任务参数，map类型数据
  content.states.{*}.parameters.{*}
    object    -
  content.states.{*}.project_id
    string    任务所属项目ID
  content.states.{*}.type
    string    任务类型
  content.template_id
    string    模板ID
  content.template_name
    string    模板名字
  content.template_type
    string    模板类型
  content.template_url
    string    模板编辑URL
  content.user_id
    string    用户ID
  content.user_name
    string    用户名字
  page_number
    integer    页码数
  page_size
    integer    每页显示数
  total
    integer    **参数解释**：
    总条目数量。
    **取值范围**：
    大于等于0。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "content": [
    {
      "$ref": "#/definitions/TemplateView/example"
    }
  ],
  "page_number": 1,
  "page_size": 10,
  "total": 1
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
