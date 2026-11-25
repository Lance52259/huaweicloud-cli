# ListSparkJobs

查询工作空间下Spark作业列表，此接口为同步接口。支持按作业ID、作业名称、作业状态、作业类型、创建时间等条件过滤查询，支持分页查询，调用成功后直接返回作业列表数据。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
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
  --states
    optional    array    query    **参数解释**：Spark作业状态列表，用于过滤查询指定状态的作业。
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

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake ListSparkJobs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake ListSparkJobs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
    "states": [
      "value1"
    ]
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake ListSparkJobs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  page_info
    string    **参数解释**：分页信息，包含上一页游标、下一页游标和当前页记录数。
  page_info.next_marker
    string    **参数解释**：下一页游标，用于标识下一页数据的起始位置。为空表示没有更多数据。
    **取值范围**：采用UUID格式，长度为36个字符，例如：6c98db52-cac2-4ff1-9a91-b7793e95557d。
  page_info.previous_marker
    string    **参数解释**：上一页游标，用于标识上一页数据的起始位置。为空表示当前页是第一页。
    **取值范围**：采用UUID格式，长度为36个字符。
  page_info.current_count
    integer    **参数解释**：当前页数据条数，用于标识当前返回的数据数量。
    **取值范围**：大于等于0的整数，最大不超过100。
  jobs.[N].job_id
    string    **参数解释**：Spark作业ID，用于唯一标识该作业。
    **取值范围**：采用UUID格式，长度为36个字符，例如：80ceaaff-3cfc-4162-a56f-70031ea4fa91。
  jobs.[N].client_token
    string    **参数解释**：Spark作业事务ID，用于防止重复提交。
    **取值范围**：采用UUID格式，长度为36个字符，例如：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx。
  jobs.[N].name
    string    **参数解释**：Spark作业名称，用于标识作业。
    **取值范围**：长度为1~128个字符。
  jobs.[N].endpoint_name
    string    **参数解释**：端点名称，用于指定Spark作业执行环境。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
  jobs.[N].job_type
    string    **参数解释**：作业类型，用于标识作业的类型。
    **取值范围**：
    - spark_jar_job：Spark jar作业。
    - spark_python_job：Python Spark作业。
    - spark_sql_scripting_job：SQL脚本作业（预留类型）。
  jobs.[N].state
    string    **参数解释**：Spark作业状态，用于标识作业当前执行状态。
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
  jobs.[N].state_message
    string    **参数解释**：作业状态消息，当作业异常结束时显示相关信息。
    **取值范围**：长度为0~512个字符。
  jobs.[N].metric_statistics
    string    **参数解释**：作业指标信息，包含CPU、内存使用量。
  jobs.[N].metric_statistics.current_cpu
    integer    **参数解释**：当前CPU使用量，单位毫核。
    **取值范围**：大于等于1000。
  jobs.[N].metric_statistics.current_memory
    integer    **参数解释**：当前内存使用量，单位MB。
    **取值范围**：大于等于1024。
  jobs.[N].metric_statistics.total_cu_seconds
    integer    **参数解释**：估算 CU 秒（折算后的秒数，四舍五入取整，如 262）。
  jobs.[N].retry_times
    integer    **参数解释**：作业重试次数，用于记录作业失败后的重试次数。
    **取值范围**：最小值为0。
  jobs.[N].create_time
    integer    **参数解释**：作业创建时间，用于记录作业提交时间。
    **取值范围**：unix时间戳，单位为毫秒。
  jobs.[N].start_time
    integer    **参数解释**：作业开始运行时间，用于记录作业实际开始执行的时间。
    **取值范围**：unix时间戳，单位为毫秒。
  jobs.[N].end_time
    integer    **参数解释**：作业结束时间，用于记录作业执行完成的时间。
    **取值范围**：unix时间戳，单位为毫秒。
  jobs.[N].create_user.user_id
    string    **参数解释**：创建作业的用户ID，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  jobs.[N].create_user.user_name
    string    **参数解释**：创建作业的用户名称，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  jobs.[N].log_url
    string    **参数解释**：日志归档路径OBS URL，用于查看作业执行日志。
    **取值范围**：OBS URL格式，长度为1~1024个字符。
  jobs.[N].spark_config.{*}
    string    **参数解释**：用户自定义Spark参数配置，敏感配置项已脱敏。Map中的key为Spark配置项名称（如spark.executor.memory），value为对应的配置值，key和value均为字符串，单个长度不超过10240个字符。
  jobs.[N].labels.[N].key
    string    **参数解释**：标签键，用于标识标签的唯一键名。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符。
    **默认取值**：不涉及。
  jobs.[N].labels.[N].value
    string    **参数解释**：标签值，用于标识标签的具体值。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
```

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
