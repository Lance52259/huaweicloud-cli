# ListRemediationExecutionStatuses

查询合规规则修正执行结果详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/remediation-execution-statuses`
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
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --resource_id
    optional    string    query    资源ID
  --resource_name
    optional    string    query    资源名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ListRemediationExecutionStatuses --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListRemediationExecutionStatuses --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "resource_id": "value",
    "resource_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ListRemediationExecutionStatuses --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].automatic
    boolean    是否为自动修正。
  value.[N].resource_id
    string    资源ID。
  value.[N].resource_name
    string    资源名称。
  value.[N].resource_provider
    string    云服务名称。
  value.[N].resource_type
    string    资源类型。
  value.[N].invocation_time
    string    补救执行的开始时间。
  value.[N].state
    string    合规规则修正执行的状态。
  value.[N].message
    string    合规规则修正执行的信息。
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "value": [
    {
      "automatic": false,
      "invocation_time": "2024-01-17T09:39:19Z",
      "message": "You do not have the permission to invoke functionGraph.",
      "resource_id": "id-001",
      "resource_provider": "iam",
      "resource_type": "users",
      "state": "FAILED"
    }
  ]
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
