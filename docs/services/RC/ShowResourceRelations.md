# ShowResourceRelations

指定资源ID，查询该资源与其他资源的关联关系，需要当前用户有resourcecenter::listResourceRelation权限。

- 云服务：RC（RC）
- 接口版本：v1
- 请求方式：`GET /v1/resource-center/resource-relations`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --resource_id
    required    string    query    资源ID
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --related_resource_id
    optional    string    query    资源ID
  --related_resource_type
    optional    string    query    关联资源类型
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RC ShowResourceRelations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RC ShowResourceRelations --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "related_resource_id": "value",
    "related_resource_type": "value",
    "resource_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RC ShowResourceRelations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  relations.[N].resource_id
    string    资源ID
  relations.[N].resource_type
    string    资源类型
  relations.[N].related_resource_type
    string    关联资源类型
  relations.[N].related_resource_id
    string    关联资源ID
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
    "current_count": 3,
    "next_marker": null
  },
  "relations": [
    {
      "related_resource_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
      "related_resource_type": "evs.volumes",
      "resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "resource_type": "ecs.cloudservers"
    },
    {
      "related_resource_id": "3813d6d3-ef88-47b1-b343-cdf6390c6dcb",
      "related_resource_type": "vpc.publicips",
      "resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "resource_type": "ecs.cloudservers"
    },
    {
      "related_resource_id": "8cca3002-00af-4812-a853-b7a6fbee06a4",
      "related_resource_type": "vpc.securityGroups",
      "resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "resource_type": "ecs.cloudservers"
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
### 错误响应示例（HTTP 403）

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
### 错误响应示例（HTTP 404）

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
