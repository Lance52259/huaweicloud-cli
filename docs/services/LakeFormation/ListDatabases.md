# ListDatabases

列举数据库信息。

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名称。只能包含字母、数字和下划线,且长度为1~256个字符。
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如:2180518f-42b8-4947-b20b-adfc53981a25。
  --database_name_pattern
    optional    string    query    数据库名称通配符。只能包含中文、字母、数字和_|*.-特殊字符,且长度为1~128个字符。
  --deleted
    optional    boolean    query    是否查询被删除元数据。
  --external_database_id
    optional    string    query    用户端数据库id,创建时指定,不可修改。
  --limit
    optional    integer    query    查询返回条数。默认值为1000。最小值为0,最大值为1000。
  --marker
    optional    string    query    查询的起始记录ID。最小长度为0,最大长度为256。
  --reverse_page
    optional    boolean    query    是否倒序查询。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ListDatabases --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListDatabases --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "catalog_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database_name_pattern": "value",
    "deleted": true,
    "external_database_id": "value",
    "limit": 1,
    "marker": "value",
    "reverse_page": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation ListDatabases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  databases.[N].catalog_name
    string    catalog名称
  databases.[N].database_name
    string    数据库名称
  databases.[N].owner
    string    数据库所有者
  databases.[N].owner_type
    string    所有者类型,USER-用户,GROUP-组,ROLE-角色
  databases.[N].owner_auth_source_type
    string    所有者授权来源类型,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  databases.[N].description
    string    数据库描述信息
  databases.[N].location
    string    数据库路径地址。例如obs://location/uri/
  databases.[N].parameters.{*}
    string    参数信息
  databases.[N].table_location_list.[N]
    array<string>    路径地址。例如obs://location/uri/
  databases.[N].function_location_list.[N]
    array<string>    路径地址。例如obs://location/uri/
  databases.[N].access_policy_source
    string    权限策略来源。可选值为：lakeformation、ranger、hive。
  databases.[N].catalog_id
    string    catalogID。
  databases.[N].connection_name
    string    连接名称。
  databases.[N].data_statistic_enable
    boolean    数据概况统计开关。默认状态为关，若要开启database下table的数据概况统计，需要先打开database的数据概况开关。database此开关开启后，database下所有table都会默认开启此开关
  databases.[N].database_id
    string    数据库ID。
  databases.[N].database_status
    integer    数据库状态：0表示正常，1表示删除中，2表示已删除，3表示恢复中，4表示清除中。
  databases.[N].database_type
    string    数据库类型：MANAGED_DATABASE内置数据库、FOREIGN_DATABASE外置数据库。
  databases.[N].external_database_id
    string    用户端数据库id，创建时指定，不可修改。
  databases.[N].permission_connection_name
    string    权限连接名称。绑定后由该权限连接代理鉴权。为空时保留原权限连接。
  databases.[N].update_time
    string    数据库元数据最后一次修改时间。
  databases.[N].version_id
    string    版本ID
  page_info.current_count
    integer    本次返回的对象个数
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "databases": [
    {
      "catalog_name": "hive",
      "database_name": "policy_test",
      "description": "",
      "function_location_list": null,
      "location": "obs://lakeformation/test",
      "owner": "lakeformation",
      "owner_auth_source_type": "IAM",
      "owner_type": "USER",
      "parameters": {},
      "table_location_list": null
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null,
    "previous_marker": null
  }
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
