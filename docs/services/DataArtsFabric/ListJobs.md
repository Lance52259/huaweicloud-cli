# ListJobs

列举作业。列举工作空间下的作业，分页返回。支持按作业类型、名称、id、端点等信息查询，接口分页返回作业列表。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`GET /v1/workspaces/{{workspace_id}}/jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    工作空间ID
  --create_by_me
    optional    boolean    query    是否由我创建的作业。
    默认为null，即返回租户下所有子用户的作业；
    True: 只返回当前子用户的作业；
    False: 返回租户下所有子用户的作业；
  --endpoint_id
    optional    string    query    通过id检索Endpoint的参数
  --id
    optional    string    query    通过作业id检索
  --limit
    optional    integer    query    指定每一页返回的最大条目数，取值范围[1,100]，默认为10。
  --name
    optional    string    query    通过名字搜索作业
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询， offset大于等于0，默认为0。
  --order_by
    optional    string    query    排序方式，可选值如下：
    ASC : 递增排序
    DESC: 递减排序，默认值
  --sort_by
    optional    string    query    指定排序字段，可选值为：
    CREATE_TIME：创建时间，默认值
    UPDATE_TIME：更新时间
    NAME: 服务名称
  --type
    optional    string    query    通过类型检索
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric ListJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric ListJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_by_me": true,
    "endpoint_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "order_by": "value",
    "sort_by": "value",
    "type": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric ListJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    符合条件的总数
  jobs.[N]
    array<string>    Job详情信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "create_time": "2023-05-30T12:24:30.401Z",
      "create_user": {
        "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
        "domain_name": "string",
        "user_id": "0b5633ba2b904511ad514346f4d23d4b",
        "user_name": "string"
      },
      "current_endpoint_id": "0b5633ba2b904511ad514346f4d23d4b",
      "current_version": {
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
      },
      "description": "description",
      "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
      "name": "name",
      "type": "RAY_JOB",
      "update_time": "2023-05-30T12:24:30.401Z",
      "update_user": {
        "domain_id": "0b5633ba2b904511ad514346f4d23d4b",
        "domain_name": "string",
        "user_id": "0b5633ba2b904511ad514346f4d23d4b",
        "user_name": "string"
      },
      "visibility": "string",
      "workspace_id": "e935d0ef-f4eb-4b95-aff1-9d33ae9f57a6"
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
