# ListRoutes

查询路由列表，返回的是endpoint下的所有连接信息，ray 场景下只需要endpoint Id和type就可以区分连接类型（dashboard、notebook），元戎场景需要用到JobId区分。对外注册，可由最终租户调用。

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/routes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --endpoint_id
    optional    string    query    通过id检索Endpoint的参数
  --id
    optional    string    query    通过作业运行id检索
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp ListRoutes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp ListRoutes --skeleton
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
    "id": "value",
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp ListRoutes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的总数
  connections.[N].route_id
    string    路由Id
  connections.[N].route_type
    string    路由的类型，包括dashboard、notebook、sparkUI、sparkHistory等
  connections.[N].route_address
    string    路由的访问地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "connections": [
    {
      "route_address": "https://192.168.100.16:443",
      "route_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
      "route_type": "dashboard"
    }
  ],
  "total": 0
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
