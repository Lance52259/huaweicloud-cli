# ShowV2ComputesMetrics

查询资源池监控CPU、MEM、NPU、GPU数据。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/computes/metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --compute_ids
    required    string    query    **参数解释**：资源池ids，多个用英文逗号分割。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：1~1110个英文字符。
  --end_time
    required    integer    query    **参数解释**：结束时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --metric_name
    required    string    query    **参数解释**：指标名称。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：资源池CPU使用率。
      - MEM：资源池内存使用率。
      - NPU：资源池NPU使用率。
      - GPU：资源池GPU使用率。
    **默认取值**：不涉及。
  --start_time
    required    integer    query    **参数解释**：开始时间。
    **约束限制**：不涉及。
    **取值范围**：时间戳，单位秒。
    **默认取值**：不涉及。
  --step
    required    integer    query    **参数解释**：查询时间步长。
    **约束限制**：不涉及。
    **取值范围**：单位秒。
      - 60：每分钟一个点。
      - 3600：每1小时一个点。
      - 86400：每天一个点。
    **默认取值**：60。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ShowV2ComputesMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ShowV2ComputesMetrics --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "compute_ids": "value",
    "end_time": 1,
    "metric_name": "value",
    "start_time": 1,
    "step": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ShowV2ComputesMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].collection_time
    integer    **参数解释**：数据时间（秒）。
    **取值范围**：0~2147483647。
  data.[N].values.[N].compute_name
    string    **参数解释**：资源池名称。
    **取值范围**：长度为1~63个字符。
  data.[N].values.[N].compute_value
    number    **参数解释**：资源池指标值。
    **取值范围**：0~100。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "collection_time": 1781589000,
      "values": [
        {
          "compute_name": "compute1",
          "compute_value": 0.5
        },
        {
          "compute_name": "compute2",
          "compute_value": 0.5
        }
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.00010151",
  "error_msg": "Parameter value is invalid.",
  "solution_msg": "Please input valid parameter value."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred",
  "solution_msg": "Try again later. If the problem persists, contact technical support."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
