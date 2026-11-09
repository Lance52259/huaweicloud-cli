# ListServicesInstances

列举已部署的Service实例

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/services/instances`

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
    optional    string    query    通过service Instance id检索，32~36位的英文、数字、短横组合
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --name
    optional    string    query    通过名字搜索Service Instance，支持模糊查询
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --order_by
    optional    string    query    排序方式，可选值：
    - ASC：正序排序
    - DESC: 倒序排序
  --sort_by
    optional    string    query    根据字段排序，可选值：
    - CREATE_TIME：创建时间
    - DURATION: 运行时间
  --source_id
    optional    string    query    Service ID或者Model ID
  --type
    optional    string    query    Service的类型，可选值：
    - PGSQL_SERVICE：DWS Pay-By-Query
    - LLM_MODEL：大语言模型
  --version_id
    optional    string    query    Service version ID或者Model version ID
  --visibility
    optional    string    query    可见性检索的参数，可选值为：
    - PRIVATE: 私有，用户自己创建的；
    - PUBLIC:公共，查询所有公共的，包括其他用户创建的；
    - 默认为空，不填表示不限制，则查出当前用户下的，包括PRIVATE和PUBLIC，不包括其他用户创建的。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp ListServicesInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp ListServicesInstances --skeleton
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
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "source_id": "value",
    "type": "value",
    "version_id": "value",
    "visibility": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp ListServicesInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的service Istance总数
  service_instances.[N]
    array<string>    Service Instance简要信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "service_instances": [
    {
      "create_time": "2023-05-30T12:24:30.401Z",
      "create_user": {
        "domain_name": "string",
        "user_name": "string"
      },
      "description": "description",
      "duration": 0,
      "endpoint_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
      "id": "0b5633ba2b904511ad514346f4d23d4b",
      "name": "serviceInstanceName1",
      "source": {
        "id": "0b5633ba2b904511ad514346f4d23d4b",
        "version_id": "0b5633ba2b904511ad514346f4d23d4b"
      },
      "status": "",
      "type": "LLM_MODEL",
      "update_time": "2023-05-30T12:24:30.401Z",
      "visibility": "string"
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
