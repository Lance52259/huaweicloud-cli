# CreateFunction

创建函数

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/functions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --catalog_name
    required    string    path    catalog名字
  --database_name
    required    string    path    数据库名字
  --instance_id
    required    string    path    实例Id
  --class_name
    required    string    body    函数类名。长度为1~4000个字符。
  --function_name
    required    string    body    函数名称。只能包含字母、数字和下划线，且长度为1~256个字符。
  --function_type
    required    string    body    函数类型，JAVA
  --owner
    required    string    body    函数所有者。只能包含字母、数字和下划线，且长度为1~256个字符。
  --owner_type
    required    string    body    所有者类型，USER-用户,GROUP-组,ROLE-角色
  --create_time
    optional    string    body    创建时间格式为yyyy-mm-ddThh:mm:sss
  --owner_auth_source_type
    optional    string    body    所有者授权来源类型,IAM-云,SAML-联邦,LDAP-ld用户,LOCAL-本地,AGENTTENANT-委托,OTHER-其它
  --resource_uris.[N].type
    optional    string    body    函数包类型
  --resource_uris.[N].uri
    optional    string    body    函数包地址信息
```

## 请求示例

1. 执行 `hcloud LakeFormation CreateFunction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation CreateFunction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "class_name": "value",
    "create_time": "value",
    "function_name": "value",
    "function_type": "value",
    "owner": "value",
    "owner_auth_source_type": "value",
    "owner_type": "value",
    "resource_uris": [
      {
        "type": "value",
        "uri": "value"
      }
    ]
  },
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud LakeFormation CreateFunction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  catalog_name
    string    catalog名称
  database_name
    string    数据库名称
  function_name
    string    函数名称。只能包含字母、数字和下划线，且长度为1~256个字符。
  function_type
    string    函数类型,JAVA
  owner
    string    函数所有者。只能包含字母、数字和下划线，且长度为1~256个字符。
  owner_type
    string    所有者类型,USER-用户,GROUP-组,ROLE-角色
  owner_auth_source_type
    string    所有者授权来源类型,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  class_name
    string    函数类名
  create_time
    string    创建时间格式为yyyy-mm-ddThh:mm:sss
  resource_uris.[N].type
    string    函数包类型
  resource_uris.[N].uri
    string    函数包地址信息
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "class_name": "34",
  "create_time": "2022-12-09T01:50:56.000+00:00",
  "function_name": "1456",
  "function_type": "JAVA",
  "owner": "owner_2",
  "owner_type": "USER",
  "resource_uris": [
    {
      "type": "JAR",
      "uri": "obs://lakeformation-test/"
    },
    {
      "type": "FILE",
      "uri": "obs://lakeformation-test/test3/"
    }
  ]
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
