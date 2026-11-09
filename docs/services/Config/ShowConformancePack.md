# ShowConformancePack

根据ID获取单个合规规则包。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/conformance-packs/{{conformance_pack_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --conformance_pack_id
    required    string    path    合规规则包ID。
  --domain_id
    required    string    path    帐号ID
```

## 请求示例

```bash
hcloud Config ShowConformancePack --cli-profile=profileName --conformance_pack_id=value --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    合规规则包ID。
  name
    string    合规规则包名称。
  stack_id
    string    资源栈（stack）的唯一ID。
  stack_name
    string    资源栈（stack）的名称。
  deployment_id
    string    部署ID。
  created_at
    string    合规规则包创建时间。
  updated_at
    string    合规规则包更新时间。
  template_key
    string    预定义合规规则包模板名称。
  template_uri
    string    合规规则包模板OBS地址
  agency_name
    string    委托名称
  status
    string    合规规则包部署状态。
  error_message
    string    部署或删除合规规则包错误时的错误信息
  vars_structure.[N].var_key
    string    参数名称。
  vars_structure.[N].var_value
    object    参数的值。
  created_by
    string    创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2023-02-28T09:39:19Z",
  "deployment_id": "deployment_id_1234",
  "error_message": "policy assignments exceed quota",
  "id": "a0123456789",
  "name": "conformance_pack_name-e35r",
  "stack_id": "stack-id-1234",
  "stack_name": "stack-name-1234",
  "status": "CREATE_FAILED",
  "updated_at": "2023-02-28T09:39:19Z",
  "vars_structure": [
    {
      "var_key": "test",
      "var_value": "test"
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
