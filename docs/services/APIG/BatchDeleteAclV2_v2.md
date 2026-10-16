# BatchDeleteAclV2

批量删除指定的多个ACL策略。

删除ACL策略时，如果存在ACL策略与API绑定关系，则无法删除。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/apigw/instances/{{instance_id}}/acls`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --action
    required    string    query    必须为delete
  --acls.[N]
    optional    array<string>    body    需要删除的ACL策略ID列表
```

## 请求示例

1. 执行 `hcloud APIG BatchDeleteAclV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG BatchDeleteAclV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "acls": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "action": "value"
  }
}
```

```bash
hcloud APIG BatchDeleteAclV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success_count
    integer    删除成功的ACL策略数量
  failure.[N].acl_id
    string    删除失败的ACL策略ID
  failure.[N].acl_name
    string    删除失败的ACL策略名称
  failure.[N].error_code
    string    删除失败的错误码
  failure.[N].error_msg
    string    删除失败的错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure": [
    {
      "acl_id": "7eb619ecf2a24943b099833cd24a01ba",
      "acl_name": "acl_demo",
      "error_code": "APIG.3447",
      "error_msg": "The access control policy has been bound to APIs"
    }
  ],
  "success_count": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value: parameter action should be \\\"delete\\\""
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
