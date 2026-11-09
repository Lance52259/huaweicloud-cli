# ListPolicyAssignments

列出用户的合规规则

- 云服务：Config（Config）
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
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --policy_assignment_name
    optional    string    query    合规规则名称
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ListPolicyAssignments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListPolicyAssignments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "policy_assignment_name": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ListPolicyAssignments --cli-profile=profileName --cli-jsonInput=request.json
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
  value.[N].policy_filter_v2.region_ids.[N]
    array<string>    区域ID
  value.[N].policy_filter_v2.resource_types.[N]
    array<string>    云服务类型，例如iam.users
  value.[N].policy_filter_v2.resource_ids.[N]
    array<string>    资源ID
  value.[N].policy_filter_v2.tag_key_logic
    string    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  value.[N].policy_filter_v2.tags.[N].key
    string    标签key
  value.[N].policy_filter_v2.tags.[N].values.[N]
    array<string>    标签值
  value.[N].policy_filter_v2.exclude_tag_key_logic
    string    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  value.[N].policy_filter_v2.exclude_tags.[N].key
    string    标签key
  value.[N].policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    标签值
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
    object    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权Config调用FunctionGraph接口的委托名称
  value.[N].parameters.{*}.value
    object    规则参数值
  value.[N].tags.[N].key
    string    键。最大长度128个unicode字符。 key符合3.1 KEY字符集规范。
  value.[N].tags.[N].value
    string    值。每个值最大长度255个unicode字符。value符合3.2 VALUE字符集规范。
  value.[N].created_by
    string    规则的创建者
  value.[N].target_type
    string    合规规则修正方式。
  value.[N].target_id
    string    修正执行的目标id。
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
      "created_by": "custom",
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
      "tags": [
        {
          "key": "tagkey",
          "value": "tagValue"
        }
      ],
      "target_id": null,
      "target_type": null,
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
