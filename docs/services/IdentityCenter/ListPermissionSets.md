# ListPermissionSets

查询指定实例下的权限集列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/permission-sets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --instance_id
    required    string    path    IAM Identity Center实例的全局唯一标识符（ID）
  --limit
    optional    integer    query    每个请求返回的最大结果数。
  --marker
    optional    string    query    分页标记
  --name
    optional    string    query    权限集名称。
  --permission_set_id
    optional    string    query    权限集的全局唯一标识符（ID）。
  --permission_urn
    optional    string    query    权限集的全局唯一URN。
```

## 请求示例

1. 执行 `hcloud IdentityCenter ListPermissionSets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListPermissionSets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "name": "value",
    "permission_set_id": "value",
    "permission_urn": "value"
  }
}
```

```bash
hcloud IdentityCenter ListPermissionSets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "permission_sets": [
    {
      "created_date": 1754290229613,
      "description": "",
      "name": "admin",
      "permission_set_id": "ps-15d767962xxxxx",
      "permission_urn": "IdentityCenter::9ec6f4f5dd28485cxxxxx:permissionSet:ins-def093a6dd69fa62/ps-15d76796xxxxxx",
      "relay_state": "",
      "session_duration": "PT1H"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
