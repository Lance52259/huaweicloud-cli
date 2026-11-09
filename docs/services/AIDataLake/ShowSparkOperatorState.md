# ShowSparkOperatorState

查询Spark异步操作的执行状态，用于获取异步操作（如重启集群等）的当前状态和执行结果。该接口为同步接口。


- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/spark-operators/{{operation_id}}/show-state`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --operation_id
    required    string    path    **参数解释**：异步操作唯一ID，用于标识一次异步操作（如重启集群等）。
    **约束限制**：不涉及。
    **取值范围**：只能由英文字母、数字及中划线组成，长度为1~64个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowSparkOperatorState --cli-profile=profileName --operation_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    **参数解释**：操作状态，用于标识异步操作的当前执行状态。
    **取值范围**：
      - RUNNING：运行中。
      - FAILED：失败。
      - SUCCESS：成功。
  operator_info
    string    **参数解释**：操作详情描述。
  operator_info.type
    string    -
  operator_info.type
    string    **参数解释**：作业类型。
    **约束限制**：固定值为 RESTART_CLUSTER。
    **取值范围**：不涉及。
    **默认取值**：RESTART_CLUSTER。
  operator_info.endpoint_name
    string    **参数解释**：SparkSql端点名称。
    **取值范围**：只能由小写字母、数字及中划线组成，必须以小写字母开头，以小写字母或数字结尾，且长度为1~63个字符。
  operator_info.restart_strategy
    string    **参数解释**：集群重启策略，用于指定重启方式。
    **取值范围**：        
    - FORCE：强制重启，不等待正在运行的作业完成。
    - GRACEFUL：优雅重启，等待所有正在运行的作业完成后再重启。
  message
    string    **参数解释**：操作描述信息，包含操作状态描述或失败时的错误信息。
    **取值范围**：长度为0~1024个字符。
  create_time
    integer    **参数解释**：操作创建时间，用于记录操作提交的时间。
    **取值范围**：Unix时间戳，单位为毫秒，取值范围为0~9223372036854775807。
  end_time
    integer    **参数解释**：操作结束时间，用于记录操作完成的时间。
    **取值范围**：Unix时间戳，单位为毫秒，取值范围为0~9223372036854775807。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "create_time": 1781494373844,
  "end_time": 1781494381804,
  "message": "Operation completed successfully",
  "operator_info": {
    "endpoint_name": "spark-sql-cwk",
    "restart_strategy": "FORCE",
    "type": "RESTART_CLUSTER"
  },
  "status": "SUCCESS"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter operation_id",
  "solution_msg": "Please check the input parameters according to the documentation(operation_id for show operator state)."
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

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
