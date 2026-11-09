# ShowAuraJobMetricsV2

查询AuraJob监控指标。
主要在查询所有Aura Job监控指标场景使用；输入workspace_id和run_id,参数包含start_time（可选），end_time（可选），step；输出为对应时间范围监控数据。
此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/jobs/runs/{{run_id}}/metrics`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --run_id
    required    string    path    **参数解释**：作业运行的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --step
    required    integer    query    **参数解释**：查询时间步长。
    **约束限制**：不涉及。
    **取值范围**：单位：秒。
      - 60：每分钟一个点。
      - 3600：每1小时一个点。
      - 86400：每天一个点。
    **默认取值**：60。
  --end_time
    optional    integer    query    **参数解释**：statement记录列表查询结束时间，该时间为statement创建时间，时间戳，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --start_time
    optional    integer    query    **参数解释**： statement记录列表查询起始时间，该时间为statement创建时间，时间戳，单位：秒。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ShowAuraJobMetricsV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ShowAuraJobMetricsV2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "run_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "end_time": 1,
    "start_time": 1,
    "step": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ShowAuraJobMetricsV2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].collection_time
    integer    **参数解释**：数据时间（秒）。
    **取值范围**：1~2147483647。
  data.[N].values.[N].metric_name
    string    **参数解释**：指标名称。
    **约束限制**：
      - CPU_RATE：CPU使用率。
      - CPU_USAGE：CPU使用核数。
      - CPU_LIMIT：CPU限制核数。
      - MEM_RATE：内存使用率。
      - MEM_USAGE：内存使用量（GB）。
      - MEM_LIMIT：内存限制量（GB）。
      - GPU_RATE：GPU使用率。
      - GPU_MEM_RATE：显存使用率。
      - GPU_MEM_USAGE：显存使用量（MB）。
      - NPU_RATE：NPU使用率。
      - NPU_MEM_RATE：NPU存储使用率。
      - NPU_MEM_USAGE：NPU存储使用量（MB）。
  data.[N].values.[N].metric_value
    number    **参数解释**：指标值。
    **取值范围**：不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "collection_time": 1757916260,
    "values": [
      {
        "metric_name": "CPU_RATE",
        "metric_value": 0.5
      },
      {
        "metric_name": "CPU_USAGE",
        "metric_value": 2
      },
      {
        "metric_name": "CPU_LIMIT",
        "metric_value": 4
      }
    ]
  }
]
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.00090009",
  "error_msg": "The resource not exists.",
  "solution_msg": "Please try to use correct info."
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
