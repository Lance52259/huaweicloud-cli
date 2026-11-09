# UpdatePolicyState

更新用户自定义合规规则的合规评估结果

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/policy-states`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --compliance_state
    required    string    body    合规状态
  --evaluation_hash
    required    string    body    评估校验码
  --evaluation_time
    required    string    body    合规状态评估时间
  --policy_assignment_id
    required    string    body    规则ID
  --trigger_type
    required    string    body    触发器类型
  --policy_assignment_name
    optional    string    body    规则名称
  --policy_resource.domain_id
    optional    string    body    资源所属用户ID
  --policy_resource.region_id
    optional    string    body    区域id
  --policy_resource.resource_id
    optional    string    body    资源id
  --policy_resource.resource_name
    optional    string    body    资源名称
  --policy_resource.resource_provider
    optional    string    body    云服务名称
  --policy_resource.resource_type
    optional    string    body    资源类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config UpdatePolicyState --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config UpdatePolicyState --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "compliance_state": "NonCompliant",
    "evaluation_hash": "string",
    "evaluation_time": "string",
    "policy_assignment_id": "string",
    "policy_assignment_name": "string",
    "policy_resource": {
      "domain_id": "string",
      "region_id": "string",
      "resource_id": "string",
      "resource_name": "string",
      "resource_provider": "string",
      "resource_type": "string"
    },
    "trigger_type": "resource"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config UpdatePolicyState --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  domain_id
    string    用户ID
  region_id
    string    资源区域ID
  resource_id
    string    资源ID
  resource_name
    string    资源名称
  resource_provider
    string    云服务名称
  resource_type
    string    资源类型
  trigger_type
    string    触发器类型，可选值：resource, period
  compliance_state
    string    合规状态
  policy_assignment_id
    string    规则ID
  policy_assignment_name
    string    规则名称
  policy_definition_id
    string    策略ID
  evaluation_time
    string    合规状态评估时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compliance_state": "string",
  "domain_id": "string",
  "evaluation_time": "string",
  "policy_assignment_id": "string",
  "policy_assignment_name": "string",
  "policy_definition_id": "string",
  "region_id": "string",
  "resource_id": "string",
  "resource_name": "string",
  "resource_provider": "string",
  "resource_type": "string",
  "trigger_type": "string"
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
