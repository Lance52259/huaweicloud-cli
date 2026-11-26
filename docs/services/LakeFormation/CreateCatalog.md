# CreateCatalog

创建catalog，会在catalog下创建默认数据库，默认数据库名称为：default

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --catalog_name
    required    string    body    catalog名称。只能包含字母、数字和下划线，且长度为1~256个字符。
  --branch_name
    optional    string    body    分支名称。只能包含字母、数字和下划线，且长度为1~32个字符。
  --database_location_list.[N]
    optional    array<string>    body    路径地址。例如obs://location/uri/
  --description
    optional    string    body    描述信息。最大长度为4000个字符。
  --location
    optional    string    body    路径地址。例如obs://location/uri/
  --owner
    optional    string    body    catalog所有者。只能包含字母、数字和下划线，且最大长度为128个字符。
  --owner_source
    optional    string    body    所有者来源,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它
  --owner_type
    optional    string    body    所有者类型,USER-用户,GROUP-组,ROLE-角色
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation CreateCatalog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation CreateCatalog --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "branch_name": "string",
    "catalog_name": "hive",
    "database_location_list": [
      {}
    ],
    "description": "string",
    "location": "obs://location/uri/",
    "owner": "admin",
    "owner_source": "IAM",
    "owner_type": "USER"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation CreateCatalog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

```json
{
  "catalog_name": "hive",
  "database_location_list": null,
  "description": "Default catalog, for Hive",
  "location": "obs://lakeformation/test",
  "owner": "admin",
  "owner_source": "IAM",
  "owner_type": "USER"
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
    "error_code": null,
    "error_msg": null,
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
