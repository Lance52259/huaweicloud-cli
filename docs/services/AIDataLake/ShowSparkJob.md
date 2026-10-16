# ShowSparkJob

查看指定Spark作业的详细信息，此接口为同步接口。包括作业ID、作业名称、作业状态、作业配置、资源配置、镜像配置等完整信息，调用成功后直接返回作业详细信息。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-jobs/{{job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --job_id
    required    string    path    **参数解释**：Spark作业ID，用于唯一标识作业。
    **约束限制**：不涉及。
    **取值范围**：只能由英文字母、数字、下划线和中划线组成，且长度为1~64个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowSparkJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "catalog_name": "my_catalog",
  "client_token": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
  "create_time": 1698776400000,
  "create_user": {
    "user_id": "user123",
    "user_name": "admin"
  },
  "description": "Spark作业示例。",
  "end_time": 1698776700000,
  "endpoint_name": "my-spark-endpoint",
  "image": {
    "image_id": "spark-image-01",
    "image_version_id": "v3.3.1-hw"
  },
  "job_agency": "my_agency",
  "job_config": {
    "dependency_jars": [
      "obs://my-bucket/jars/utils-1.0.jar"
    ],
    "main_args": [
      "--input",
      "obs://my-bucket/input",
      "--output",
      "obs://my-bucket/output"
    ],
    "main_class": "com.example.SparkJobDriver",
    "main_jar": "obs://my-bucket/jars/spark-job-1.0.jar",
    "type": "spark_jar_job"
  },
  "job_id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
  "labels": [
    {
      "key": "env",
      "value": "production"
    },
    {
      "key": "team",
      "value": "data-team"
    }
  ],
  "log_url": "obs://zdf-test/aidatalake/workspace_52edbbd3/spark/endpoint_b242c856/jobs/logs/2026_04_27/80ceaaff-3cfc-4162-a56f-70031ea4fa91/spark.log",
  "logging_config": {
    "driver_root_logger_level": "INFO",
    "executor_root_logger_level": "INFO"
  },
  "name": "spark-jar-job-example",
  "resource_config": {
    "driver_resource_spec": {
      "cpu": 2000,
      "memory": 4096
    },
    "executor_number": 2,
    "executor_resource_spec": {
      "cpu": 4000,
      "disk": 20,
      "memory": 8192
    }
  },
  "restore_strategy": {
    "max_retry": 3,
    "queued_timeout": 180,
    "retry_delay": 30,
    "running_timeout": 720
  },
  "retry_times": 1,
  "start_time": 1698776450000,
  "state": "SUCCEED",
  "state_message": ""
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter name",
  "solution_msg": "Please check the input parameters according to the documentation(name for spark job)."
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AIDataLake.01011003",
  "error_msg": "auth token not exists in header",
  "solution_msg": "Please check if auth token is included in the request header."
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "AIDataLake.01011005",
  "error_msg": "current account has no permission",
  "solution_msg": "Please connect administrators to add permission."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
