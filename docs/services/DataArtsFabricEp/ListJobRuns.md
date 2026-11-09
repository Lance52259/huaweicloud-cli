# ListJobRuns

查看作业运行列表。主要在查询所有Ray job/python job/spark job等job场景使用；输入workspace_id，job运行id(可选)，job运行名称（可选），分页查询参数limit和offset，job id（可选），endpoint id（可选），job version id（可选），job状态（可选），job类型（可选），排序参数及升序/降序排序方式；输出job运行信息列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabricEp（DataArtsFabricEp）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/jobs/runs`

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
  --job_id
    optional    string    query    通过作业id检索
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --name
    optional    string    query    通过名字搜索运行的作业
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
  --status
    optional    string    query    状态过滤，支持一种状态查询，默认查询所有； 
    可选值有：
    PENDING,CREATING,RUNNING,UPDATING,SUCCEEDED,FAILED,STOPPING,STOPPED,DELETING,DELETED
  --type
    optional    string    query    类别，可选值如下：
     - RAY_JOB: Ray Job, 
     - PYTHON_JOB: Python Job, 
     - SPARK_JOB: Spark Job
  --version_id
    optional    string    query    通过作业版本检索
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabricEp ListJobRuns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabricEp ListJobRuns --skeleton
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
    "job_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "status": "value",
    "type": "value",
    "version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabricEp ListJobRuns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的job Version总数
  job_runs.[N]
    array<string>    JobRun简要信息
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
