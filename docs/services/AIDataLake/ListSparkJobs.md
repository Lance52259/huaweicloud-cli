# ListSparkJobs

查询工作空间下Spark作业列表，此接口为同步接口。支持按作业ID、作业名称、作业状态、作业类型、创建时间等条件过滤查询，支持分页查询，调用成功后直接返回作业列表数据。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-jobs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间的ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --create_time_after
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之后的作业。
    **约束限制**：不涉及。
    **取值范围**：unix时间戳，单位为毫秒，最小值为1764061598000。
    **默认取值**：不涉及。
  --create_time_before
    optional    integer    query    **参数解释**：用于查询创建时间在该时间点之前的作业。
    **约束限制**：不涉及。
    **取值范围**：unix时间戳，单位为毫秒，最小值为1764061598000。
    **默认取值**：不涉及。
  --create_user_id
    optional    string    query    **参数解释**：Spark作业创建者ID，用于过滤查询指定用户创建的作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --create_user_name
    optional    string    query    **参数解释**：Spark作业创建者名称,用于精确过滤查询指定用户创建的作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
  --endpoint_name
    optional    string    query    **参数解释**：端点名称，用于指定Spark作业执行环境。
    **约束限制**：不涉及。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
    **默认取值**：不涉及。
  --job_id
    optional    string    query    **参数解释**：Spark作业ID，用于精确查询指定作业。
    **约束限制**：不涉及。
    **取值范围**：只能由英文大写字母、英文小写字母、数字及下划线和横线组成，且长度为1~64个字符。
    **默认取值**：不涉及。
  --job_type
    optional    string    query    **参数解释**：作业类型，用于过滤查询指定类型的作业。
    **约束限制**：不涉及。
    **取值范围**：
    - spark_jar_job：Spark jar作业。
    - spark_python_job：Python Spark作业。
    - spark_sql_scripting_job：SQL脚本作业（预留类型）。
    **默认取值**：不涉及。
  --labels
    optional    string    query    **参数解释**：作业标签，用于按标签过滤查询作业。支持多标签过滤，格式为“key=value”，多个标签用逗号分隔。
    **约束限制**：URL中“=”需要转义为“%3D”。例如：labels=k1%3Dv1，k2%3Dv2。
    **取值范围**：长度为1~1024个字符。
    **默认取值**：不涉及。
  --limit
    optional    integer    query    **参数解释**：查询记录数，用于分页查询。
    **约束限制**：不涉及。
    **取值范围**：1~100之间的整数。
    **默认取值**：10。
  --marker
    optional    string    query    **参数解释**：作业ID游标位置，用于分页查询。
    **约束限制**：首次查询可不传或传空字符串，后续查询传入上次返回的next_marker值。
    **取值范围**：采用UUID格式，长度为36个字符，只能由英文大写字母、英文小写字母、数字及下划线和横线组成。
    **默认取值**：不涉及。
  --name
    optional    string    query    **参数解释**：作业名称，用于模糊查询作业。
    **约束限制**：不涉及。
    **取值范围**：长度为0~128个字符。
    **默认取值**：不涉及。
  --page_reverse
    optional    boolean    query    **参数解释**：是否反向分页查询。默认为false，表示正向分页查询。
    当设置为true时，表示查询上一页数据，需要配合marker参数使用。
  --states.[N]
    optional    array<string>    query    **参数解释**：Spark作业状态列表，用于过滤查询指定状态的作业。
    **约束限制**：最多支持查询10种状态。
    **取值范围**：
    - PENDING：启动中。
    - QUEUED：排队中。
    - RUNNING：运行中。
    - CANCELING：取消中。
    - CANCELED：已取消。
    - FAILED：运行失败。
    - SUCCEED：运行成功。
    - QUEUED_TIMEOUT：排队超时。
    - RUNNING_TIMEOUT：运行超时。
```

## 请求示例

1. 执行 `hcloud AIDataLake ListSparkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListSparkJobs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "workspace_id": "value"
  },
  "query": {
    "create_time_after": 1,
    "create_time_before": 1,
    "create_user_id": "value",
    "create_user_name": "value",
    "endpoint_name": "value",
    "job_id": "value",
    "job_type": "value",
    "labels": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "page_reverse": true,
    "states.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud AIDataLake ListSparkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "jobs": [
    {
      "client_token": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
      "create_time": 1698776400000,
      "create_user": {
        "user_id": "user123",
        "user_name": "admin"
      },
      "end_time": 1698776700000,
      "endpoint_name": "my-spark-endpoint",
      "job_id": "80ceaaff-3cfc-4162-a56f-70031ea4fa91",
      "job_type": "spark_jar_job",
      "log_url": "obs://zdf-test/aidatalake/workspace_52edbbd3/spark/endpoint_b242c856/jobs/logs/2026_04_27/80ceaaff-3cfc-4162-a56f-70031ea4fa91/spark.log",
      "name": "spark-job-example",
      "retry_times": 1,
      "start_time": 1698776450000,
      "state": "SUCCEED"
    },
    {
      "client_token": "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy",
      "create_time": 1698776500000,
      "create_user": {
        "user_id": "user456",
        "user_name": "developer"
      },
      "end_time": 1698776700000,
      "endpoint_name": "my-spark-endpoint",
      "job_id": "1ee7d9db-90ec-4b71-89b8-0de936dade77",
      "job_type": "spark_python_job",
      "log_url": "obs://zdf-test/aidatalake/workspace_52edbbd3/spark/endpoint_b242c856/jobs/logs/2026_04_27/1ee7d9db-90ec-4b71-89b8-0de936dade77/spark.log",
      "name": "spark-python-job",
      "retry_times": 1,
      "start_time": 1698776550000,
      "state": "SUCCEED"
    }
  ],
  "page_info": {
    "current_count": 2,
    "next_marker": "1ee7d9db-90ec-4b71-89b8-0de936dade77"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
