# ListPermissions

检索指定资源类型的共享资源权限列表。

- 云服务：RAM（RAM）
- 接口版本：v1
- 请求方式：`GET /v1/permissions`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud RAM ListPermissions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RAM ListPermissions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RAM ListPermissions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  permissions.[N].id
    string    权限ID。
  permissions.[N].name
    string    权限名称。
  permissions.[N].resource_type
    string    此权限适用的资源类型。
  permissions.[N].is_resource_type_default
    boolean    该权限是否是此资源类型的默认权限。
  permissions.[N].created_at
    string    权限的创建时间。
  permissions.[N].updated_at
    string    上次更新权限的时间。
  permissions.[N].permission_urn
    string    权限URN。
  permissions.[N].permission_type
    string    权限类型，RAM托管或者租户自定义权限。
  permissions.[N].default_version
    boolean    是否是默认版本。
  permissions.[N].version
    integer    权限版本。
  permissions.[N].status
    string    权限的状态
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
