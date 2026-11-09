# ShowResourceRelationsDetail

指定资源ID，查询该资源与其他资源的关联关系，可以指定关系方向为“in”或者“out”，需要当帐号有rms:resources:getRelation权限。资源关系依赖开启资源记录器。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/domains/{{domain_id}}/all-resources/{{resource_id}}/relations`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    帐号ID
  --resource_id
    required    string    path    资源ID
  --direction
    required    string    query    资源关系的指向。
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ShowResourceRelationsDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ShowResourceRelationsDetail --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "domain_id": "value",
    "resource_id": "value"
  },
  "query": {
    "direction": "value",
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ShowResourceRelationsDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  relations.[N].relation_type
    string    关系类型
  relations.[N].from_resource_type
    string    源资源类型
  relations.[N].to_resource_type
    string    目的资源类型
  relations.[N].from_resource_id
    string    源资源ID
  relations.[N].to_resource_id
    string    目的资源ID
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
    "current_count": 5,
    "next_marker": null
  },
  "relations": [
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isAttachedTo",
      "to_resource_id": "0075ed19-59dd-49be-961d-117bb6fbfd3e",
      "to_resource_type": "evs.volumes"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "contains",
      "to_resource_id": "3813d6d3-ef88-47b1-b343-cdf6390c6dcb",
      "to_resource_type": "vpc.publicips"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isAssociatedWith",
      "to_resource_id": "8cca3002-00af-4812-a853-b7a6fbee06a4",
      "to_resource_type": "vpc.securityGroups"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isAttachedTo",
      "to_resource_id": "f4a107eb-4c6d-4dc8-88d8-de337923956f",
      "to_resource_type": "evs.volumes"
    },
    {
      "from_resource_id": "6af96128-d58d-426c-91e0-b38144c0f112",
      "from_resource_type": "ecs.cloudservers",
      "relation_type": "isContainedIn",
      "to_resource_id": "ff13d70d-17e5-4ec8-945a-c874e0db99d3",
      "to_resource_type": "vpc.vpcs"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
