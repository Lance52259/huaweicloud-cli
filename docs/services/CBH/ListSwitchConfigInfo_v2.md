# ListSwitchConfigInfo

获取当前版本的开关控制信息列表。

- 云服务：CBH（CBH）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/cbs/feature/config`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
```

## 请求示例

```bash
hcloud CBH ListSwitchConfigInfo/v2 --cli-profile=profileName --project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  switch_info.is_support_unibuy
    boolean    是否支持unibuy。
    - true：是
    - false：否
  switch_info.is_support_float_ipv6
    boolean    是否支持浮动IPv6。
    - true：是
    - false：否
  switch_info.is_support_admin_login
    boolean    是否支持管理员登录。
    - true：是
    - false：否
  switch_info.is_support_update_ha
    boolean    是否支持更新HA。
    - true：是
    - false：否
  switch_info.is_support_tms
    boolean    是否支持TMS。
    - true：是
    - false：否
  switch_info.is_support_eps
    boolean    是否支持EPS。
    - true：是
    - false：否
  switch_info.is_support_iam_login
    boolean    是否支持IAM登录。
    - true：是
    - false：否
  switch_info.is_support_ipv6
    boolean    是否支持IPv6。
    - true：是
    - false：否
  switch_info.is_support_ha
    boolean    是否支持HA。
    - true：是
    - false：否
  switch_info.is_support_reset
    boolean    是否支持重置。
    - true：是
    - false：否
  switch_info.is_support_upgrade_instance
    boolean    是否支持升级实例。
    - true：是
    - false：否
  switch_info.is_support_change_security_group
    boolean    是否支持更改安全组。
    - true：是
    - false：否
  switch_info.is_support_manually_ip
    boolean    是否支持手动IP。
    - true：是
    - false：否
  switch_info.is_support_capacity_expantion
    boolean    是否支持容量扩展。
    - true：是
    - false：否
  switch_info.is_support_ha_expantion
    boolean    是否支持HA扩展。
    - true：是
    - false：否
  switch_info.is_support_agency_authorize
    boolean    是否支持代理授权。
    - true：是
    - false：否
  switch_info.is_support_change_vpc
    boolean    是否支持更改VPC。
    - true：是
    - false：否
  switch_info.is_support_cluster
    boolean    是否支持集群。
    - true：是
    - false：否
  switch_info.is_support_ondemand
    boolean    是否支持按需。
    - true：是
    - false：否
  switch_info.is_support_period
    boolean    是否支持周期。
    - true：是
    - false：否
  version_info.require_eip
    string    支持EIP的实例版本。
  version_info.iam_login
    string    支持IAM登录的实例版本。
  version_info.admin_login
    string    支持管理员登录的实例版本。
  version_info.float_ipv6
    string    支持浮动IPv6的实例版本。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"switch_info:\n   is_support_unibuy: false\n   is_support_float_ipv6: true\n   is_support_admin_login: true\n   is_support_update_ha: true\n   is_support_tms: true\n   is_support_eps: true\n   is_support_iam_login: true\n   is_support_ipv6: true\n   is_support_ha: true\n   is_support_reset: true\n   is_support_upgrade_instance: true\n   is_support_change_security_group: true\n   is_support_manually_ip: true\n   is_support_capacity_expantion: true\n   is_support_ha_expantion: true\n   is_support_agency_authorize: true\n   is_support_change_vpc: true\n   is_support_cluster: true\n   is_support_ondemand: false\n   is_support_period: true\nversion_info:\n   require_eip: 3.3.2.0\n   iam_login: 3.3.44.0\n   admin_login: 3.3.52.1\n   float_ipv6: 3.3.56.0"
```
### 错误响应示例（HTTP 400）

```json
{
  "description": "请求参数错误。",
  "error_code": 400
}
```
### 错误响应示例（HTTP 401）

```json
{
  "description": "校验TOKEN失败",
  "error_code": 401
}
```
### 错误响应示例（HTTP 403）

```json
{
  "description": "租户无权限操作",
  "error_code": 403
}
```
### 错误响应示例（HTTP 404）

```json
{
  "description": "没有找到CBH资源",
  "error_code": 404
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
