# UpdateJob

更新作业详情。更新一个作业的详情，支持更新作业名称、描述、当前版本、当前端点和可见性，接口返回更新后的作业详情。此接口为同步接口，无配套使用接口和特殊场景。

- 云服务：DataArtsFabric（DataArtsFabric）
- 接口版本：v1
- 请求方式：`PUT /v1/workspaces/{{workspace_id}}/jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    作业 ID
  --workspace_id
    required    string    path    工作空间ID
  --current_endpoint_id
    optional    string    body    Endpoint Id，32~36位的英文、数字、短横组合。
  --current_version_id
    optional    string    body    作业版本Id
  --description
    optional    string    body    描述信息
  --name
    optional    string    body    Job名称,只能包含中文、字母、数字、下划线、中划线、点、空格
  --version.cap_white_list.[N]
    optional    array<string>    body    CapId，32~36位的英文、数字、短横组合
  --version.config.max_concurrent_runs
    optional    integer    body    作业允许的最大并发运行数可选。 Default: 1
  --version.config.max_retries
    optional    integer    body    运行重试次数
  --version.config.python_job_config.main_arguments.[N]
    optional    array<string>    body    Python主文件的运行参数
  --version.config.python_job_config.main_file_name
    optional    string    body    Job主文件，python文件，拼接在working_dir后可以是相对路径
  --version.config.python_job_config.python_packages.[N]
    optional    array<string>    body    依赖的python包列表
  --version.config.python_job_config.resource_spec
    optional    string    body    资源规格
  --version.config.python_job_config.user_log_path
    optional    string    body    用户日志obs存储位置
  --version.config.python_job_config.working_dir
    optional    string    body    代码目录，obs目录
  --version.config.queue
    optional    boolean    body    作业是否排队。
    true: 排队
    false：不排队
  --version.config.ray_job_config.entrypoint
    optional    string    body    运行作业主脚本
  --version.config.ray_job_config.entrypoint_memory
    optional    integer    body    执行命令的内存大小
  --version.config.ray_job_config.entrypoint_num_cpus
    optional    number    body    执行命令的CPU数量
  --version.config.ray_job_config.entrypoint_num_gpus
    optional    number    body    执行命令的GPU数量
  --version.config.ray_job_config.entrypoint_resources
    optional    object    body    自定义资源数量
  --version.config.ray_job_config.metadata
    optional    object    body    用户提供的元数据
  --version.config.ray_job_config.runtime_env.conda
    optional    object    body    【联合【指令【str，任何】，str】：conda YAML配置或本地conda env的名称（例如，“pytorch_p36”），
  --version.config.ray_job_config.runtime_env.config
    optional    string    body    运行环境的配置
  --version.config.ray_job_config.runtime_env.container
    optional    object    body    容器配置
  --version.config.ray_job_config.runtime_env.env_vars.{*}
    optional    string    body    要设置的环境变量。
  --version.config.ray_job_config.runtime_env.nsight
    optional    string    body    nsight配置
  --version.config.ray_job_config.runtime_env.pip.[N]
    optional    array<string>    body    要安装的pip软件包列表。
  --version.config.ray_job_config.runtime_env.py_modules.[N]
    optional    array<string>    body    将与运行时环境一起安装的Python模块。这些必须是远程URI。
  --version.config.ray_job_config.runtime_env.worker_process_setup_hook
    optional    string    body    hook配置信息
  --version.config.ray_job_config.runtime_env.working_dir
    optional    string    body    代码将在其中运行的工作目录。必须是远程URI，如s3或git路径。
  --version.config.ray_job_config.submission_id
    optional    string    body    为作业指定的可选submission_id。
  --version.config.spark_job_config.driver_resource_spec
    optional    string    body    driver资源规格
  --version.config.spark_job_config.enable_dynamic_allocation
    optional    boolean    body    是否开启dynamic alocation
  --version.config.spark_job_config.executor_resource_spec
    optional    string    body    executor资源规格
  --version.config.spark_job_config.main_arguments.[N]
    optional    array<string>    body    Python主文件的运行参数或Java主类的运行参数
  --version.config.spark_job_config.main_class
    optional    string    body    Java job需指定主类
  --version.config.spark_job_config.main_file_path
    optional    string    body    Job主文件，obs上的python文件或jar包
  --version.config.spark_job_config.max_num_executors
    optional    integer    body    executor最多个数
  --version.config.spark_job_config.metastore_catalog_id
    optional    string    body    metastore catalog id，即lakeformation catalog id
  --version.config.spark_job_config.metastore_id
    optional    string    body    metastore的id，即lakeformation实例id
  --version.config.spark_job_config.metastore_id
    optional    string    body    Metastore信息，LakeFormation服务的实例Id，即MetaStoreId。
  --version.config.spark_job_config.min_num_executors
    optional    integer    body    executor最少个数
  --version.config.spark_job_config.num_executors
    optional    integer    body    executor数量
  --version.config.spark_job_config.spark_conf
    optional    string    body    自定义的spark配置值
  --version.config.spark_job_config.user_log_path
    optional    string    body    用户日志obs存储位置
  --version.config.timeout_seconds
    optional    integer    body    超时时间，即最长运行时间,超过该事件则终止。 
     可选，默认值为0，值0表示没有超时。
  --version.dependence_framework.[N].name
    optional    string    body    Framework名称
  --version.dependence_framework.[N].version_name
    optional    string    body    Framework版本
  --version.description
    optional    string    body    描述信息
  --version.name
    optional    string    body    作业版本名称,只能包含中文、字母、数字、下划线、中划线、点、空格
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DataArtsFabric UpdateJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DataArtsFabric UpdateJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "current_endpoint_id": "0b5633ba2b904511ad514346f4d23d4b",
    "current_version_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b7",
    "description": "description",
    "name": "name",
    "version": {
      "cap_white_list": [
        {}
      ],
      "config": {
        "max_concurrent_runs": 0,
        "max_retries": 0,
        "python_job_config": {
          "main_arguments": [
            {}
          ],
          "main_file_name": "dir/demo.py",
          "python_packages": [
            {}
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
              "{*}": "value"
            },
            "nsight": "string",
            "pip": [
              {}
            ],
            "py_modules": [
              {}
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
            {}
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
      "dependence_framework": [
        {
          "name": "python",
          "version_name": 36
        }
      ],
      "description": "description",
      "name": "name"
    }
  },
  "path": {
    "job_id": "value",
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DataArtsFabric UpdateJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  id
    string    作业Id
  version_id
    string    作业版本Id
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
  "version_id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b7"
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
