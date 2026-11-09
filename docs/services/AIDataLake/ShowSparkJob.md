# ShowSparkJob

查看指定Spark作业的详细信息，此接口为同步接口。包括作业ID、作业名称、作业状态、作业配置、资源配置、镜像配置等完整信息，调用成功后直接返回作业详细信息。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/spark-jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：Spark作业ID，用于唯一标识作业。
    **约束限制**：不涉及。
    **取值范围**：只能由英文字母、数字、下划线和中划线组成，且长度为1~64个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowSparkJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：Spark作业ID，用于唯一标识该作业。
    **取值范围**：采用UUID格式，长度为36个字符，例如：80ceaaff-3cfc-4162-a56f-70031ea4fa91。
  client_token
    string    **参数解释**：Spark作业事务ID，用于防止重复提交。
    **取值范围**：采用UUID格式，长度为36个字符，例如：xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx。
  name
    string    **参数解释**：Spark作业名称，用于标识作业。
    **取值范围**：长度为1~128个字符。
  endpoint_name
    string    **参数解释**：端点名称，用于指定Spark作业执行环境。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
  catalog_name
    string    **参数解释**：Catalog名称，用于指定作业使用的数据目录。
    **取值范围**：长度为1~128个字符。
  job_agency
    string    **参数解释**：自定义委托的委托名，用于作业操作OBS对象、转储日志、访问DLI元数据等。
    **取值范围**：长度为1~64个字符。
  state
    string    **参数解释**：Spark作业状态，用于标识作业当前执行状态。
    **取值范围**：
    - PENDING：启动中。
    - QUEUED：排队中。
    - RUNNING：运行中。
    - CANCELING：取消中。
    - CANCELED：已取消。
    - FAILED：运行失败。
    - QUEUED_TIMEOUT：排队超时。
    - RUNNING_TIMEOUT：运行超时。
    - SUCCEED：运行成功。
  state_message
    string    **参数解释**：作业状态消息，当作业异常结束时显示相关信息。
    **取值范围**：长度为0~512个字符。
  job_config
    string    **参数解释**：作业配置信息，包含作业类型、入口参数、依赖包等信息。
  job_config.type
    string    -
  job_config.main_class
    string    **参数解释**：Spark Jar作业入口类，用于指定作业的主类名称。
    **取值范围**：完整的Java类路径格式，例如：com.example.SparkJob。
  job_config.main_args.[N]
    array<string>    **参数解释**：Spark Jar作业入口类参数列表，用于传递作业执行参数。
  job_config.main_jar
    string    **参数解释**：Spark Jar作业主类所在Jar包的OBS路径，用于指定作业的主Jar包。
    **取值范围**：OBS URL格式，长度为1~1024个字符，例如：obs://bucket/jars/spark-job.jar。
  job_config.dependency_jars.[N]
    array<string>    **参数解释**：依赖Jar包列表，用于指定Spark作业依赖的Jar包OBS路径。
  job_config.dependency_files.[N]
    array<string>    **参数解释**：依赖文件列表，用于指定Spark作业依赖的文件OBS路径。
  job_config.dependency_archives.[N]
    array<string>    **参数解释**：依赖归档包列表，用于指定Spark作业依赖的归档包OBS路径。
  job_config.dependency_py_files.[N]
    array<string>    **参数解释**：依赖Python文件列表，用于指定Spark作业依赖的Python包OBS路径。
  job_config.main_python_file
    string    **参数解释**：主Python文件路径，用于指定Python Spark作业的主文件OBS路径。
    **取值范围**：OBS URL格式，长度为1~512个字符，例如：obs://bucket/pyspark/pySpark_udf_python.py.
  job_config.main_args.[N]
    array<string>    **参数解释**：Spark Python作业入口类参数列表，用于传递作业执行参数。
  job_config.dependency_jars.[N]
    array<string>    **参数解释**：依赖Jar包列表，用于指定Spark作业依赖的Jar包OBS路径。
  job_config.dependency_files.[N]
    array<string>    **参数解释**：依赖文件列表，用于指定Spark作业依赖的文件OBS路径。
  job_config.dependency_archives.[N]
    array<string>    **参数解释**：依赖归档包列表，用于指定Spark作业依赖的归档包OBS路径。
  job_config.dependency_py_files.[N]
    array<string>    **参数解释**：依赖Python文件列表，用于指定Spark作业依赖的Python包OBS路径。
  job_config.sql_scripting_file
    string    **参数解释**：Spark Script SQL类型作业的SQL脚本文件OBS路径，用于指定作业执行的SQL脚本。
    **取值范围**：OBS URL格式，长度为1~1024个字符，例如：obs://bucket/sparksql/script.sql。
  job_config.sql_scripting_parameters.[N].key
    string    **参数解释**：占位符的键，用于标识SQL脚本中的参数名称。
    **取值范围**：长度为1~128个字符。
  job_config.sql_scripting_parameters.[N].value
    string    **参数解释**：占位符的值，用于传递给SQL脚本的实际参数值。不同类型的数据格式如下：
    - STRING：字符串，例如：“xxx”。
    - DECIMAL：定点数，例如：“12.1”。
    - INTEGER：整数，例如：“13”。
    - DATE：日期时间戳，例如：“1779188276372”。
    - TIMESTAMP：时间戳，例如：“1779188276372”。
    **取值范围**：长度为1~512个字符。
  job_config.sql_scripting_parameters.[N].value_type
    string    **参数解释**：占位符类型，用于标识占位符值的数据类型。
    **约束限制**：不涉及。
    **取值范围**：
      - STRING：字符串类型。
      - DECIMAL：定点数类型。
      - INTEGER：整型类型。
      - DATE：日期类型。
      - TIMESTAMP：时间类型。
    **默认取值**：STRING。
  job_config.dependency_jars.[N]
    array<string>    **参数解释**：依赖Jar包列表，用于指定Spark作业依赖的Jar包OBS路径。
  job_config.sql_scripting_result_to_obs
    boolean    **参数解释**：SQL脚本结果是否写入OBS，用于控制查询结果的输出方式。
    **取值范围**：
    - true：结果写入OBS。
    - false：结果不写入OBS。
  job_config.result.result_format
    string    **参数解释**：查询类SQL结果格式，用于指定结果数据的输出格式。
    **取值范围**：支持csv格式。
  job_config.result.result_path
    string    **参数解释**：查询类SQL结果OBS路径，用于指定结果数据的存储位置。
    **取值范围**：OBS URL格式，长度为1~1024个字符，例如：obs://bucket/results/result.csv.
  resource_config
    string    **参数解释**：资源配置信息，包含Driver和Executor的资源配置。
  resource_config.driver_resource_spec
    string    **参数解释**：Driver资源配置，包含CPU、内存、磁盘等信息。
  resource_config.driver_resource_spec.cpu
    integer    **参数解释**：CPU毫核数，用于指定Driver或Executor的CPU资源。
    **取值范围**：最小值为1,默认值为1000。
  resource_config.driver_resource_spec.memory
    integer    **参数解释**：内存大小，用于指定Driver或Executor的内存资源。
    **取值范围**：单位为MB，最小值为1。默认值为4096。
  resource_config.driver_resource_spec.disk
    integer    **参数解释**：本地磁盘大小，用于指定Driver或Executor的本地磁盘容量。
    **取值范围**：单位为GB，最小值为0。
  resource_config.executor_resource_spec
    string    **参数解释**：Executor资源配置，包含CPU、内存、磁盘等信息。
  resource_config.executor_resource_spec.cpu
    integer    **参数解释**：CPU毫核数，用于指定Driver或Executor的CPU资源。
    **取值范围**：最小值为1,默认值为1000。
  resource_config.executor_resource_spec.memory
    integer    **参数解释**：内存大小，用于指定Driver或Executor的内存资源。
    **取值范围**：单位为MB，最小值为1。默认值为4096。
  resource_config.executor_resource_spec.disk
    integer    **参数解释**：本地磁盘大小，用于指定Driver或Executor的本地磁盘容量。
    **取值范围**：单位为GB，最小值为0。
  resource_config.executor_number
    integer    **参数解释**：Spark作业的最大executor个数，用于动态资源分配。
    **取值范围**：大于0的整数。
    当配置“executor_number”时，表示启用动态资源分配：spark.dynamicAllocation.enabled=true,spark.dynamicAllocation.minExecutor=1,spark.dynamicAllocation.maxExecutors=executor_number,spark.dynamicAllocation.initialExecutors=1。如需修改上述参数，可通过properties字段设置spark相关参数。
  restore_strategy
    string    **参数解释**：运行及恢复策略配置，包含重试次数和间隔等信息。
  restore_strategy.max_retry
    integer    **参数解释**：最大重试次数，用于控制作业失败后的自动重试。
    **取值范围**：大于0表示开启失败重试，0表示不开启重试。
  restore_strategy.retry_delay
    integer    **参数解释**：重试间隔时间，用于指定每次重试之间的等待时间。
    **取值范围**：单位为秒，默认值为30秒。
  restore_strategy.queued_timeout
    integer    **参数解释**：排队超时时间，用于指定作业提交后的最大等待时间。
    **取值范围**：单位为分钟，默认值为180分钟，最小值为10分钟，最大值180分钟。超过此时间作业仍未运行则作业失败。
  restore_strategy.running_timeout
    integer    **参数解释**：运行超时时间，用于指定作业运行的最大时长。
    **取值范围**：单位为分钟，默认值为-1（表示不限制），最小值为10分钟，最大值为525600分钟（10年）。超过此时间作业未结束则作业会取消运行并标记失败。
  spark_config.{*}
    string    **参数解释**：用户自定义Spark参数配置。
    **取值范围**：长度为0~1024个字符。
  metric_statistics
    string    **参数解释**：作业指标信息，包含CPU、内存使用量。
  metric_statistics.current_cpu
    integer    **参数解释**：当前CPU使用量，单位毫核。
    **取值范围**：大于等于1000。
  metric_statistics.current_memory
    integer    **参数解释**：当前内存使用量，单位MB。
    **取值范围**：大于等于1024。
  metric_statistics.total_cu_seconds
    integer    **参数解释**：估算 CU 秒（折算后的秒数，四舍五入取整，如 262）。
  logging_config
    string    **参数解释**：日志配置信息，包含Driver和Executor的日志级别配置。
  logging_config.driver_root_logger_level
    string    **参数解释**：Driver根日志级别，用于控制Driver的整体日志输出级别。
  logging_config.driver_root_logger_level
    string    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  logging_config.driver_loggers_level_of_class.[N].logger_name
    string    **参数解释**：输出日志类的名称，用于指定需要配置日志级别的类。
    **取值范围**：完整的类路径格式，例如：com.aaa.bbb.ccc。长度为1~512个字符。
  logging_config.driver_loggers_level_of_class.[N].logger_level
    string    **参数解释**：日志级别，用于控制该类的日志输出级别。
  logging_config.driver_loggers_level_of_class.[N].logger_level
    string    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  logging_config.executor_root_logger_level
    string    **参数解释**：Executor根日志级别，用于控制Executor的整体日志输出级别。
  logging_config.executor_root_logger_level
    string    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  logging_config.executor_loggers_level_of_class.[N].logger_name
    string    **参数解释**：输出日志类的名称，用于指定需要配置日志级别的类。
    **取值范围**：完整的类路径格式，例如：com.aaa.bbb.ccc。长度为1~512个字符。
  logging_config.executor_loggers_level_of_class.[N].logger_level
    string    **参数解释**：日志级别，用于控制该类的日志输出级别。
  logging_config.executor_loggers_level_of_class.[N].logger_level
    string    **参数解释**：日志级别配置，用于控制日志输出的详细程度。
    **约束限制**：不涉及。
    **取值范围**：
    - DEBUG：调试级别。
    - TRACE：跟踪级别。
    - WARN：警告级别。
    - INFO：信息级别。
    - ERROR：错误级别。
    **默认取值**：INFO。
  image
    string    **参数解释**：镜像配置信息，包含镜像URL和版本信息。
  image.image_id
    string    **参数解释**：镜像ID，唯一标识Spark作业使用的镜像。
    **取值范围**：长度为1~128个字符。
  image.image_version_id
    string    **参数解释**：镜像版本，指定镜像的版本号。
    **取值范围**：长度为1~64个字符。
  image.release_version
    string    **参数解释**：Spark作业的版本信息(AIDalake.xxx(Sparkx.xx.x,JRExx.x))。
    **取值范围**：长度为1~512个字符。
  image.image_version_type
    string    **参数解释**：Spark作业使用的镜像版本类型。
    **取值范围**：
    - STABLE：稳定。
    - RECOMMEND：推荐。
    - BETA：测试。
  retry_times
    integer    **参数解释**：作业重试次数，用于记录作业失败后的重试次数。
    **取值范围**：最小值为0。
  labels.[N].key
    string    **参数解释**：标签键，用于标识标签的名称。
    **取值范围**：长度为1~128个字符。
  labels.[N].value
    string    **参数解释**：标签值，用于标识标签的具体内容。
    **取值范围**：长度为0~512个字符。
  create_time
    integer    **参数解释**：作业创建时间，用于记录作业提交时间。
    **取值范围**：unix时间戳，单位为毫秒。
  start_time
    integer    **参数解释**：作业开始运行时间，用于记录作业实际开始执行的时间。
    **取值范围**：unix时间戳，单位为毫秒。
  end_time
    integer    **参数解释**：作业结束时间，用于记录作业执行完成的时间。
    **取值范围**：unix时间戳，单位为毫秒。
  create_user.user_id
    string    **参数解释**：创建作业的用户ID，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  create_user.user_name
    string    **参数解释**：创建作业的用户名称，用于标识作业创建者。
    **取值范围**：长度为1~256个字符，不涉及字符类型限制。
  log_url
    string    **参数解释**：日志归档路径OBS URL，用于查看作业执行日志。
    **取值范围**：OBS URL格式，长度为1~1024个字符。
  description
    string    **参数解释**：Spark作业描述信息，用于说明作业用途。
    **取值范围**：长度为0~512个字符。
  shared_spark_ui.url
    string    **参数解释**：共享链接凭证。
    **约束限制**：不涉及。
    **取值范围**：共享URL格式，长度为1~1024个字符。
    **默认取值**：不涉及。
  shared_spark_ui.expired_at
    integer    **参数解释**：过期时间时间戳，共享链接使用到该时间之后不可用，毫秒。
    **约束限制**：毫秒时间戳。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
```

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
  "metric_statistics": {
    "current_cpu": 2000,
    "current_memory": 4096,
    "total_cu_seconds": 379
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
  "shared_spark_ui": {
    "expired_at": 1698780000000,
    "url": "https://xxx.region.myhuaweicloud.com/v2/workspaces/{workspace_id}/spark-jobs/{job_id}/shared-spark-ui?token=xxx"
  },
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
