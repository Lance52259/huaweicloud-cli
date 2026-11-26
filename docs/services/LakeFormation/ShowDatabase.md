# ShowDatabase

获取数据库。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名字
  --database_name
    required    string    path    数据库名字
  --instance_id
    required    string    path    实例Id
```

## 请求示例

```bash
hcloud LakeFormation ShowDatabase --cli-profile=profileName --project_id=value --catalog_name=value --database_name=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  catalog_name
    string    catalog名称
  database_name
    string    数据库名称
  owner
    string    数据库所有者
  owner_type
    string    所有者类型,USER-用户,GROUP-组,ROLE-角色
  owner_auth_source_type
    string    所有者授权来源类型,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  description
    string    数据库描述信息
  location
    string    数据库路径地址。例如obs://location/uri/
  parameters.{*}
    string    参数信息
  table_location_list.[N]
    array<string>    路径地址。例如obs://location/uri/
  function_location_list.[N]
    array<string>    路径地址。例如obs://location/uri/
  access_policy_source
    string    权限策略来源。可选值为：lakeformation、ranger、hive。
  catalog_id
    string    catalogID。
  connection_name
    string    连接名称。
  data_statistic_enable
    boolean    数据概况统计开关。默认状态为关，若要开启database下table的数据概况统计，需要先打开database的数据概况开关。database此开关开启后，database下所有table都会默认开启此开关
  database_id
    string    数据库ID。
  database_status
    integer    数据库状态：0表示正常，1表示删除中，2表示已删除，3表示恢复中，4表示清除中。
  database_type
    string    数据库类型：MANAGED_DATABASE内置数据库、FOREIGN_DATABASE外置数据库。
  external_database_id
    string    用户端数据库id，创建时指定，不可修改。
  permission_connection_name
    string    权限连接名称。绑定后由该权限连接代理鉴权。为空时保留原权限连接。
  update_time
    string    数据库元数据最后一次修改时间。
  version_id
    string    版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_name": "hive",
  "database_name": "policy_test",
  "description": "",
  "location": "obs://lakeformation/test",
  "owner": "lakeformation",
  "owner_type": "USER",
  "parameters": {}
}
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
