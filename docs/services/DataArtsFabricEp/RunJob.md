# RunJob

运行作业。主要在运行Ray job/python job/spark job等job场景使用；输入workspace_id，job信息（jobId、jobVersionId），job运行名称，job运行端点id；输出作业运行Id。此接口为异步接口，配套使用接口showJobRunDetail接口或ListJobRuns接口查询job运行状态，无特殊场景。

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`POST /v1/workspaces/{{workspace_id}}/jobs/runs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    Workspace的ID
  --endpoint_id
    required    string    body    endpoint空间id
  --job.id
    required    string    body    作业Id
  --job.version_id
    required    string    body    作业版本Id
  --name
    required    string    body    作业运行的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp RunJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp RunJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "endpoint_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
    "job": {
      "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
      "version_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b7"
    },
    "name": "RayJobRun1"
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp RunJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    作业运行Id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6"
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
