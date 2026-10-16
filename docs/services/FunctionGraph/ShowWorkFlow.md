# ShowWorkFlow

获取指定函数流实例的元数据

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/fgs/workflows/{{workflow_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    函数工作流ID
```

## 请求示例

```bash
hcloud FunctionGraph ShowWorkFlow --cli-profile=profileName --project_id=value --workflow_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    唯一标识ID，流程定义ID
  workflow_urn
    string    函数工作流URN, 格式为：
    urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>
    注意：
    package当前只支持default
    version当前只支持latest
  created_time
    string    流程创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  updated_time
    string    流程修改时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  created_by
    string    流程创建者
  lts_group_id
    string    快速函数流日志组ID，仅快速模式函数流且日志级别不为NONE时
  lts_stream_id
    string    快速函数流日志流ID，仅快速模式函数流且日志级别不为NONE时返回。
  definition.name
    string    函数流名称
  definition.description
    string    函数流描述
  definition.start
    string    流程开始节点ID
  definition.triggers.[N].trigger_name
    string    触发器名称
  definition.triggers.[N].trigger_type
    string    触发器类型
    FLOWTIMER：定时触发器
    SMN：SMN触发器
    APIG：APIG触发器(共享版)
    APIG_DE：APIG触发器(专享版)
    OBS：OBS触发器
  definition.triggers.[N].enabled
    boolean    是否启用触发器
  definition.triggers.[N].trigger_config.bucket
    string    OBS桶名（trigger_type为OBS时配置）
  definition.triggers.[N].trigger_config.events.[N]
    array<string>    OBS事件列表（trigger_type为OBS时配置）
  definition.triggers.[N].trigger_config.prefix
    string    对象名前缀（trigger_type为OBS时配置）
  definition.triggers.[N].trigger_config.suffix
    string    对象名后缀（trigger_type为OBS时配置）
  definition.functions.[N].name
    string    函数名称，在单个流程中，名称需要唯一
  definition.functions.[N].operation
    string    函数调用URN
  definition.functions.[N].metadata
    object    函数扩展属性，由用户自己定制
  definition.states.[N].action_mode
    string    Action执行模式，支持串行，并行两种模式，默认串行
  definition.states.[N].actions.[N].function_ref.ref_name
    string    函数引用名称，需要和外层functions中的name对应
  definition.states.[N].actions.[N].function_ref.invoke_mode
    string    函数调用模式，目前只支持同步调用
  definition.states.[N].actions.[N].function_ref.arguments
    object    函数执行时的入参，支持引用constants中的常量
    定义方式：参数路径 | 常量值/常量路径
    参数路径指输入参数的JsonPath路径，如$.a.b[0].c
    常量值可以为数字类型，字符串类型(需要用单引号括起来)，布尔类型
    常量路径为常量的JsonPath路径，但是根节点需要用$CONST表示，示例：$CONST.a.b
  definition.states.[N].on_errors.[N].error
    string    错误匹配表达式，用来过滤需要处理的异常
  definition.states.[N].on_errors.[N].transition
    string    下一步骤节点ID
  definition.states.[N].on_errors.[N].retry_ref
    string    重试策略名称
  definition.states.[N].id
    string    节点ID，需要在当前函数流中唯一
  definition.states.[N].name
    string    节点名称
  definition.states.[N].type
    string    节点类型
  definition.states.[N].end
    boolean    是否是结束节点
  definition.states.[N].transition
    string    下一步骤节点ID
  definition.states.[N].state_data_filter.input
    string    输入过滤表达式（JsonPath）
  definition.states.[N].state_data_filter.output
    string    输出过滤表达式（JsonPath）
  definition.states.[N].duration
    integer    时间等待节点等待时间（秒）,节点类型为Sleep时为必填，节点类型不为Sleep时无效
  definition.constants
    object    函数流中的常量
  definition.retries.[N].name
    string    重试策略名称，在单个流程中，名称需要唯一
  definition.retries.[N].delay
    integer    重试间隔，单位：秒。若不传，默认为1
  definition.retries.[N].max_attempts
    integer    最大重试次数，。若不传，默认为3
  definition.mode
    string    函数流模式，当前支持两种模式
    NORMAL: 标准模式，普通模式面向普通的业务场景，支持长时间任务，支持执行历史持久化和查询，只支持异步调用
    EXPRESS: 快速模式，快速模式面向业务执行时长较短，需要极致性能的场景，只支持流程执行时长低于5分钟的场景，不支持执行历史持久化，支持同步和异步调用
    默认为标准模式
  definition.express_config.log_level
    string    快速模式相关配置，仅在mode配置为EXPRESS时生效
    快速模式下流程的执行日志级别，当前支持：
    ALL: 记录所有节点的执行日志
    ERROR：仅记录异常节点执行日志
    NONE：不记录日志
    注意：当配置为ALL和ERROR级别时租户需要开启LTS相关权限
  definition.enterprise_project_id
    string    企业项目ID
  definition.enable_stream_response
    boolean    是否返回流数据
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
