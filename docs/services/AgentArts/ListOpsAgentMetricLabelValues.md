# ListOpsAgentMetricLabelValues

查询组件列表，包括工具，模型，skill列表

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/observation/agents/metric/label-values`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    required    string    body    结束时间
  --label_name
    required    string    body    维度名称
  --metric_name
    required    string    body    组件名
  --resource_id
    required    string    body    智能体或工作流的id
  --resource_type
    required    string    body    智能体类型 multiagents多智能体 workflow工作流 agent单智能体 office_ace
  --start_time
    required    string    body    开始时间
  --filter.[N].label_name
    optional    string    body    标签名
  --filter.[N].label_value
    optional    string    body    标签值
  --filter.[N].operator
    optional    string    body    操作类型
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsAgentMetricLabelValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsAgentMetricLabelValues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "filter": [
      {
        "label_name": "value",
        "label_value": "value",
        "operator": "value"
      }
    ],
    "label_name": "value",
    "metric_name": "value",
    "resource_id": "value",
    "resource_type": "value",
    "start_time": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsAgentMetricLabelValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data_list.[N]
    array<string>    **参数解释**：
     组件列表。
    
    **取值范围**：
    不涉及。
  data_extend_list.[N].component_id
    string    **参数解释**：
    组件ID，标识一个具体组件（如模型、工具、Skill等），可通过AgentArts智能体控制台或相关查询接口获取。
    
    **取值范围**：
    1-128个字符。
  data_extend_list.[N].component_name
    string    **参数解释**：
    组件名称，如模型名称、工具名称、Skill名称等。
    
    **取值范围**：
    1-128个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data_extend_list": [
    {
      "component_id": "string",
      "component_name": "string"
    }
  ],
  "data_list": [
    "天气插件"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.05000001",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
