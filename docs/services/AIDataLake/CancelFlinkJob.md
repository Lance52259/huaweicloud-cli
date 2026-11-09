# CancelFlinkJob

取消Flink作业。此接口为异步接口，响应仅表示取消请求已接收，作业实际停止状态可通过[查询Flink作业状态](ShowFlinkJobState.xml)接口查询。
支持多种停止策略：
- NONE：立即停止不保存状态。
- STOP_WITH_SAVEPOINT：停止前创建快照。
- STOP_WITH_DRAIN：Drain模式停止，触发窗口计算后再创建快照停止。
- FORCE_CANCEL：强制取消，仅当作业已处于CANCELLING状态时可再次触发取消。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}/cancel`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：Flink作业ID，用于唯一标识一个Flink作业，可通过[查询Flink作业列表](ListFlinkJobs.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --cancel_strategy
    required    string    body    **参数解释**：作业停止策略。
    **约束限制**：不涉及。
    **取值范围**：
      - NONE：立即停止，不保存状态。
      - STOP_WITH_SAVEPOINT：停止前创建快照。
      - STOP_WITH_DRAIN：Drain模式停止，先触发所有窗口计算并发送水位线，再创建快照停止。
      - FORCE_CANCEL：强制取消，仅当作业已处于CANCELLING状态时可再次触发取消。
    **默认取值**：不涉及。
  --cancel_strategy
    required    string    body    **参数解释**：作业停止策略。
    **约束限制**：不涉及。
    **取值范围**：
      - NONE：立即停止，不保存状态。
      - STOP_WITH_SAVEPOINT：停止前创建快照。
      - STOP_WITH_DRAIN：Drain模式停止，先触发所有窗口计算并发送水位线，再创建快照停止。
      - FORCE_CANCEL：强制取消，仅当作业已处于CANCELLING状态时可再次触发取消。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CancelFlinkJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CancelFlinkJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cancel_strategy": {}
  },
  "path": {
    "job_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CancelFlinkJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter",
  "solution_msg": "Please check the input parameters according to the documentation."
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
  "error_code": "AIDataLake.01051001",
  "error_msg": "Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 does not exist",
  "solution_msg": "Please check if Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 is entered correctly or has been deleted."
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
