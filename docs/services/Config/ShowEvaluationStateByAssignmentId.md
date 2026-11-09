# ShowEvaluationStateByAssignmentId

根据规则ID查询此规则的评估状态

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/policy-states/evaluation-state`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --policy_assignment_id
    required    string    path    规则ID
```

## 请求示例

```bash
hcloud Config ShowEvaluationStateByAssignmentId --cli-profile=profileName --domain_id=value --policy_assignment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_assignment_id
    string    规则ID
  state
    string    评估任务执行状态
  start_time
    string    评估任务开始时间
  end_time
    string    评估任务结束时间
  error_message
    string    评估任务失败信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "end_time": "2020-11-19T08:13:27.485Z",
  "error_message": null,
  "policy_assignment_id": "5fb6292765ee7f5e92a7ca4b",
  "start_time": "2020-11-19T08:13:27.441Z",
  "state": "Succeeded"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
