# ListPrincipals

查询角色下的用户/用户组

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/instances/{{instance_id}}/roles/{{role_name}}/principals`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    LakeFormation实例ID。创建实例时自动生成。例如：2180518f-42b8-4947-b20b-adfc53981a25。
  --role_name
    required    string    path    角色名称。只能包含字母、数字和下划线，且长度为1~255个字符。
  --limit
    optional    integer    query    查询返回条数。默认值为100。最小值为1，最大值为1000。
  --marker
    optional    string    query    查询的起始记录ID。最小长度为0，最大长度为1024。
  --principal_pattern
    optional    string    query    模糊匹配主体名称。只能包含中文、字母、数字和_|*.-特殊字符，且长度为1~49个字符。
  --reverse_page
    optional    boolean    query    是否查询上一页。默认为false。
```

## 请求示例

1. 执行 `hcloud LakeFormation ListPrincipals --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation ListPrincipals --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "role_name": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "principal_pattern": "value",
    "reverse_page": true
  }
}
```

```bash
hcloud LakeFormation ListPrincipals --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  principals.[N].principal_type
    string    主体类型
    USER用户
    GROUP组
    ROLE角色
    SHARE共享
    OTHER其它
  principals.[N].principal_source
    string    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
  principals.[N].principal_name
    string    主体名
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
  "principals": [
    {
      "principal_name": "user1",
      "principal_source": "IAM",
      "principal_type": "USER"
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
