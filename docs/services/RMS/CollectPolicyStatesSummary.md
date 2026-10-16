# CollectPolicyStatesSummary

查询用户的合规总结

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/policy-states/summary`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
```

## 请求示例

```bash
hcloud RMS CollectPolicyStatesSummary --cli-profile=profileName --domain_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_assignments
    array    规则合规总结列表
  policy_assignments.compliance_state
    string    规则合规状态
  policy_assignments.policy_assignment
    string    -
  policy_assignments.policy_assignment.created
    string    规则创建时间
  policy_assignments.policy_assignment.created_by
    string    规则的创建者
  policy_assignments.policy_assignment.custom_policy
    string    -
  policy_assignments.policy_assignment.custom_policy.auth_type
    string    自定义合规规则调用function方式
  policy_assignments.policy_assignment.custom_policy.auth_value
    object    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权RMS调用FunctionGraph接口的委托名称
  policy_assignments.policy_assignment.custom_policy.auth_value.{*}
    object    规则参数值。
  policy_assignments.policy_assignment.custom_policy.function_urn
    string    自定义函数的urn
  policy_assignments.policy_assignment.description
    string    规则描述
  policy_assignments.policy_assignment.id
    string    规则ID
  policy_assignments.policy_assignment.name
    string    规则名字
  policy_assignments.policy_assignment.parameters
    object    规则参数
  policy_assignments.policy_assignment.parameters.{*}
    string    -
  policy_assignments.policy_assignment.parameters.{*}.value
    object    规则参数值
  policy_assignments.policy_assignment.period
    string    触发周期值，可选值：One_Hour, Three_Hours, Six_Hours, Twelve_Hours, TwentyFour_Hours
  policy_assignments.policy_assignment.policy_assignment_type
    string    规则类型，包括预定义合规规则(builtin)和用户自定义合规规则(custom)
  policy_assignments.policy_assignment.policy_definition_id
    string    规则的策略ID
  policy_assignments.policy_assignment.policy_filter
    string    -
  policy_assignments.policy_assignment.policy_filter.region_id
    string    区域ID
  policy_assignments.policy_assignment.policy_filter.resource_id
    string    资源ID
  policy_assignments.policy_assignment.policy_filter.resource_provider
    string    云服务名称
  policy_assignments.policy_assignment.policy_filter.resource_type
    string    资源类型
  policy_assignments.policy_assignment.policy_filter.tag_key
    string    标签键
  policy_assignments.policy_assignment.policy_filter.tag_value
    string    标签值
  policy_assignments.policy_assignment.state
    string    规则状态
  policy_assignments.policy_assignment.updated
    string    规则更新时间
  policy_assignments.results
    string    -
  policy_assignments.results.assignment_details
    string    -
  policy_assignments.results.assignment_details.compliant_count
    integer    合规数量
  policy_assignments.results.assignment_details.non_compliant_count
    integer    不合规数量
  policy_assignments.results.resource_details
    string    -
  policy_assignments.results.resource_details.compliant_count
    integer    合规数量
  policy_assignments.results.resource_details.non_compliant_count
    integer    不合规数量
  results
    string    -
  results.assignment_details
    string    -
  results.assignment_details.compliant_count
    integer    合规数量
  results.assignment_details.non_compliant_count
    integer    不合规数量
  results.resource_details
    string    -
  results.resource_details.compliant_count
    integer    合规数量
  results.resource_details.non_compliant_count
    integer    不合规数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "policy_assignments": [
    {
      "compliance_state": "string",
      "policy_assignment": {
        "created": "string",
        "created_by": "string",
        "custom_policy": {
          "auth_type": "agency",
          "auth_value": {
            "{*}": {}
          },
          "function_urn": "string"
        },
        "description": "string",
        "id": "string",
        "name": "string",
        "parameters": {
          "{*}": {
            "value": {}
          }
        },
        "period": "string",
        "policy_assignment_type": "builtin",
        "policy_definition_id": "string",
        "policy_filter": {
          "region_id": "string",
          "resource_id": "string",
          "resource_provider": "string",
          "resource_type": "string",
          "tag_key": "string",
          "tag_value": "string"
        },
        "state": "string",
        "updated": "string"
      },
      "results": {
        "assignment_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        },
        "resource_details": {
          "compliant_count": 0,
          "non_compliant_count": 0
        }
      }
    }
  ],
  "results": {
    "assignment_details": {
      "compliant_count": 0,
      "non_compliant_count": 0
    },
    "resource_details": {
      "compliant_count": 0,
      "non_compliant_count": 0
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
