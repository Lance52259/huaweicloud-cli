# AsyncInvokeApiStartWorkflow

本接口用于API方式异步启动已有工作流，产生工作流实例

- 云服务：DWR（DWR）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/workflows/{{graph_name}}/execute`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --graph_name
    required    string    path    工作流名称。
  --bucket
    required    string    body    桶名
  --object
    required    string    body    对象名
  --inputs.constraints
    optional    object    body    约束条件有以下几种，一个输入参数对每一种条件都只能定义一个规则。约束的多个条件中只要有一条不满足，即将认定参数非法。
    equal：约定参数的value值必须等于特定值。
    valid_values：参数的有效值，定义一个数组。
    regex：参数需要满足某个正则条件，必须是字符串类型才可以进行匹配。
    invalid_values：参数的无效值范围，如果参数值定义在其中，将会认为无效而报错。
  --inputs.default
    optional    string    body    默认值信息可在创建工作流实例时由外部输入替换；若未填写默认值，外部输入将必须填写这个参数的值。
    注：默认值的类型和定义的参数类型必须统一。如果出现不一致，解析器可能会进行自动转换而导致出现与预期不符合的情况。
  --inputs.description
    optional    string    body    参数项描述信息。
  --inputs.invisible
    optional    boolean    body    输入参数的invisible设置为true时，返回值为******。
  --inputs.label
    optional    string    body    参数的标签，此处定义的标签可在创建堆栈时进行分类展示。
  --inputs.parameter_name
    optional    string    body    输入参数名称，由小写字母、数字和中划线“-”组成
  --inputs.parameter_value
    optional    string    body    Input结构体参数类型。支持string,integer,float,boolean,list,map
  --inputs.template_parameter_name
    optional    string    body    当多个相同action template在一个工作流时，增加字段做国际化。
    由小写字母、数字和中划线“-”组成
  --inputs.type
    optional    string    body    参数类型。可为string，integer，float，boolean，list，map。type为list类型时，value_type必填
  --inputs.value_type
    optional    string    body    只支持string,integer,float
```

## 请求示例

1. 执行 `hcloud DWR AsyncInvokeApiStartWorkflow/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DWR AsyncInvokeApiStartWorkflow/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "bucket": "value",
    "inputs": {
      "constraints": "value",
      "default": "value",
      "description": "value",
      "invisible": true,
      "label": "value",
      "parameter_name": "value",
      "parameter_value": "value",
      "template_parameter_name": "value",
      "type": "value",
      "value_type": "value"
    },
    "object": "value"
  },
  "path": {
    "graph_name": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DWR AsyncInvokeApiStartWorkflow/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  execution_urn
    string    运行实例的URN。
  started_at
    string    运行实例启动时间。
  execution_name
    string    运行实例的名字。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "execution_name": "\u003cexecution_name\u003e",
  "execution_urn": "urn:fgs:\u003cregion_id\u003e:\u003cproject_id\u003e:execution:\u003cgraph_name\u003e:\u003cexecution_name\u003e:\u003cdomain_id\u003e",
  "started_at": "2020-04-23T13:37:43.847Z"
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
