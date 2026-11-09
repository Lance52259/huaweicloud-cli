# ShowOpsAgentMetricTrend

查询某个指标的趋势图接口

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/observation/agents/metric/trend`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --group_by.[N]
    optional    array<string>    body    分组名
  --group_by.[N]
    optional    array<string>    body    分组名
  --resource_id
    optional    string    body    智能体或工作流的id
  --resource_type
    optional    string    body    智能体类型,agent单智能体,multiagents多智能体,workflow工作流,office_ace
  --top_number
    optional    integer    body    待返回top数量
  --user_id
    optional    string    body    用户id
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts ShowOpsAgentMetricTrend --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ShowOpsAgentMetricTrend --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "end_time": 1773104973000,
    "filter": [
      {
        "label_name": "trace_id",
        "label_value": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
        "operator": "="
      }
    ],
    "group_by": [
      {}
    ],
    "metric_name": "top_n_model_duration",
    "resource_id": "000b2b01-6279-4c7a-a4e5-08fdca69cc66",
    "resource_type": "workflow",
    "start_time": 1773104973000,
    "top_number": 5,
    "user_id": "000b2b01279c74e58fdca69cc66"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts ShowOpsAgentMetricTrend --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  line_list.[N].point_list.[N].time
    integer    时间戳
  line_list.[N].point_list.[N].value
    string    某个点的具体值
  line_list.[N].group_by
    string    分组名
  step
    string    步长
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "line_list": [
    {
      "group_by": "gen_resource_id",
      "point_list": [
        {
          "time": 1754364381000,
          "value": 20
        }
      ]
    }
  ],
  "step": 60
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
