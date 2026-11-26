# ListFunctions

列举函数

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/catalogs/{{catalog_name}}/databases/{{database_name}}/functions`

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
  --function_name_pattern
    optional    string    query    函数名通配符
  --limit
    optional    integer    query    查询返回满足条件的function数量
  --marker
    optional    string    query    当前查询的起始位置
  --reverse_page
    optional    boolean    query    是否查询上一页
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ListFunctions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListFunctions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "catalog_name": "value",
    "database_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "function_name_pattern": "value",
    "limit": 1,
    "marker": "value",
    "reverse_page": true
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation ListFunctions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info.current_count
    integer    本次返回的对象个数
  page_info.next_marker
    string    下一页查询地址
  page_info.previous_marker
    string    上一页查询地址
  functions.[N].catalog_name
    string    catalog名称
  functions.[N].database_name
    string    数据库名称
  functions.[N].function_name
    string    函数名称。只能包含字母、数字和下划线，且长度为1~256个字符。
  functions.[N].function_type
    string    函数类型,JAVA
  functions.[N].owner
    string    函数所有者。只能包含字母、数字和下划线，且长度为1~256个字符。
  functions.[N].owner_type
    string    所有者类型,USER-用户,GROUP-组,ROLE-角色
  functions.[N].owner_auth_source_type
    string    所有者授权来源类型,IAM-云用户,SAML-联邦,LDAP-ld用户,LOCAL-本地用户,AGENTTENANT-委托,OTHER-其它。LakeFormation服务分为一期和二期，一期响应Body无该参数。
  functions.[N].class_name
    string    函数类名
  functions.[N].create_time
    string    创建时间格式为yyyy-mm-ddThh:mm:sss
  functions.[N].resource_uris.[N].type
    string    函数包类型
  functions.[N].resource_uris.[N].uri
    string    函数包地址信息
  functions.[N].catalog_id
    string    catalogID。
  functions.[N].database_id
    string    数据库ID。
  functions.[N].function_id
    string    函数ID。
  functions.[N].parameters.{*}
    string    参数
  functions.[N].update_time
    string    函数元数据最后一次修改时间。
  functions.[N].version_id
    string    版本ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "functions": [
    {
      "catalog_name": "catalog_1",
      "class_name": "lxy",
      "create_time": "2022-12-08T08:18:54.000+00:00",
      "database_name": "database",
      "function_name": "123kk",
      "function_type": "JAVA",
      "owner": "owner_1",
      "owner_type": "USER",
      "resource_uris": [
        {
          "type": "FILE",
          "uri": "obs://lakeformation-test/test2/6/"
        }
      ]
    },
    {
      "catalog_name": "catalog_2",
      "class_name": "34",
      "create_time": "2022-12-09T01:50:56.000+00:00",
      "database_name": "database",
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
  ],
  "page_info": {
    "current_count": 2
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
