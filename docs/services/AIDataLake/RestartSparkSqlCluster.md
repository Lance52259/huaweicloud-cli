# RestartSparkSqlCluster

重启SparkSql集群，该接口为异步接口，接口调用成功后会返回操作ID（operation_id），您可以通过查询Spark异步操作状态接口查询操作执行结果，详情请参见[查询Spark异步操作状态](ShowSparkOperatorState.xml)。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/endpoints/{{endpoint_name}}/spark-sqls/restart-cluster`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --endpoint_name
    required    string    path    **参数解释**：端点名称，用于标识SparkSql集群的接入点。
    **约束限制**：不涉及。
    **取值范围**：只能由小写字母、数字及中划线组成，必须以小写字母开头，以小写字母或数字结尾，且长度为1~63个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --restart_strategy
    required    string    body    **参数解释**：集群重启策略，用于指定重启方式。
    **约束限制**：不涉及。
    **取值范围**：        
    - FORCE：强制重启，不等待正在运行的作业完成。
    - GRACEFUL：优雅重启，等待所有正在运行的作业完成后再重启。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake RestartSparkSqlCluster --cli-profile=profileName --endpoint_name=value --workspace_id=value --restart_strategy=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    **参数解释**：重启操作ID，用于标识本次重启操作。
    **取值范围**：只能由英文字母、数字及中划线组成，且长度为1~64个字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "operation_id": "019ed01e-b10e-71da-bd83-523d97796ec2"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter restart_strategy",
  "solution_msg": "Please check the input parameters according to the documentation(restart_strategy for restart cluster)."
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
