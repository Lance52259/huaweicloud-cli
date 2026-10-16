# ListPermissions

检索指定资源类型的共享资源权限列表。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/permissions`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Security-Token
    optional    string    header    如果正在使用临时安全凭据，则此header是必需的，该值是临时安全凭据的安全令牌（会话令牌）。
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
  --permission_type
    optional    string    query    权限类型。RAM_MANAGED表示RAM托管的权限，CUSTOMER_MANAGED表示租户创建的自定义的权限，ALL表示所有的权限。
  --resource_type
    optional    string    query    资源类型的名称。
```

## 请求示例

1. 执行 `hcloud RAM ListPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM ListPermissions --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "permission_type": "value",
    "resource_type": "value"
  }
}
```

```bash
hcloud RAM ListPermissions --cli-profile=profileName --cli-jsonInput=request.json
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
    "current_count": 2000,
    "next_marker": "string",
    "previous_marker": "string"
  },
  "permissions": [
    {
      "created_at": "2022-09-19T02:02:18.155Z",
      "default_version": false,
      "id": "string",
      "is_resource_type_default": true,
      "name": "string",
      "permission_type": "string",
      "permission_urn": "string",
      "resource_type": "string",
      "status": "string",
      "updated_at": "2022-09-19T02:02:18.155Z",
      "version": 1
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
