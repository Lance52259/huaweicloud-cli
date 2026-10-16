# ShowOpsAgentMetricTopN

查询单个指标的topN接口

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/observation/agents/metric/topn`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --end_time
    required    string    body    结束时间
  --metric_name
    required    string    body    指标名
  --start_time
    required    string    body    开始时间
  --filter.[N].label_name
    optional    string    body    标签名
  --filter.[N].label_value
    optional    string    body    标签值
  --filter.[N].operator
    optional    string    body    操作类型
  --resource_id
    optional    string    body    智能体或工作流的id
  --resource_type
    optional    string    body    智能体类型,agent单智能体,multiagents多智能体,workflow工作流,office_ace
  --user_id
    optional    string    body    用户id
```

## 请求示例

1. 执行 `hcloud AgentArts ShowOpsAgentMetricTopN --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ShowOpsAgentMetricTopN --skeleton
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
    "metric_name": "value",
    "resource_id": "value",
    "resource_type": "value",
    "start_time": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud AgentArts ShowOpsAgentMetricTopN --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  row_list.[N].group_by
    string    分组名
  row_list.[N].value
    string    分组值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "row_list": [
    {
      "group_by": "glm-4-flash",
      "value": 20
    }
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
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.05000001",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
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
