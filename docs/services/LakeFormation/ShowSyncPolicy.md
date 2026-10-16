# ShowSyncPolicy

获取同步权限策略

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/policies/policy`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    instance id
  --is_return_policy_data
    optional    boolean    query    isReturnPolicyData
  --last_known_version
    optional    integer    query    lastKnownVersion
  --supports_policy_deltas
    optional    boolean    query    supportsPolicyDeltas
```

## 请求示例

1. 执行 `hcloud LakeFormation ShowSyncPolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ShowSyncPolicy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "is_return_policy_data": true,
    "last_known_version": 1,
    "supports_policy_deltas": true
  }
}
```

```bash
hcloud LakeFormation ShowSyncPolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policy_version
    integer    策略版本
  policy_updateTime
    string    策略更新时间
  policies.[N].allow_exceptions.[N].accesses.[N].is_allowed
    boolean    是否允许
  policies.[N].allow_exceptions.[N].accesses.[N].type
    string    类型
  policies.[N].allow_exceptions.[N].conditions.[N].type
    string    条件类型
  policies.[N].allow_exceptions.[N].conditions.[N].values.[N]
    array<string>    条件值
  policies.[N].allow_exceptions.[N].delegate_admin
    boolean    是否传递
  policies.[N].allow_exceptions.[N].groups.[N]
    array<string>    组
  policies.[N].allow_exceptions.[N].roles.[N]
    array<string>    角色
  policies.[N].allow_exceptions.[N].users.[N]
    array<string>    用户
  policies.[N].conditions.[N].type
    string    条件类型
  policies.[N].conditions.[N].values.[N]
    array<string>    条件值
  policies.[N].create_time
    string    创建时间
  policies.[N].created_by
    string    创建者
  policies.[N].data_mask_policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policies.[N].data_mask_policy_items.[N].accesses.[N].type
    string    类型
  policies.[N].data_mask_policy_items.[N].conditions.[N].type
    string    条件类型
  policies.[N].data_mask_policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policies.[N].data_mask_policy_items.[N].data_mask_info.condition_expr
    string    条件表达式
  policies.[N].data_mask_policy_items.[N].data_mask_info.data_mask_type
    string    列掩码类型
  policies.[N].data_mask_policy_items.[N].data_mask_info.value_expr
    string    列掩码表达式
  policies.[N].data_mask_policy_items.[N].delegate_admin
    boolean    是否支持传递
  policies.[N].data_mask_policy_items.[N].groups.[N]
    array<string>    用户组
  policies.[N].data_mask_policy_items.[N].roles.[N]
    array<string>    角色
  policies.[N].data_mask_policy_items.[N].users.[N]
    array<string>    用户
  policies.[N].deny_exceptions.[N].accesses.[N].is_allowed
    boolean    是否允许
  policies.[N].deny_exceptions.[N].accesses.[N].type
    string    类型
  policies.[N].deny_exceptions.[N].conditions.[N].type
    string    条件类型
  policies.[N].deny_exceptions.[N].conditions.[N].values.[N]
    array<string>    条件值
  policies.[N].deny_exceptions.[N].delegate_admin
    boolean    是否传递
  policies.[N].deny_exceptions.[N].groups.[N]
    array<string>    组
  policies.[N].deny_exceptions.[N].roles.[N]
    array<string>    角色
  policies.[N].deny_exceptions.[N].users.[N]
    array<string>    用户
  policies.[N].deny_policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policies.[N].deny_policy_items.[N].accesses.[N].type
    string    类型
  policies.[N].deny_policy_items.[N].conditions.[N].type
    string    条件类型
  policies.[N].deny_policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policies.[N].deny_policy_items.[N].delegate_admin
    boolean    是否传递
  policies.[N].deny_policy_items.[N].groups.[N]
    array<string>    组
  policies.[N].deny_policy_items.[N].roles.[N]
    array<string>    角色
  policies.[N].deny_policy_items.[N].users.[N]
    array<string>    用户
  policies.[N].description
    string    描述
  policies.[N].guid
    string    唯一guid
  policies.[N].id
    integer    主键
  policies.[N].is_audit_enabled
    boolean    是否支持审计
  policies.[N].is_default_policy
    boolean    是否默认策略
  policies.[N].is_deny_all_else
    boolean    是否拒绝所有
  policies.[N].is_enabled
    boolean    是否启动
  policies.[N].name
    string    名
  policies.[N].options
    object    选项
  policies.[N].policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policies.[N].policy_items.[N].accesses.[N].type
    string    类型
  policies.[N].policy_items.[N].conditions.[N].type
    string    条件类型
  policies.[N].policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policies.[N].policy_items.[N].delegate_admin
    boolean    是否传递
  policies.[N].policy_items.[N].groups.[N]
    array<string>    组
  policies.[N].policy_items.[N].roles.[N]
    array<string>    角色
  policies.[N].policy_items.[N].users.[N]
    array<string>    用户
  policies.[N].policy_labels.[N]
    array<string>    策略便签
  policies.[N].policy_priority
    integer    策略优先级
  policies.[N].policy_type
    integer    策略类型
  policies.[N].resource_signature
    string    资源签名
  policies.[N].resources.{*}.is_excludes
    boolean    是否排除
  policies.[N].resources.{*}.is_recursive
    boolean    是否递归
  policies.[N].resources.{*}.values.[N]
    array<string>    值
  policies.[N].row_filter_policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policies.[N].row_filter_policy_items.[N].accesses.[N].type
    string    类型
  policies.[N].row_filter_policy_items.[N].conditions.[N].type
    string    条件类型
  policies.[N].row_filter_policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policies.[N].row_filter_policy_items.[N].delegate_admin
    boolean    是否传递
  policies.[N].row_filter_policy_items.[N].groups.[N]
    array<string>    组
  policies.[N].row_filter_policy_items.[N].roles.[N]
    array<string>    角色
  policies.[N].row_filter_policy_items.[N].row_filter_info.filter_expr
    string    行过滤表达式
  policies.[N].row_filter_policy_items.[N].users.[N]
    array<string>    用户
  policies.[N].service
    string    服务
  policies.[N].service_type
    string    服务类型
  policies.[N].update_time
    string    更新时间
  policies.[N].updated_by
    string    更新者
  policies.[N].validity_schedules.[N].end_time
    string    end时间
  policies.[N].validity_schedules.[N].recurrences.[N].interval.days
    integer    日
  policies.[N].validity_schedules.[N].recurrences.[N].interval.hours
    integer    时
  policies.[N].validity_schedules.[N].recurrences.[N].interval.minutes
    integer    分
  policies.[N].validity_schedules.[N].recurrences.[N].schedule.day_of_month
    string    日期按月
  policies.[N].validity_schedules.[N].recurrences.[N].schedule.day_of_week
    string    日期按星期
  policies.[N].validity_schedules.[N].recurrences.[N].schedule.hour
    string    时
  policies.[N].validity_schedules.[N].recurrences.[N].schedule.minute
    string    分
  policies.[N].validity_schedules.[N].recurrences.[N].schedule.month
    string    月
  policies.[N].validity_schedules.[N].recurrences.[N].schedule.year
    string    年
  policies.[N].validity_schedules.[N].start_time
    string    开始时间
  policies.[N].validity_schedules.[N].time_zone
    string    时间域
  policies.[N].version
    integer    版本
  policies.[N].zone_name
    string    域
  policy_deltas.[N].policy.allow_exceptions.[N].accesses.[N].is_allowed
    boolean    是否允许
  policy_deltas.[N].policy.allow_exceptions.[N].accesses.[N].type
    string    类型
  policy_deltas.[N].policy.allow_exceptions.[N].conditions.[N].type
    string    条件类型
  policy_deltas.[N].policy.allow_exceptions.[N].conditions.[N].values.[N]
    array<string>    条件值
  policy_deltas.[N].policy.allow_exceptions.[N].delegate_admin
    boolean    是否传递
  policy_deltas.[N].policy.allow_exceptions.[N].groups.[N]
    array<string>    组
  policy_deltas.[N].policy.allow_exceptions.[N].roles.[N]
    array<string>    角色
  policy_deltas.[N].policy.allow_exceptions.[N].users.[N]
    array<string>    用户
  policy_deltas.[N].policy.conditions.[N].type
    string    条件类型
  policy_deltas.[N].policy.conditions.[N].values.[N]
    array<string>    条件值
  policy_deltas.[N].policy.create_time
    string    创建时间
  policy_deltas.[N].policy.created_by
    string    创建者
  policy_deltas.[N].policy.data_mask_policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policy_deltas.[N].policy.data_mask_policy_items.[N].accesses.[N].type
    string    类型
  policy_deltas.[N].policy.data_mask_policy_items.[N].conditions.[N].type
    string    条件类型
  policy_deltas.[N].policy.data_mask_policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policy_deltas.[N].policy.data_mask_policy_items.[N].data_mask_info.condition_expr
    string    条件表达式
  policy_deltas.[N].policy.data_mask_policy_items.[N].data_mask_info.data_mask_type
    string    列掩码类型
  policy_deltas.[N].policy.data_mask_policy_items.[N].data_mask_info.value_expr
    string    列掩码表达式
  policy_deltas.[N].policy.data_mask_policy_items.[N].delegate_admin
    boolean    是否支持传递
  policy_deltas.[N].policy.data_mask_policy_items.[N].groups.[N]
    array<string>    用户组
  policy_deltas.[N].policy.data_mask_policy_items.[N].roles.[N]
    array<string>    角色
  policy_deltas.[N].policy.data_mask_policy_items.[N].users.[N]
    array<string>    用户
  policy_deltas.[N].policy.deny_exceptions.[N].accesses.[N].is_allowed
    boolean    是否允许
  policy_deltas.[N].policy.deny_exceptions.[N].accesses.[N].type
    string    类型
  policy_deltas.[N].policy.deny_exceptions.[N].conditions.[N].type
    string    条件类型
  policy_deltas.[N].policy.deny_exceptions.[N].conditions.[N].values.[N]
    array<string>    条件值
  policy_deltas.[N].policy.deny_exceptions.[N].delegate_admin
    boolean    是否传递
  policy_deltas.[N].policy.deny_exceptions.[N].groups.[N]
    array<string>    组
  policy_deltas.[N].policy.deny_exceptions.[N].roles.[N]
    array<string>    角色
  policy_deltas.[N].policy.deny_exceptions.[N].users.[N]
    array<string>    用户
  policy_deltas.[N].policy.deny_policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policy_deltas.[N].policy.deny_policy_items.[N].accesses.[N].type
    string    类型
  policy_deltas.[N].policy.deny_policy_items.[N].conditions.[N].type
    string    条件类型
  policy_deltas.[N].policy.deny_policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policy_deltas.[N].policy.deny_policy_items.[N].delegate_admin
    boolean    是否传递
  policy_deltas.[N].policy.deny_policy_items.[N].groups.[N]
    array<string>    组
  policy_deltas.[N].policy.deny_policy_items.[N].roles.[N]
    array<string>    角色
  policy_deltas.[N].policy.deny_policy_items.[N].users.[N]
    array<string>    用户
  policy_deltas.[N].policy.description
    string    描述
  policy_deltas.[N].policy.guid
    string    唯一guid
  policy_deltas.[N].policy.id
    integer    主键
  policy_deltas.[N].policy.is_audit_enabled
    boolean    是否支持审计
  policy_deltas.[N].policy.is_default_policy
    boolean    是否默认策略
  policy_deltas.[N].policy.is_deny_all_else
    boolean    是否拒绝所有
  policy_deltas.[N].policy.is_enabled
    boolean    是否启动
  policy_deltas.[N].policy.name
    string    名
  policy_deltas.[N].policy.options
    object    选项
  policy_deltas.[N].policy.policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policy_deltas.[N].policy.policy_items.[N].accesses.[N].type
    string    类型
  policy_deltas.[N].policy.policy_items.[N].conditions.[N].type
    string    条件类型
  policy_deltas.[N].policy.policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policy_deltas.[N].policy.policy_items.[N].delegate_admin
    boolean    是否传递
  policy_deltas.[N].policy.policy_items.[N].groups.[N]
    array<string>    组
  policy_deltas.[N].policy.policy_items.[N].roles.[N]
    array<string>    角色
  policy_deltas.[N].policy.policy_items.[N].users.[N]
    array<string>    用户
  policy_deltas.[N].policy.policy_labels.[N]
    array<string>    策略便签
  policy_deltas.[N].policy.policy_priority
    integer    策略优先级
  policy_deltas.[N].policy.policy_type
    integer    策略类型
  policy_deltas.[N].policy.resource_signature
    string    资源签名
  policy_deltas.[N].policy.resources.{*}.is_excludes
    boolean    是否排除
  policy_deltas.[N].policy.resources.{*}.is_recursive
    boolean    是否递归
  policy_deltas.[N].policy.resources.{*}.values.[N]
    array<string>    值
  policy_deltas.[N].policy.row_filter_policy_items.[N].accesses.[N].is_allowed
    boolean    是否允许
  policy_deltas.[N].policy.row_filter_policy_items.[N].accesses.[N].type
    string    类型
  policy_deltas.[N].policy.row_filter_policy_items.[N].conditions.[N].type
    string    条件类型
  policy_deltas.[N].policy.row_filter_policy_items.[N].conditions.[N].values.[N]
    array<string>    条件值
  policy_deltas.[N].policy.row_filter_policy_items.[N].delegate_admin
    boolean    是否传递
  policy_deltas.[N].policy.row_filter_policy_items.[N].groups.[N]
    array<string>    组
  policy_deltas.[N].policy.row_filter_policy_items.[N].roles.[N]
    array<string>    角色
  policy_deltas.[N].policy.row_filter_policy_items.[N].row_filter_info.filter_expr
    string    行过滤表达式
  policy_deltas.[N].policy.row_filter_policy_items.[N].users.[N]
    array<string>    用户
  policy_deltas.[N].policy.service
    string    服务
  policy_deltas.[N].policy.service_type
    string    服务类型
  policy_deltas.[N].policy.update_time
    string    更新时间
  policy_deltas.[N].policy.updated_by
    string    更新者
  policy_deltas.[N].policy.validity_schedules.[N].end_time
    string    end时间
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].interval.days
    integer    日
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].interval.hours
    integer    时
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].interval.minutes
    integer    分
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].schedule.day_of_month
    string    日期按月
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].schedule.day_of_week
    string    日期按星期
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].schedule.hour
    string    时
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].schedule.minute
    string    分
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].schedule.month
    string    月
  policy_deltas.[N].policy.validity_schedules.[N].recurrences.[N].schedule.year
    string    年
  policy_deltas.[N].policy.validity_schedules.[N].start_time
    string    开始时间
  policy_deltas.[N].policy.validity_schedules.[N].time_zone
    string    时间域
  policy_deltas.[N].policy.version
    integer    版本
  policy_deltas.[N].policy.zone_name
    string    域
  policy_deltas.[N].change_type
    integer    变更类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"/"
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": "403",
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
