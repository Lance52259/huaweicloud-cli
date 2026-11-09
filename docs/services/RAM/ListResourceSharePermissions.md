# ListResourceSharePermissions

检索资源共享实例关联的共享资源权限。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/resource-shares/{{resource_share_id}}/associated-permissions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RAM ListResourceSharePermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM ListResourceSharePermissions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM ListResourceSharePermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  associated_permissions.[N].permission_id
    string    权限的ID。
  associated_permissions.[N].permission_name
    string    共享资源权限的名称。
  associated_permissions.[N].resource_type
    string    权限适用的资源类型。
  associated_permissions.[N].status
    string    权限的当前状态。
  associated_permissions.[N].created_at
    string    创建权限的时间。
  associated_permissions.[N].updated_at
    string    最后一次更新权限的时间。
  page_info.previous_marker
    string    上一页的页面标识。
  page_info.next_marker
    string    下一页的页面标识。
  page_info.current_count
    integer    页面数量。
```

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
