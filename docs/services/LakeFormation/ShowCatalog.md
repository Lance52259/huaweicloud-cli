# ShowCatalog

获取catalog信息

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    被查询的catalog名字
  --instance_id
    required    string    path    实例ID
```

## 请求示例

```bash
hcloud LakeFormation ShowCatalog --cli-profile=profileName --project_id=value --catalog_name=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  catalog_name
    string    catalog名称
  description
    string    描述信息
  location
    string    路径地址。例如obs://location/uri/
  database_location_list.[N]
    array<string>    路径地址。例如obs://location/uri/
  owner
    string    catalog所有者。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  owner_type
    string    所有者类型,USER-用户,GROUP-组,ROLE-角色。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  owner_source
    string    所有者来源,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  catalog_id
    string    catalogID。
  create_time
    string    catalog元数据创建时间。
  type
    string    catalog类型，可选值为DEFAULT（代表默认的元数据类型）、CLICKHOUSE（代表CH类型），不设置时默认为DEFAULT。
    创建时指定，不可修改。
  update_time
    string    catalog元数据最后一次修改时间。
  version_id
    string    版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_id": "string",
  "catalog_name": "c1",
  "create_time": "string",
  "database_location_list": [
    "string"
  ],
  "description": "string",
  "location": "/location/uri/",
  "owner": "admin",
  "owner_source": "IAM",
  "owner_type": "USER",
  "type": "DEFAULT",
  "update_time": "string",
  "version_id": "6628b08a9f1c8f29a9fcc7b4"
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
