# ListGroupRoles

查询用户组的角色列表

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/groups/{{group_name}}/roles`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --group_name
    required    string    path    用户组名称。只能包含中文、字母、数字、下划线和中划线，且长度为1~256个字符。
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --limit
    optional    integer    query    查询返回条数。默认值为100。最小值为1，最大值为1000。
  --marker
    optional    string    query    查询的起始记录ID。最小长度为0，最大长度为1024。
  --reverse_page
    optional    boolean    query    是否查询上一页。默认为false。
  --role_pattern
    optional    string    query    模糊匹配角色名称。只能包含字母、数字和_|*.特殊字符，且长度为1~255个字符。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud LakeFormation ListGroupRoles --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListGroupRoles --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "group_name": "value",
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "reverse_page": true,
    "role_pattern": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud LakeFormation ListGroupRoles --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  roles.[N].role_name
    string    角色名称。只能包含字母、数字和下划线，且长度为1~255个字符。
  roles.[N].description
    string    描述信息。最大长度为4000个字符。当无描述信息时，则description值为null，当值为null时，响应Body无该参数。
  roles.[N].principal_source
    string    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
    AGENTTENANT 委托
    OTHER 其它
  roles.[N].external_role_id
    string    用户端角色id，创建时指定，不可修改。
  roles.[N].parameters.{*}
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
{
  "page_info": {
    "current_count": 2000,
    "next_marker": "006f492b-xxxx",
    "previous_marker": "003e6eba-xxxx"
  },
  "roles": [
    {
      "description": "string",
      "principal_source": "LOCAL",
      "role_name": "admin"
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
