# UpdatePrincipals

更新角色中的principals

- 云服务：LakeFormation（LakeFormation）
- 接口版本：v1
- 请求方式：`PUT /v1/{{project_id}}/instances/{{instance_id}}/roles/{{role_name}}/update-principals`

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
  --[N].principal_name
    optional    string    body    主体名
  --[N].principal_source
    optional    string    body    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
  --[N].principal_type
    optional    string    body    主体类型
    USER用户
    GROUP组
    ROLE角色
    SHARE共享
    OTHER其它
```

## 请求示例

1. 执行 `hcloud LakeFormation UpdatePrincipals --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud LakeFormation UpdatePrincipals --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "principal_name": "value",
    "principal_source": "value",
    "principal_type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "role_name": "value"
  }
}
```

```bash
hcloud LakeFormation UpdatePrincipals --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  [N].principal_type
    string    主体类型
    USER用户
    GROUP组
    ROLE角色
    SHARE共享
    OTHER其它
  [N].principal_source
    string    主体来源
    IAM云用户
    SAML联邦
    LDAP ld用户
    LOCAL 本地用户
  [N].principal_name
    string    主体名
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "principal_name": "user1",
    "principal_source": "IAM",
    "principal_type": "USER"
  }
]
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
