# ListResourceSharePermissions

检索资源共享实例关联的共享资源权限。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/resource-shares/{{resource_share_id}}/associated-permissions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --resource_share_id
    required    string    path    资源共享实例的ID。
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
  --permission_name
    optional    string    query    共享资源权限的名称。
```

## 请求示例

1. 执行 `hcloud RAM ListResourceSharePermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM ListResourceSharePermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "resource_share_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "permission_name": "value"
  }
}
```

```bash
hcloud RAM ListResourceSharePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "associated_permissions": [
    {
      "created_at": "2022-09-19T02:12:30.736Z",
      "permission_id": "string",
      "permission_name": "string",
      "resource_type": "string",
      "status": "string",
      "updated_at": "2022-09-19T02:12:30.736Z"
    }
  ],
  "page_info": {
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
