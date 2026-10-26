# ListInstanceSignPolicyExecutions

获取签名执行记录列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/namespaces/{{namespace_name}}/signature/policies/{{policy_id}}/executions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --namespace_name
    required    string    path    命名空间名称
  --policy_id
    required    integer    path    策略ID
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud SWR ListInstanceSignPolicyExecutions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListInstanceSignPolicyExecutions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "namespace_name": "value",
    "policy_id": 1,
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud SWR ListInstanceSignPolicyExecutions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  executions.[N].id
    integer    记录ID
  executions.[N].policy_id
    integer    策略ID
  executions.[N].status
    string    状态
  executions.[N].status_text
    string    状态详情
  executions.[N].total
    integer    总数
  executions.[N].failed
    integer    失败数
  executions.[N].succeed
    integer    成功数
  executions.[N].in_progress
    integer    进行中的数量
  executions.[N].stopped
    integer    停止数
  executions.[N].trigger
    string    触发类型
  executions.[N].created_at
    string    创建时间
  executions.[N].updated_at
    string    更新时间
  total
    integer    执行记录总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "executions": [
    {
      "created_at": "2020-12-03T12:21:38.51851Z",
      "failed": 0,
      "id": 114204,
      "in_progress": 0,
      "policy_id": 12,
      "status": "Failed",
      "status_text": "failed to fetch artifacts",
      "stopped": 0,
      "succeed": 0,
      "total": 0,
      "trigger": "manual",
      "updated_at": "0001-01-01T00:00:00Z"
    }
  ],
  "total": 10
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
