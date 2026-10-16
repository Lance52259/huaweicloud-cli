# ShowPermission

检索指定资源类型的共享资源指定版本的权限内容，如果不指定权限版本，则返回默认版本的权限内容。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/permissions/{{permission_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --permission_id
    required    string    path    共享资源权限的ID。
  --permission_version
    optional    integer    query    资源权限版本。
```

## 请求示例

```bash
hcloud RAM ShowPermission --cli-profile=profileName --permission_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "permission": {
    "content": "string",
    "created_at": "2022-08-22T11:40:31.871Z",
    "default_version": false,
    "id": "string",
    "is_resource_type_default": true,
    "name": "string",
    "permission_type": "string",
    "permission_urn": "string",
    "resource_type": "string",
    "status": "string",
    "updated_at": "2022-08-22T11:40:31.871Z",
    "version": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
