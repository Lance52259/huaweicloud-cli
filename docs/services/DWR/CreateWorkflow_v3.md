# CreateWorkflow

本接口用于通过Body体直接创建工作流

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/workflows/{{graph_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_name
    required    string    path    工作流名称。名称必须以字母或数字开头，只能由字母、数字、下划线和中划线组成，长度小于等于64个字符，且不能重名
  --agency
    optional    string    body    用戶传入用于创建工作流时使用的委托的委托名
  --description
    optional    string    body    工作流的描述
  --express_config.log_level
    optional    string    body    同步工作流执行时记录LTS的日志级别，NONE、ERROR\ALL，默认NONE
  --express_config.support_anonymous
    optional    boolean    body    同步工作流是否支持匿名访问
  --func_vpc.cidr
    optional    string    body    子网掩码。
  --func_vpc.gateway
    optional    string    body    网关。
  --func_vpc.subnet_id
    optional    string    body    子网编号。当func_vpc非空时必选。
  --func_vpc.subnet_name
    optional    string    body    子网名称。
  --func_vpc.vpc_id
    optional    string    body    虚拟私有云唯一标识。当func_vpc非空时必选。
  --func_vpc.vpc_name
    optional    string    body    VPC名称。
  --inputs.[N].constraints
    optional    object    body    约束条件有以下几种，一个输入参数对每一种条件都只能定义一个规则。约束的多个条件中只要有一条不满足，即将认定参数非法。
    equal：约定参数的value值必须等于特定值。
    valid_values：参数的有效值，定义一个数组。
    regex：参数需要满足某个正则条件，必须是字符串类型才可以进行匹配。
    invalid_values：参数的无效值范围，如果参数值定义在其中，将会认为无效而报错。
  --inputs.[N].default
    optional    string    body    默认值信息可在创建工作流实例时由外部输入替换；若未填写默认值，外部输入将必须填写这个参数的值。
    注：默认值的类型和定义的参数类型必须统一。如果出现不一致，解析器可能会进行自动转换而导致出现与预期不符合的情况。
  --inputs.[N].description
    optional    string    body    参数项描述信息。
  --inputs.[N].invisible
    optional    boolean    body    输入参数的invisible设置为true时，返回值为******。
  --inputs.[N].label
    optional    string    body    参数的标签，此处定义的标签可在创建堆栈时进行分类展示。
  --inputs.[N].parameter_name
    optional    string    body    输入参数名称，由小写字母、数字和中划线“-”组成
  --inputs.[N].parameter_value
    optional    string    body    Input结构体参数类型。支持string,integer,float,boolean,list,map
  --inputs.[N].template_parameter_name
    optional    string    body    当多个相同action template在一个工作流时，增加字段做国际化。
    由小写字母、数字和中划线“-”组成
  --inputs.[N].type
    optional    string    body    参数类型。可为string，integer，float，boolean，list，map。type为list类型时，value_type必填
  --inputs.[N].value_type
    optional    string    body    只支持string,integer,float
  --mode
    optional    string    body    工作流执行类型：同步（EXPRESS）、异步（NORMAL）
  --states.[N].action_mode
    optional    string    body    Action执行模式，支持串行，并行两种模式，默认串行
    
    最小长度：1
    
    最大长度：32
    
    枚举值：
    
    sequential
    
    parallel
  --states.[N].actions.[N].action_agency
    optional    string    body    节点使用的委托
  --states.[N].actions.[N].action_name
    optional    string    body    节点名称
  --states.[N].actions.[N].action_template_category
    optional    string    body    节点使用的模板类别
  --states.[N].actions.[N].action_template_name
    optional    string    body    节点使用的算子名称
  --states.[N].actions.[N].action_template_provider_name
    optional    string    body    节点使用的模板提供方
  --states.[N].actions.[N].dynamic_source.{*}
    optional    object    body    节点使用的动态参数
  --states.[N].actions.[N].function
    optional    string    body    节点相关联的函数URN
  --states.[N].actions.[N].function_template
    optional    string    body    算子模板使用的URM
  --states.[N].actions.[N].invocation_mode
    optional    string    body    触发模式
  --states.[N].actions.[N].payload_filter
    optional    string    body    动态参数与inputs参数相关联使用的filter。默认为"$"
  --states.[N].actions.[N].results.[N].is_terminal
    optional    boolean    body    是否为结束状态
  --states.[N].actions.[N].results.[N].match
    optional    string    body    触发错误处理需符合的条件
  --states.[N].actions.[N].results.[N].max_retry
    optional    integer    body    最多重试次数
  --states.[N].actions.[N].results.[N].next_state
    optional    string    body    下一个状态
  --states.[N].actions.[N].results.[N].retry_interval
    optional    integer    body    每次重试间隔时间
  --states.[N].actions.[N].timeout
    optional    integer    body    超时时间
  --states.[N].next_state
    optional    string    body    创建工作流指定的下一个节点名称
  --states.[N].payload_filter_in
    optional    string    body    过滤输入参数，默认值是"$"，表示不过滤。必须是合法的JSONPath格式。
    说明
    END State没有payload_filter_in属性。
  --states.[N].payload_filter_out
    optional    string    body    过滤state的输出结果，默认值是"$"，表示不过滤。
    必须是合法的JSONPath格式。
    说明
    END State没有payload_filter_out属性。
  --states.[N].start
    optional    boolean    body    标识开始的state，图中必须且只有一个start为true的state。
  --states.[N].state_name
    optional    string    body    state的名字定义。
    由小写字母、数字和中划线“-”组成，长度为[1, 20]。
  --states.[N].time_delay
    optional    integer    body    当节点类型为事件延迟时填入需要延迟的时间，单位为秒
  --states.[N].type
    optional    string    body    必须有TYPE，TYPE值必须是3种State（DELAY，OPERATION，END）中一种。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DWR CreateWorkflow/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR CreateWorkflow/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agency": "string",
    "description": "string",
    "express_config": {
      "log_level": "NONE",
      "support_anonymous": true
    },
    "func_vpc": {
      "cidr": "string",
      "gateway": "string",
      "subnet_id": "string",
      "subnet_name": "string",
      "vpc_id": "string",
      "vpc_name": "string"
    },
    "inputs": [
      {
        "constraints": {},
        "default": "string",
        "description": "string",
        "invisible": true,
        "label": "string",
        "parameter_name": "string",
        "parameter_value": "string",
        "template_parameter_name": "string",
        "type": "string",
        "value_type": "string"
      }
    ],
    "mode": "EXPRESS",
    "states": [
      {
        "action_mode": "string",
        "actions": [
          {
            "action_agency": "string",
            "action_name": "string",
            "action_template_category": "string",
            "action_template_name": "string",
            "action_template_provider_name": "string",
            "dynamic_source": {
              "{*}": "value"
            },
            "function": "string",
            "function_template": "string",
            "invocation_mode": "string",
            "payload_filter": "string",
            "results": [
              {
                "is_terminal": true,
                "match": "string",
                "max_retry": 0,
                "next_state": "string",
                "retry_interval": 0
              }
            ],
            "timeout": 0
          }
        ],
        "next_state": "string",
        "payload_filter_in": "string",
        "payload_filter_out": "string",
        "start": "",
        "state_name": "string",
        "time_delay": 0,
        "type": "DELAY"
      }
    ]
  },
  "path": {
    "graph_name": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DWR CreateWorkflow/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  graph_name
    string    工作流名称。
  graph_urn
    string    工作流的URN。
  created_at
    string    工作流创建的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2020-04-23T12:32:11.131Z",
  "graph_name": "test-graph",
  "graph_urn": "urn:obs:cn-north-5:3f1e6caf808246c68457e660e4bfeb2f:graph:test-graph"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": 0,
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
