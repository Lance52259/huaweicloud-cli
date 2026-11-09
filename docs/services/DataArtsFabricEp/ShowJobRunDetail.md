# ShowJobRunDetail

查看指定作业运行详情。主要在Ray job/python job/spark job等job场景用户查询job运行详细信息；输入workspace_id和run_id；输出job的详细信息，包括id、创建时间、更新时间、状态、运行时长、job类型、错误码、错误信息、错误解决方案、远端信息，其中只有job错误时才会有错误码、错误信息等。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/jobs/runs/{{run_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --run_id
    required    string    path    作业运行的ID
  --workspace_id
    required    string    path    Workspace的ID
```

## 请求示例

```bash
hcloud DataArtsFabricEp ShowJobRunDetail --cli-profile=profileName --run_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job.id
    string    作业Id
  job.version_id
    string    作业版本Id
  name
    string    作业运行的名称，只能包含中文、字母、数字、下划线、中划线、点、空格
  endpoint_id
    string    endpoint空间id
  id
    string    一种资源ID，32~36位的英文、数字、短横组合
  create_time
    string    创建时间
  update_time
    string    更新时间
  status
    string    运行状态PENDING, CREATING, RUNNING, UPDATING, SUCCEEDED, FAILED, STOPPING, STOPPED, DELETING, DELETED
  duration
    integer    运行时间
  type
    string    类别，可选值如下：
    RAY_JOB: Ray Job, 
    PYTHON_JOB: Python Job, 
    SPARK_JOB: Spark Job
  create_user.domain_name
    string    账户名称
  create_user.user_name
    string    用户名称
  log_path.[N].type
    string    日志存储类型，可选值如下：
    OBS：日志存储在OBS
    CONTAINER：日志存储在容器
    LTS：日志存储在LTS
  log_path.[N].path
    string    路径
  error_code
    string    错误码
  error_msg
    string    错误描述
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{}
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
