# ShowFlinkJob

获取Flink作业实例的详细信息。此接口为同步接口，响应中包含作业的完整配置和运行状态信息。
可通过[查询Flink作业事件详情列表](ListFlinkJobEvents.xml)接口获取作业运行事件。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`GET /v2/workspaces/{{workspace_id}}/flink-jobs/{{job_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --job_id
    required    string    path    **参数解释**：Flink作业ID，用于唯一标识一个Flink作业，可通过[查询Flink作业列表](ListFlinkJobs.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：采用UUIDv7格式，固定36个字符。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
```

## 请求示例

```bash
hcloud AIDataLake ShowFlinkJob --cli-profile=profileName --job_id=value --workspace_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    **参数解释**：Flink作业ID。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
  client_token
    string    **参数解释**：客户端Token，用于接口调用幂等校验。
    **取值范围**：长度为1~64个字符，只能由英文字母、数字、下划线和中划线组成。
  name
    string    **参数解释**：作业名称。
    **取值范围**：1~128个字符，以字母或数字开头和结尾，中间可包含字母、数字、下划线和中划线。
  deployment_id
    string    **参数解释**：已部署作业ID。
    **取值范围**：1~64个字符，支持字母、数字、下划线和中划线。
  endpoint_id
    string    **参数解释**：作业运行的端点ID。
    **取值范围**：采用UUID格式，固定36个字符。
  endpoint_name
    string    **参数解释**：作业运行的端点名称。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
  status
    string    **参数解释**：作业状态信息。
  status.state
    string    **参数解释**：作业当前状态。
    **取值范围**：
      - CREATED：已创建。
      - STARTING：启动中。
      - RUNNING：运行中。
      - CANCELLING：停止中。
      - FAILED：已失败。
      - CANCELLED：已停止。
      - FINISHED：已完成。
  status.state
    string    **参数解释**：作业状态的枚举字段。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATED：已创建。
      - STARTING：启动中。
      - RUNNING：运行中。
      - CANCELLING：停止中。
      - FAILED：已失败。
      - CANCELLED：已停止。
      - FINISHED：已完成。
    **默认取值**：不涉及。
  status.state_message
    string    **参数解释**：状态消息详情，包含状态变更的补充说明或错误信息。
    **取值范围**：0~1024个字符。
  job_agency
    string    **参数解释**：用户自定义委托名称，用于授权作业访问OBS等外部资源，不指定时默认使用端点委托。
    **取值范围**：1~64个字符。
  obs_bucket_name
    string    **参数解释**：OBS桶名称，用于存储作业的Checkpoint、日志等数据。
    **取值范围**：1~512个字符。
  job_config
    string    **参数解释**：作业配置参数，用于指定Flink作业的类型和执行参数。根据作业类型自动选择对应的参数结构：FLINK_SQL_JOB对应ShowFlinkSqlParameterResponse，FLINK_JAR_JOB对应ShowFlinkJarParameterResponse，FLINK_SQL_GATEWAY对应ShowFlinkSqlGatewayParameterResponse，FLINK_PYTHON_JOB对应ShowFlinkPythonParameterResponse。
  job_config.type
    string    -
  job_config.type
    string    **参数解释**：作业类型，用于区分SQL作业、Jar作业和SQL Gateway作业。
    **约束限制**：不涉及。
    **取值范围**：
      - FLINK_SQL_JOB：SQL作业。
  job_config.sql_script_file
    string    **参数解释**：SQL脚本所在的OBS文件路径，用于指定SQL作业的脚本文件。
    **取值范围**：OBS URL格式，长度为1~512个字符，以obs://开头。
  job_config.dependency_jars.[N]
    array<string>    **参数解释**：SQL作业依赖的JAR包OBS路径列表，用于指定作业运行所需的依赖JAR包，单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
  job_config.dependency_files.[N]
    array<string>    **参数解释**：SQL作业依赖文件的OBS路径列表，用于指定作业运行所需的依赖文件。
  job_config.python_parameter.python_archives.[N]
    array<string>    **参数解释**：Python归档文件的OBS路径列表，用于指定Python运行环境或数据文件的压缩包。
  job_config.python_parameter.python_libraries.[N]
    array<string>    **参数解释**：第三方Python依赖的OBS路径列表，用于指定Python UDF所需的依赖。
  job_config.type
    string    **参数解释**：作业类型，用于区分SQL作业、Jar作业和SQL Gateway作业。
    **约束限制**：不涉及。
    **取值范围**：
      - FLINK_JAR_JOB：Jar作业。
  job_config.main_jar
    string    **参数解释**：JAR作业主类所在JAR包的OBS路径，用于指定作业的入口JAR包。
    **取值范围**：长度为1~512个字符，以obs://开头。
  job_config.main_class
    string    **参数解释**：JAR作业入口类名称，用于指定作业的入口类。
    **取值范围**：长度不超过512个字符。
  job_config.main_args.[N]
    array<string>    **参数解释**：JAR作业入口类参数，用于传递运行参数。
  job_config.dependency_jars.[N]
    array<string>    **参数解释**：JAR作业依赖JAR包的OBS路径，用于指定作业运行所需的依赖JAR包。
  job_config.dependency_files.[N]
    array<string>    **参数解释**：JAR作业依赖文件的OBS路径列表，用于指定作业运行所需的依赖文件。
  job_config.python_parameter.python_archives.[N]
    array<string>    **参数解释**：Python归档文件的OBS路径列表，用于指定Python运行环境或数据文件的压缩包。
  job_config.python_parameter.python_libraries.[N]
    array<string>    **参数解释**：第三方Python依赖的OBS路径列表，用于指定Python UDF所需的依赖。
  job_config.type
    string    **参数解释**：作业类型。
    **约束限制**：不涉及。
    **取值范围**：
      - FLINK_SQL_GATEWAY：SQL Gateway作业。
  job_config.sql_gateway_config
    string    **参数解释**：SQL Gateway连接信息，包含访问域名与脱敏后的鉴权Token。
  job_config.sql_gateway_config.host
    string    **参数解释**：SQL Gateway的访问Host，格式为sql-gateway-{jobId}。
    **取值范围**：长度为1~253个字符。
  job_config.sql_gateway_config.sql_gateway_token
    string    **参数解释**：SQL Gateway鉴权Token。
    **取值范围**：已配置时固定返回 ******；未配置时不返回该字段。
  job_config.idle_enabled
    boolean    **参数解释**：是否开启空闲自动释放。
    **取值范围**：
      - true：开启空闲自动释放。
      - false：关闭空闲自动释放。
  job_config.idle_timeout
    integer    **参数解释**：最大空闲时长，单位为分钟。空闲指会话内没有正在运行的作业，创建会话等其他操作不计为非空闲。
    **取值范围**：10~1440。
  job_config.type
    string    **参数解释**：作业类型。
    **约束限制**：不涉及。
    **取值范围**：
      - FLINK_PYTHON_JOB：Flink Python作业。
  job_config.python_job_file
    string    **参数解释**：Python作业文件的OBS路径，用于指定Python作业的入口脚本或作业包。
    **取值范围**：长度为1~512个字符，以obs://开头。
  job_config.entry_module
    string    **参数解释**：Python程序入口模块名，用于指定作业包内的入口模块。
    **取值范围**：长度为1~512个字符。
  job_config.main_args.[N]
    array<string>    **参数解释**：Python作业入口参数，用于传递运行参数。
  job_config.dependency_jars.[N]
    array<string>    **参数解释**：Python作业依赖的第三方Java JAR包OBS路径列表。
  job_config.dependency_files.[N]
    array<string>    **参数解释**：Python作业附加依赖文件的OBS路径列表。
  job_config.python_archives.[N]
    array<string>    **参数解释**：Python归档文件的OBS路径列表，用于指定Python运行环境或数据文件的压缩包。
  job_config.python_libraries.[N]
    array<string>    **参数解释**：第三方Python依赖的OBS路径列表，用于指定Python UDF所需的依赖。
  resource_config
    string    **参数解释**：资源配置，包含作业的并行度和各组件资源规格。
  resource_config.parallelism
    integer    **参数解释**：作业并行度。
    **取值范围**：1~1000。
  resource_config.jobmanager_resource_spec
    string    **参数解释**：JobManager的资源规格，包含CPU、内存、磁盘等信息。
  resource_config.jobmanager_resource_spec.cpu
    integer    **参数解释**：CPU毫核数，单位为毫核。
    **取值范围**：500~48000。
  resource_config.jobmanager_resource_spec.memory
    integer    **参数解释**：内存大小，单位为MB。
    **取值范围**：2048~393216。
  resource_config.jobmanager_resource_spec.disk
    integer    **参数解释**：Pod临时存储容量，单位为GB。
    **取值范围**：30~1024。
  resource_config.taskmanager_resource_spec
    string    **参数解释**：TaskManager的资源规格，包含CPU、内存、磁盘等信息。
  resource_config.taskmanager_resource_spec.cpu
    integer    **参数解释**：CPU毫核数，单位为毫核。
    **取值范围**：500~48000。
  resource_config.taskmanager_resource_spec.memory
    integer    **参数解释**：内存大小，单位为MB。
    **取值范围**：2048~393216。
  resource_config.taskmanager_resource_spec.disk
    integer    **参数解释**：Pod临时存储容量，单位为GB。
    **取值范围**：30~1024。
  resource_config.sql_gateway_resource_spec
    string    **参数解释**：SQL Gateway 的资源规格，包含CPU和内存配额。
  resource_config.sql_gateway_resource_spec.cpu
    integer    **参数解释**：CPU毫核数，单位为毫核。
    **取值范围**：500~47500。
  resource_config.sql_gateway_resource_spec.memory
    integer    **参数解释**：内存大小，单位为MB。
    **取值范围**：2048~391168。
  image_config
    string    **参数解释**：镜像配置，包含Flink作业运行所需的镜像信息。
  image_config.image_id
    string    **参数解释**：镜像ID，Flink作业运行所使用的镜像。
    **取值范围**：长度为2~64个字符。
  image_config.image_version_id
    string    **参数解释**：镜像版本ID，Flink作业运行所使用的镜像版本。
    **取值范围**：长度为2~64个字符。
  image_config.release_version
    string    **参数解释**：Flink作业的版本信息，格式为AIDataLake.<平台版本>(Flink<Flink版本>,JRE<JRE版本>)，例如AIDataLake.26.9.0(Flink1.20.0,JRE21)。
    **取值范围**：长度为1~512个字符。
  image_config.image_version_type
    string    **参数解释**：Flink作业使用的镜像版本类型。
    **取值范围**：
      - STABLE：稳定版。
      - RECOMMEND：推荐版。
      - BETA：测试版。
  flink_config.{*}
    string    **参数解释**：Flink配置参数，为键值对形式。key为Flink配置项名称（如taskmanager.numberOfTaskSlots）；value为对应配置值，长度1~1024个字符。除用户配置项外，还包含系统自动补充的保留参数（如execution.checkpointing.dir、execution.checkpointing.savepoint-dir、high-availability.storageDir，由系统根据作业配置自动生成）。
  execution_mode
    string    **参数解释**：Flink作业的执行模式。
    **取值范围**：
      - STREAMING：流模式。
      - BATCH：批模式。
  execution_mode
    string    **参数解释**：执行模式枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - STREAMING：流模式。
      - BATCH：批模式。
    **默认取值**：不涉及。
  restore_strategy
    string    **参数解释**：恢复策略配置，包含Flink作业的状态恢复类型及各类型对应的参数。
  restore_strategy.restore_type
    string    **参数解释**：恢复类型，作业的恢复策略。
    **取值范围**：
      - NONE：无状态启动。
      - FROM_SAVEPOINT_ID：从指定Savepoint快照恢复。
      - FROM_CHECKPOINT_PATH：从指定Checkpoint路径恢复。
      - FROM_SPECIFIED_TIMESTAMP：从指定时间戳恢复。
  restore_strategy.restore_type
    string    **参数解释**：Flink作业恢复类型枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - NONE：无状态启动。
      - FROM_SAVEPOINT_ID：从指定快照恢复。
      - FROM_CHECKPOINT_PATH：从指定Checkpoint路径恢复。
      - FROM_SPECIFIED_TIMESTAMP：从指定时间戳恢复。
    **默认取值**：NONE。
  restore_strategy.savepoint_id
    string    **参数解释**：Savepoint的ID，唯一标识一个快照。当restore_type为FROM_SAVEPOINT_ID时返回。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
  restore_strategy.checkpoint_path
    string    **参数解释**：Checkpoint的存储路径，指向_metadata文件的上一级目录。仅当restore_type为FROM_CHECKPOINT_PATH时返回。
    **取值范围**：1~512个字符，需以obs://开头。
  restore_strategy.allow_non_restored_state
    boolean    **参数解释**：允许忽略部分算子状态。仅当restore_type为FROM_SAVEPOINT_ID或FROM_CHECKPOINT_PATH时返回。
    **取值范围**：
      - true：允许忽略部分算子状态。设为true时，如果快照中包含当前作业不再使用的算子状态，将跳过这些状态而非报错。
      - false：不允许忽略算子状态。
  restore_strategy.job_start_time_in_ms
    integer    **参数解释**：源表的数据消费起始时间戳，用于指定作业启动后从源表的哪个时间点开始消费数据。仅当restore_type为FROM_SPECIFIED_TIMESTAMP时返回，且仅支持Kafka源表。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  logging_config
    string    **参数解释**：日志配置，包含根目录日志级别和自定义日志类级别。
  logging_config.root_logger_level
    string    **参数解释**：根目录日志级别。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
  logging_config.root_logger_level
    string    **参数解释**：Flink作业可控制的日志等级枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
    **默认取值**：INFO。
  logging_config.log4j_loggers.[N].logger_name
    string    **参数解释**：日志类名称。
    **取值范围**：1~256个字符。
  logging_config.log4j_loggers.[N].logger_level
    string    **参数解释**：日志级别。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
  logging_config.log4j_loggers.[N].logger_level
    string    **参数解释**：Flink作业可控制的日志等级枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
    **默认取值**：INFO。
  metric
    string    **参数解释**：作业指标信息。
  metric.total_memory
    integer    **参数解释**：总内存，单位MB。
    **取值范围**：0~9223372036854775807。
  metric.total_cpu
    integer    **参数解释**：总CPU，单位毫核。
    **取值范围**：0~9223372036854775807。
  metric.total_disk
    integer    **参数解释**：总磁盘容量，单位GB。
    **取值范围**：0~9223372036854775807。
  create_time
    integer    **参数解释**：创建时间戳。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  create_user
    string    **参数解释**：创建者信息。
  create_user.user_id
    string    **参数解释**：创建者用户ID，用于标识作业的创建者。
    **取值范围**：长度为1~128个字符，只能由英文字母和数字组成。
  create_user.user_name
    string    **参数解释**：创建者用户名称，用于显示作业的创建者名称。
    **取值范围**：长度为0~128个字符。
  update_time
    integer    **参数解释**：更新时间戳。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
  update_user
    string    **参数解释**：更新者信息。
  update_user.user_id
    string    **参数解释**：更新者用户ID，用于标识作业的更新者。
    **取值范围**：长度为1~128个字符，只能由英文字母和数字组成。
  update_user.user_name
    string    **参数解释**：更新者用户名称，用于显示作业的更新者名称。
    **取值范围**：长度为0~128个字符。
  log_url
    string    **参数解释**：日志归档路径OBS URL，用于查看作业执行日志。
    **取值范围**：OBS URL格式，长度为1~1024个字符。
  labels.[N].key
    string    **参数解释**：标签键。
    **约束限制**：不涉及。
    **取值范围**：1~128个字符，不支持输入等号。
    **默认取值**：不涉及。
  labels.[N].value
    string    **参数解释**：标签值。
    **约束限制**：不涉及。
    **取值范围**：1~512个字符，字符组成不限制。
    **默认取值**：不涉及。
  description
    string    **参数解释**：描述信息。
    **取值范围**：1~512个字符。
  alert_enabled
    boolean    **参数解释**：该作业是否开启失败告警通知。
    **取值范围**：
      - true：开启。作业运行失败或提交失败时会向客户发送告警通知。
      - false：关闭。作业失败时不发送告警通知。
    **默认取值**：false，不指定时默认关闭。
  start_time
    integer    **参数解释**：作业开始运行的时间戳（进入RUNNING状态的时间）。
    **取值范围**：0 ~ 4102416000000，13位毫秒时间戳。
  end_time
    integer    **参数解释**：作业结束时间戳（进入终态 FINISHED/CANCELLED/FAILED的时间）。
    **取值范围**：0 ~ 4102416000000，13位毫秒时间戳。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "client_token": "019f8cc4-1cf2-xxxx-xxxx-bf8634076872",
  "create_time": 1705896000000,
  "create_user": {
    "user_id": "001",
    "user_name": "testuser"
  },
  "description": "测试Flink作业。",
  "end_time": 0,
  "endpoint_id": "4702a179-xxxx-xxxx-81c3-6cd4d8090671",
  "endpoint_name": "test-endpoint",
  "execution_mode": "STREAMING",
  "flink_config": {
    "execution.checkpointing.dir": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/checkpoint/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
    "execution.checkpointing.num-retained": "6",
    "execution.checkpointing.savepoint-dir": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/savepoint/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
    "high-availability.storageDir": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/ha/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
    "taskmanager.numberOfTaskSlots": "1"
  },
  "image_config": {
    "image_id": "de67c4dc-xxxx-xxxx-xxxx-db12828dab7a",
    "image_version_id": "e0ebd72a-xxxx-xxxx-xxxx-1252617297fb",
    "image_version_type": "STABLE",
    "release_version": "AIDataLake.26.9.0(Flink1.20.0,JRE21)"
  },
  "job_agency": "test-agency",
  "job_config": {
    "sql_script_file": "obs://my-flink-bucket/path/to/script.sql",
    "type": "FLINK_SQL_JOB"
  },
  "job_id": "019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
  "log_url": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/logs/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2",
  "logging_config": {
    "root_logger_level": "INFO"
  },
  "metric": {
    "total_cpu": 2000,
    "total_disk": 60,
    "total_memory": 8192
  },
  "name": "test-flink-job",
  "obs_bucket_name": "my-flink-bucket",
  "resource_config": {
    "jobmanager_resource_spec": {
      "cpu": 1000,
      "disk": 30,
      "memory": 4096
    },
    "parallelism": 1,
    "taskmanager_resource_spec": {
      "cpu": 1000,
      "disk": 30,
      "memory": 4096
    }
  },
  "restore_strategy": {
    "restore_type": "NONE"
  },
  "start_time": 1705896545546,
  "status": {
    "state": "RUNNING"
  },
  "update_time": 1705896000000,
  "update_user": {
    "user_id": "001",
    "user_name": "testuser"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AIDataLake.01011001",
  "error_msg": "Invalid parameter",
  "solution_msg": "Please check the input parameters according to the documentation."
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
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AIDataLake.01051001",
  "error_msg": "Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 does not exist",
  "solution_msg": "Please check if Flink job 019f609a-e90c-xxxx-xxxx-a4ec9018e7f2 is entered correctly or has been deleted."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AIDataLake.01010001",
  "error_msg": "Internal system error",
  "solution_msg": "Contact operations for analysis."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
