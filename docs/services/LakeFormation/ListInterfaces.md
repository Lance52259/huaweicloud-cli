# ListInterfaces

通过过滤条件查询接口

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/policies/show`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    instance id
  --filter
    optional    string    query    expression
  --limit
    optional    integer    query    limit
  --marker
    optional    string    query    page token
  --principal_name
    optional    string    query    授权主体名称
  --principal_source
    optional    string    query    授权主体来源
  --principal_type
    optional    string    query    授权主体类型
  --resource_name
    optional    string    query    元数据资源全名
  --resource_type
    optional    string    query    元数据资源类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ListInterfaces --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListInterfaces --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "filter": "value",
    "limit": 1,
    "marker": "value",
    "principal_name": "value",
    "principal_source": "value",
    "principal_type": "value",
    "resource_name": "value",
    "resource_type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation ListInterfaces --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  policies.[N].project_id
    string    项目id
  policies.[N].instance_id
    string    实例id
  policies.[N].principal_type
    string    主体类型，USER-用户,GROUP-组,ROLE-角色,SHARE-共享,OTHER-其它
  policies.[N].principal_source
    string    主体来源，IAM-云,SAML-联邦,LDAP-权限策略,LOCAL-本地,OTHER-其它
  policies.[N].principal_name
    string    主体名
  policies.[N].resource.catalogs.[N].databases.[N].name
    string    数据库名
  policies.[N].resource.catalogs.[N].databases.[N].tables.[N].columns.column_name.[N]
    array<string>    列名
  policies.[N].resource.catalogs.[N].databases.[N].tables.[N].columns.filter
    string    是否排除：Include包含,Exclude排除
  policies.[N].resource.catalogs.[N].databases.[N].tables.[N].name
    string    table name
  policies.[N].resource.catalogs.[N].databases.[N].functions.[N].name
    string    function name
  policies.[N].resource.catalogs.[N].databases.[N].datasets.[N].name
    string    数据集名称。只能包含中文、字母、数字和_*-特殊字符，且长度为1~256。
  policies.[N].resource.catalogs.[N].name
    string    catalog名
  policies.[N].resource.catalogs.[N].models.[N].name
    string    模型名称。只能包含字母、数字、下划线、中划线，且长度为1~256个字符。
  policies.[N].resource.uris.[N]
    array<string>    路径地址
  policies.[N].resource.type
    string    resource type
  policies.[N].resource_name
    string    要求用点分格式进行分割
  policies.[N].permissions.[N]
    array<string>    权限列表
  policies.[N].grant_able_permissions.[N]
    array<string>    可以传递的权限列表
  policies.[N].created_time
    integer    创建时间
  policies.[N].condition
    string    条件信息
  policies.[N].obligation
    string    obligation，义务，当前包含data filter和data mask
  policies.[N].authorization_paths.[N]
    array<string>    路径地址
  policies.[N].access_policy_type
    string    权限策略类型：DEFAULT-普通策略、ROW_FILTER-行过滤权限策略、DATA_MASK-列掩码权限策略。
  policies.[N].obs_access_label
    string    OBS Access Label, 描述了该条LakeFormation权限
  policies.[N].parameters.{*}
    string    参数。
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
