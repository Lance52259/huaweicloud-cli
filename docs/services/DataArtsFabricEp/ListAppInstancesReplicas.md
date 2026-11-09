# ListAppInstancesReplicas

查询appInstance副本列表

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/apps/instances/replicas`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --endpoint_id
    optional    string    query    端点ID
  --engine_id
    optional    string    query    副本所在的引擎id
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --migrate_status
    optional    string    query    serviceInstance状态。migrating-迁移中，created-新建，migrated-迁移完成，migratefail-迁移失败。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp ListAppInstancesReplicas --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp ListAppInstancesReplicas --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "endpoint_id": "value",
    "engine_id": "value",
    "limit": 1,
    "migrate_status": "value",
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp ListAppInstancesReplicas --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的app instance副本总数
  app_instance_replicas.[N].id
    string    App Instance副本ID
  app_instance_replicas.[N].app_instance_id
    string    App Instance ID
  app_instance_replicas.[N].migrate_status
    string    迁移状态：created-新创建，migrating-正由其他引擎实例迁移至本引擎实例，migrated-已由其他引擎实例迁移至本引擎实例，，migratefail-迁移失败
  app_instance_replicas.[N].engine_instance_id
    string    所属business engine instance的ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "app_instance_replicas": [
    {
      "app_instance_id": "string",
      "engine_instance_id": "string",
      "id": "string",
      "migrate_status": "string"
    }
  ],
  "total": 10000
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "common.01000001",
  "error_msg": "failed to read http request, please check your input, code: 400, reason: Type mismatch., cause: TypeMismatchException"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error": {
    "code": "403",
    "message": "X-Auth-Token is invalid in the request",
    "title": "Forbidden"
  },
  "error_code": 403,
  "error_msg": "X-Auth-Token is invalid in the request",
  "title": "Forbidden"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "common.01000001",
  "error_msg": "response status exception, code: 404"
}
```
### 错误响应示例（HTTP 408）

```json
{
  "error_code": "common.00000408",
  "error_msg": "timeout exception occurred"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "common.00000500",
  "error_msg": "internal error"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
