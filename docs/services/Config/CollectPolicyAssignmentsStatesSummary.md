# CollectPolicyAssignmentsStatesSummary

根据规则ID查询此规则的合规总结

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}/policy-states/summary`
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
  --resource_name
    optional    string    query    资源名称
```

## 请求示例

```bash
hcloud Config CollectPolicyAssignmentsStatesSummary --cli-profile=profileName --domain_id=value --policy_assignment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  compliance_state
    string    规则合规状态
  policy_assignment.policy_assignment_type
    string    规则类型，包括预定义合规规则(builtin)和用户自定义合规规则(custom)
  policy_assignment.id
    string    规则ID
  policy_assignment.name
    string    规则名字
  policy_assignment.description
    string    规则描述
  policy_assignment.policy_filter.region_id
    string    区域ID
  policy_assignment.policy_filter.resource_provider
    string    云服务名称
  policy_assignment.policy_filter.resource_type
    string    资源类型
  policy_assignment.policy_filter.resource_id
    string    资源ID
  policy_assignment.policy_filter.tag_key
    string    标签键
  policy_assignment.policy_filter.tag_value
    string    标签值
  policy_assignment.policy_filter_v2.region_ids.[N]
    array<string>    区域ID
  policy_assignment.policy_filter_v2.resource_types.[N]
    array<string>    云服务类型，例如iam.users
  policy_assignment.policy_filter_v2.resource_ids.[N]
    array<string>    资源ID
  policy_assignment.policy_filter_v2.tag_key_logic
    string    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_assignment.policy_filter_v2.tags.[N].key
    string    标签key
  policy_assignment.policy_filter_v2.tags.[N].values.[N]
    array<string>    标签值
  policy_assignment.policy_filter_v2.exclude_tag_key_logic
    string    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_assignment.policy_filter_v2.exclude_tags.[N].key
    string    标签key
  policy_assignment.policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    标签值
  policy_assignment.period
    string    触发周期值，可选值：One_Hour, Three_Hours, Six_Hours, Twelve_Hours, TwentyFour_Hours
  policy_assignment.state
    string    规则状态
  policy_assignment.created
    string    规则创建时间
  policy_assignment.updated
    string    规则更新时间
  policy_assignment.policy_definition_id
    string    规则的策略ID
  policy_assignment.custom_policy.function_urn
    string    自定义函数的urn
  policy_assignment.custom_policy.auth_type
    string    自定义合规规则调用function方式
  policy_assignment.custom_policy.auth_value.{*}
    object    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权Config调用FunctionGraph接口的委托名称
  policy_assignment.parameters.{*}.value
    object    规则参数值
  policy_assignment.tags.[N].key
    string    键。最大长度128个unicode字符。 key符合3.1 KEY字符集规范。
  policy_assignment.tags.[N].value
    string    值。每个值最大长度255个unicode字符。value符合3.2 VALUE字符集规范。
  policy_assignment.created_by
    string    规则的创建者
  policy_assignment.target_type
    string    合规规则修正方式。
  policy_assignment.target_id
    string    修正执行的目标id。
  results.resource_details.compliant_count
    integer    合规数量
  results.resource_details.non_compliant_count
    integer    不合规数量
  results.assignment_details.compliant_count
    integer    合规数量
  results.assignment_details.non_compliant_count
    integer    不合规数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "compliance_state": "NonCompliant",
  "policy_assignment": {
    "created": "2025-06-17T07:49:38.717Z",
    "created_by": "ServiceLinkedAgencyForRMSConforms",
    "custom_policy": null,
    "description": "配置变更：帐号下的所有CTS追踪器未追踪指定的OBS桶，视为“不合规”",
    "id": "68511e12374e70675172b9c1",
    "name": "cts-obs-bucket-track2-Q2E4Mw",
    "parameters": {
      "trackBucket": {
        "value": "rms"
      }
    },
    "period": "TwentyFour_Hours",
    "policy_assignment_type": "builtin",
    "policy_definition_id": "77982d0e4e8954e37d0f6919",
    "policy_filter": {
      "region_id": null,
      "resource_id": null,
      "resource_provider": null,
      "resource_type": null,
      "tag_key": null,
      "tag_value": null
    },
    "policy_filter_v2": null,
    "state": "Enabled",
    "tags": [
      {
        "key": "AAA",
        "value": "AAA"
      }
    ],
    "target_id": null,
    "target_type": null,
    "updated": "2025-06-17T07:49:38.717Z"
  },
  "results": {
    "assignment_details": null,
    "resource_details": {
      "compliant_count": 0,
      "non_compliant_count": 1
    }
  }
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
