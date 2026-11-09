# UpdatePolicyAssignment

更新用户的合规规则

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}`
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
  --name
    required    string    body    规则名字
  --custom_policy.auth_type
    optional    string    body    自定义合规规则调用function方式
  --custom_policy.auth_value.{*}
    optional    object    body    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权RMS调用FunctionGraph接口的委托名称
  --custom_policy.function_urn
    optional    string    body    自定义函数的urn
  --description
    optional    string    body    规则描述
  --parameters.{*}.value
    optional    object    body    规则参数值
  --period
    optional    string    body    触发周期值，可选值：One_Hour, Three_Hours, Six_Hours, Twelve_Hours, TwentyFour_Hours
  --policy_assignment_type
    optional    string    body    规则类型，包括预定义合规规则(builtin)和用户自定义合规规则(custom)
  --policy_definition_id
    optional    string    body    策略定义ID
  --policy_filter.region_id
    optional    string    body    区域ID
  --policy_filter.resource_id
    optional    string    body    资源ID
  --policy_filter.resource_provider
    optional    string    body    云服务名称
  --policy_filter.resource_type
    optional    string    body    资源类型
  --policy_filter.tag_key
    optional    string    body    标签键
  --policy_filter.tag_value
    optional    string    body    标签值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RMS UpdatePolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RMS UpdatePolicyAssignment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "custom_policy": {
      "auth_type": "agency",
      "auth_value": {
        "{*}": "value"
      },
      "function_urn": "string"
    },
    "description": "string",
    "name": "string",
    "parameters": {
      "{*}": {
        "value": {}
      }
    },
    "period": "One_Hour",
    "policy_assignment_type": "builtin",
    "policy_definition_id": "string",
    "policy_filter": {
      "region_id": "string",
      "resource_id": "string",
      "resource_provider": "string",
      "resource_type": "string",
      "tag_key": "string",
      "tag_value": "string"
    }
  },
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RMS UpdatePolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_assignment_type
    string    规则类型，包括预定义合规规则(builtin)和用户自定义合规规则(custom)
  id
    string    规则ID
  name
    string    规则名字
  description
    string    规则描述
  policy_filter.region_id
    string    区域ID
  policy_filter.resource_provider
    string    云服务名称
  policy_filter.resource_type
    string    资源类型
  policy_filter.resource_id
    string    资源ID
  policy_filter.tag_key
    string    标签键
  policy_filter.tag_value
    string    标签值
  period
    string    触发周期值，可选值：One_Hour, Three_Hours, Six_Hours, Twelve_Hours, TwentyFour_Hours
  state
    string    规则状态
  created
    string    规则创建时间
  updated
    string    规则更新时间
  policy_definition_id
    string    规则的策略ID
  custom_policy.function_urn
    string    自定义函数的urn
  custom_policy.auth_type
    string    自定义合规规则调用function方式
  custom_policy.auth_value.{*}
    object    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权RMS调用FunctionGraph接口的委托名称
  parameters.{*}.value
    object    规则参数值
  created_by
    string    规则的创建者
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "2020-11-20T07:03:00",
  "description": "云硬盘未挂载给任何云服务器，视为“不合规”",
  "id": "5fb76a240f2daf0b9662a04d",
  "name": "volume-inuse-check",
  "parameters": {},
  "policy_definition_id": "5fa36558aa1e6afc05a3d0a7",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": "evs",
    "resource_type": "volumes",
    "tag_key": null,
    "tag_value": null
  },
  "state": "Enabled",
  "updated": "2020-11-20T07:03:00"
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
