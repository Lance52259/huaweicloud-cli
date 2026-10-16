# UpdateWorkFlow

修改指定函数流实例的元数据

- 云服务：FunctionGraph（FunctionGraph）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/fgs/workflows/{{workflow_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --workflow_id
    required    string    path    函数工作流ID
  --constants
    required    object    body    函数流中的常量
  --functions.[N].name
    required    string    body    函数名称，在单个流程中，名称需要唯一
  --functions.[N].operation
    required    string    body    函数调用URN
  --name
    required    string    body    函数流名称
  --retries.[N].name
    required    string    body    重试策略名称，在单个流程中，名称需要唯一
  --start
    required    string    body    流程开始节点ID
  --states.[N].end
    required    boolean    body    是否是结束节点
  --states.[N].id
    required    string    body    节点ID，需要在当前函数流中唯一
  --states.[N].name
    required    string    body    节点名称
  --states.[N].transition
    required    string    body    下一步骤节点ID
  --states.[N].type
    required    string    body    节点类型
  --description
    optional    string    body    函数流描述
  --enable_stream_response
    optional    boolean    body    是否返回流数据
  --enterprise_project_id
    optional    string    body    企业项目ID
  --express_config.log_level
    optional    string    body    快速模式相关配置，仅在mode配置为EXPRESS时生效
    快速模式下流程的执行日志级别，当前支持：
    ALL: 记录所有节点的执行日志
    ERROR：仅记录异常节点执行日志
    NONE：不记录日志
    注意：当配置为ALL和ERROR级别时租户需要开启LTS相关权限
  --functions.[N].metadata
    optional    object    body    函数扩展属性，由用户自己定制
  --mode
    optional    string    body    函数流模式，当前支持两种模式
    NORMAL: 标准模式，普通模式面向普通的业务场景，支持长时间任务，支持执行历史持久化和查询，只支持异步调用
    EXPRESS: 快速模式，快速模式面向业务执行时长较短，需要极致性能的场景，只支持流程执行时长低于5分钟的场景，不支持执行历史持久化，支持同步和异步调用
    默认为标准模式
  --retries.[N].delay
    optional    integer    body    重试间隔，单位：秒。若不传，默认为1
  --retries.[N].max_attempts
    optional    integer    body    最大重试次数，。若不传，默认为3
  --states.[N].action_mode
    optional    string    body    Action执行模式，支持串行，并行两种模式，默认串行
  --states.[N].actions.[N].function_ref.arguments
    optional    object    body    函数执行时的入参，支持引用constants中的常量
    定义方式：参数路径 | 常量值/常量路径
    参数路径指输入参数的JsonPath路径，如$.a.b[0].c
    常量值可以为数字类型，字符串类型(需要用单引号括起来)，布尔类型
    常量路径为常量的JsonPath路径，但是根节点需要用$CONST表示，示例：$CONST.a.b
  --states.[N].actions.[N].function_ref.invoke_mode
    optional    string    body    函数调用模式，目前只支持同步调用
  --states.[N].actions.[N].function_ref.ref_name
    optional    string    body    函数引用名称，需要和外层functions中的name对应
  --states.[N].duration
    optional    integer    body    时间等待节点等待时间（秒）,节点类型为Sleep时为必填，节点类型不为Sleep时无效
  --states.[N].on_errors.[N].error
    optional    string    body    错误匹配表达式，用来过滤需要处理的异常
  --states.[N].on_errors.[N].retry_ref
    optional    string    body    重试策略名称
  --states.[N].on_errors.[N].transition
    optional    string    body    下一步骤节点ID
  --states.[N].state_data_filter.input
    optional    string    body    输入过滤表达式（JsonPath）
  --states.[N].state_data_filter.output
    optional    string    body    输出过滤表达式（JsonPath）
  --triggers.[N].enabled
    optional    boolean    body    是否启用触发器
  --triggers.[N].trigger_config.bucket
    optional    string    body    OBS桶名（trigger_type为OBS时配置）
  --triggers.[N].trigger_config.events.[N]
    optional    array<string>    body    OBS事件列表（trigger_type为OBS时配置）
  --triggers.[N].trigger_config.prefix
    optional    string    body    对象名前缀（trigger_type为OBS时配置）
  --triggers.[N].trigger_config.suffix
    optional    string    body    对象名后缀（trigger_type为OBS时配置）
  --triggers.[N].trigger_name
    optional    string    body    触发器名称
  --triggers.[N].trigger_type
    optional    string    body    触发器类型
    FLOWTIMER：定时触发器
    SMN：SMN触发器
    APIG：APIG触发器(共享版)
    APIG_DE：APIG触发器(专享版)
    OBS：OBS触发器
```

## 请求示例

1. 执行 `hcloud FunctionGraph UpdateWorkFlow --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud FunctionGraph UpdateWorkFlow --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "constants": "value",
    "description": "value",
    "enable_stream_response": true,
    "enterprise_project_id": "value",
    "express_config": {
      "log_level": "value"
    },
    "functions": [
      {
        "metadata": "value",
        "name": "value",
        "operation": "value"
      }
    ],
    "mode": "value",
    "name": "value",
    "retries": [
      {
        "delay": 1,
        "max_attempts": 1,
        "name": "value"
      }
    ],
    "start": "value",
    "states": [
      {
        "action_mode": "value",
        "actions": [
          {
            "function_ref": {
              "arguments": "value",
              "invoke_mode": "value",
              "ref_name": "value"
            }
          }
        ],
        "duration": 1,
        "end": true,
        "id": "value",
        "name": "value",
        "on_errors": [
          {
            "error": "value",
            "retry_ref": "value",
            "transition": "value"
          }
        ],
        "state_data_filter": {
          "input": "value",
          "output": "value"
        },
        "transition": "value",
        "type": "value"
      }
    ],
    "triggers": [
      {
        "enabled": true,
        "trigger_config": {
          "bucket": "value",
          "events": [
            {}
          ],
          "prefix": "value",
          "suffix": "value"
        },
        "trigger_name": "value",
        "trigger_type": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "workflow_id": "value"
  }
}
```

```bash
hcloud FunctionGraph UpdateWorkFlow --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  enable_stream_response
    boolean    函数流是否返回流式数据
  id
    string    唯一标识ID，流程定义ID
  workflow_urn
    string    函数工作流URN, 格式为：
    urn:fss:<region_id>:<project_id>:workflow:\<package\>:<workflow_name>:\<version\>
    注意：
    package当前只支持default
    version当前只支持latest
  name
    string    流程定义名称
  description
    string    流程定义描述
  created_time
    string    流程创建时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  updated_time
    string    流程修改时间，格式：yyyy-MM-ddTHH:mm:ssZ，UTC时间
  created_by
    string    流程创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
