# ListJobVersions

列举作业版本。列举作业下的作业版本，分页返回。支持按名称、id等信息查询，接口分页返回作业版本列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/jobs/{{job_id}}/versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    作业 ID
  --workspace_id
    required    string    path    工作空间ID
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --name
    optional    string    query    Job version name，支持模糊查询
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --version_id
    optional    string    query    version ID
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric ListJobVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListJobVersions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "job_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "name": "value",
    "offset": 1,
    "version_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric ListJobVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的job Version总数
  versions.[N]
    array<string>    Job详情信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total": 0,
  "versions": [
    {
      "cap_white_list": [
        "0b5633ba2b904511ad514346f4d23d4b"
      ],
      "config": {
        "max_concurrent_runs": 0,
        "max_retries": 0,
        "python_job_config": {
          "main_arguments": [
            "string"
          ],
          "main_file_name": "dir/demo.py",
          "python_packages": [
            "string"
          ],
          "resource_spec": "string",
          "user_log_path": "obs://python-job/log/job1.log",
          "working_dir": "obs://python-job/"
        },
        "queue": true,
        "ray_job_config": {
          "entrypoint": "string",
          "entrypoint_memory": 0,
          "entrypoint_num_cpus": 0,
          "entrypoint_num_gpus": 0,
          "entrypoint_resources": {},
          "metadata": {},
          "runtime_env": {
            "conda": {},
            "config": "string",
            "container": {},
            "env_vars": {
              "{*}": "string"
            },
            "nsight": "string",
            "pip": [
              "string"
            ],
            "py_modules": [
              "string"
            ],
            "worker_process_setup_hook": "string",
            "working_dir": "string"
          },
          "submission_id": "string"
        },
        "spark_job_config": {
          "driver_resource_spec": "string",
          "enable_dynamic_allocation": true,
          "executor_resource_spec": "string",
          "main_arguments": [
            "string"
          ],
          "main_class": "string",
          "main_file_path": "obs://spark-job/demo.py",
          "max_num_executors": 0,
          "metastore_catalog_id": "catalog1",
          "metastore_id": {},
          "min_num_executors": 0,
          "num_executors": 0,
          "spark_conf": "string",
          "user_log_path": "obs://spark-job/log/job1.log"
        },
        "timeout_seconds": 0
      },
      "create_time": "2023-05-30T12:24:30.401Z",
      "create_user": {
        "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
        "domain_name": "string",
        "user_id": "0b5633ba2b904511ad514346f4d23d4b",
        "user_name": "string"
      },
      "dependence_framework": [
        {
          "name": "python",
          "version_name": 36
        }
      ],
      "description": "description",
      "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b7",
      "name": "name"
    }
  ]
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
