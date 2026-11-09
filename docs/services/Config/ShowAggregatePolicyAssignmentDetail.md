# ShowAggregatePolicyAssignmentDetail

返回指定聚合合规规则详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`POST /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregate-data/policy-assignment/detail`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --account_id
    required    string    body    租户ID
  --aggregator_id
    required    string    body    资源聚合器ID
  --policy_assignment_id
    required    string    body    合规规则ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowAggregatePolicyAssignmentDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "account_id": "string",
    "aggregator_id": "string",
    "policy_assignment_id": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowAggregatePolicyAssignmentDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  aggregator_name
    string    聚合器规则的聚合器名称
  policy_assignment_type
    string    规则所有方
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
  policy_filter_v2.region_ids.[N]
    array<string>    区域ID
  policy_filter_v2.resource_types.[N]
    array<string>    云服务类型，例如iam.users
  policy_filter_v2.resource_ids.[N]
    array<string>    资源ID
  policy_filter_v2.tag_key_logic
    string    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_filter_v2.tags.[N].key
    string    标签key
  policy_filter_v2.tags.[N].values.[N]
    array<string>    标签值
  policy_filter_v2.exclude_tag_key_logic
    string    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_filter_v2.exclude_tags.[N].key
    string    标签key
  policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    标签值
  period
    string    触发周期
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
    object    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权Config调用FunctionGraph接口的委托名称
  parameters.{*}.value
    object    规则参数值
  tags.[N].key
    string    键。最大长度128个unicode字符。 key符合3.1 KEY字符集规范。
  tags.[N].value
    string    值。每个值最大长度255个unicode字符。value符合3.2 VALUE字符集规范。
  created_by
    string    规则的创建者
  target_type
    string    合规规则修正方式。
  target_id
    string    修正执行的目标urn。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "aggregator_name": "aggregator",
  "created": "2023-04-03T06:40:12.846Z",
  "created_by": "customer",
  "description": "指定一个标签，不具有此标签的资源，视为“不合规”",
  "id": "64104fff86952b3af614cabb",
  "name": "required-tag-check",
  "period": null,
  "policy_assignment_type": "builtin",
  "policy_definition_id": "5fa9f89b6eed194ccb2c04db",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": null,
    "resource_type": null,
    "tag_key": null,
    "tag_value": null
  },
  "state": "Enabled",
  "tags": [
    {
      "key": "tagkey",
      "value": "tagValue"
    }
  ],
  "updated": "2023-04-03T06:40:12.846Z"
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
