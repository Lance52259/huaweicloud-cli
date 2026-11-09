# ListResourceGroups

查询资源分组列表，需要当前用户有resourcecenter:group:list权限。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`GET /v1/resource-center/groups`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
```

## 请求示例

```bash
hcloud RC ListResourceGroups --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  resource_groups.[N].group_id
    string    uuid
  resource_groups.[N].domain_id
    string    -
  resource_groups.[N].group_name
    string    -
  resource_groups.[N].description
    string    -
  resource_groups.[N].created
    string    -
  resource_groups.[N].updated
    string    -
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 2,
    "next_marker": null
  },
  "resource_groups": [
    {
      "create_time": "2024-01-17T09:39:19Z",
      "description": "我的第一个资源组",
      "domain_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "group_name": "资源组名称",
      "update_time": "2024-01-17T09:39:19Z"
    },
    {
      "create_time": "2024-01-17T09:39:19Z",
      "description": "我的第二个资源组",
      "domain_id": "0075ed19-59dd-49be-961d-117bb6fbfd34",
      "group_id": "6af96128-d58d-426c-91e0-b38144c0f113",
      "group_name": "资源组名称二",
      "update_time": "2024-01-17T09:39:19Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
