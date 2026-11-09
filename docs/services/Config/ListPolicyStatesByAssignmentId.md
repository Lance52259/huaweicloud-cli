# ListPolicyStatesByAssignmentId

根据规则ID查询所有的合规结果

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/policy-states`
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
  --compliance_state
    optional    string    query    合规状态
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

执行 `hcloud Config ListPolicyStatesByAssignmentId --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListPolicyStatesByAssignmentId --skeleton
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
    "compliance_state": "value",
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
hcloud Config ListPolicyStatesByAssignmentId --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].domain_id
    string    用户ID
  value.[N].region_id
    string    资源区域ID
  value.[N].resource_id
    string    资源ID
  value.[N].resource_name
    string    资源名称
  value.[N].resource_provider
    string    云服务名称
  value.[N].resource_type
    string    资源类型
  value.[N].trigger_type
    string    触发器类型，可选值：resource, period
  value.[N].compliance_state
    string    合规状态
  value.[N].policy_assignment_id
    string    规则ID
  value.[N].policy_assignment_name
    string    规则名称
  value.[N].policy_definition_id
    string    策略ID
  value.[N].evaluation_time
    string    合规状态评估时间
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
      "compliance_state": "NonCompliant",
      "domain_id": "059b5c937100d3e40ff0c00a7675a0a0",
      "evaluation_time": 1605776482523,
      "id": "5fb63462251974211b3e55ac",
      "policy_assignment_id": "5fb618a726a24c53767fa049",
      "policy_assignment_name": "policy-assignment-test1",
      "policy_definition_id": "5fa265c0aa1e6afc05a0ff07",
      "region_id": "cn-north-4",
      "resource_id": "010d95bd-87cd-4f22-ac00-db7fba7d927e",
      "resource_name": "ecs-cc-image-test1",
      "resource_provider": "ecs",
      "resource_type": "cloudservers"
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
