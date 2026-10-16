# ListPermissionSetProvisioningStatus

查询指定实例中的权限集预分配状态列表。此操作只能由组织的管理账号或作为服务委托管理员的成员账号调用。

- 云服务：IdentityCenter（IdentityCenter）
- 接口版本：v1
- 请求方式：`GET /v1/instances/{{instance_id}}/permission-sets/provisioning-statuses`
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
  --status
    optional    string    query    根据传递的属性值过滤操作状态列表
```

## 请求示例

1. 执行 `hcloud IdentityCenter ListPermissionSetProvisioningStatus --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenter ListPermissionSetProvisioningStatus --skeleton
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
    "status": "value"
  }
}
```

```bash
hcloud IdentityCenter ListPermissionSetProvisioningStatus --cli-profile=profileName --cli-jsonInput=request.json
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
  "permission_sets_provisioning_status": [
    {
      "created_date": 1677175760379,
      "request_id": "1c8c7c49238e605a11775963d34cad92",
      "status": "IN_PROGRESS"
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
