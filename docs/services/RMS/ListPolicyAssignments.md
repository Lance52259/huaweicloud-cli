# ListPolicyAssignments

列出用户的合规规则

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
```

## 请求示例

```bash
hcloud RMS ListPolicyAssignments --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].policy_assignment_type
    string    规则类型，包括预定义合规规则(builtin)和用户自定义合规规则(custom)
  value.[N].id
    string    规则ID
  value.[N].name
    string    规则名字
  value.[N].description
    string    规则描述
  value.[N].policy_filter.region_id
    string    区域ID
  value.[N].policy_filter.resource_provider
    string    云服务名称
  value.[N].policy_filter.resource_type
    string    资源类型
  value.[N].policy_filter.resource_id
    string    资源ID
  value.[N].policy_filter.tag_key
    string    标签键
  value.[N].policy_filter.tag_value
    string    标签值
  value.[N].period
    string    触发周期值，可选值：One_Hour, Three_Hours, Six_Hours, Twelve_Hours, TwentyFour_Hours
  value.[N].state
    string    规则状态
  value.[N].created
    string    规则创建时间
  value.[N].updated
    string    规则更新时间
  value.[N].policy_definition_id
    string    规则的策略ID
  value.[N].custom_policy.function_urn
    string    自定义函数的urn
  value.[N].custom_policy.auth_type
    string    自定义合规规则调用function方式
  value.[N].custom_policy.auth_value.{*}
    object    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权RMS调用FunctionGraph接口的委托名称
  value.[N].parameters.{*}.value
    object    规则参数值
  value.[N].created_by
    string    规则的创建者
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
