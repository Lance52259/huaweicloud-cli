# RunFlinkJob

创建并启动Flink作业实例。此接口为异步接口，响应仅表示作业创建请求已接收，作业实际运行状态可通过[查询Flink作业状态](ShowFlinkJobState.xml)接口查询。
支持多种作业类型：
- FLINK_SQL_JOB：SQL作业。
- FLINK_JAR_JOB：JAR作业。
- FLINK_SQL_GATEWAY：SQL Gateway作业。
- FLINK_PYTHON_JOB：Python作业。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/flink-jobs`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Client-Token
    optional    string    header    **参数解释**：幂等性校验唯一标识，非必填。1小时内携带相同token的请求，将视为重复请求，返回上一次成功的响应结果。
    **约束限制**：长度0-128。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --workspace_id
    required    string    path    **参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --endpoint_name
    required    string    body    **参数解释**：作业运行的端点名称，用于指定作业执行环境。可通过[查询端点列表](ListV2Endpoints.xml)或[查询所有端点列表](ListV2AllEndpoints.xml)接口获取。
    **约束限制**：不涉及。
    **取值范围**：只能由英文小写字母、数字及中划线组成，以英文小写字母开头，以英文小写字母或数字结尾，且长度为1~63个字符。
    **默认取值**：不涉及。
  --job_config
    required    string    body    **参数解释**：作业配置参数，用于指定Flink作业的类型和执行参数。根据作业类型自动选择对应的参数结构：FLINK_SQL_JOB对应FlinkSqlParameter，FLINK_JAR_JOB对应FlinkJarParameter，FLINK_SQL_GATEWAY对应FlinkSqlGatewayParameter，FLINK_PYTHON_JOB对应FlinkPythonParameter。
    **约束限制**：不涉及。
  --job_config.main_jar
    required    string    body    **参数解释**：JAR作业主类所在JAR包的OBS路径，用于指定作业的入口JAR包。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符，以obs://开头。
    **默认取值**：不涉及。
  --job_config.python_job_file
    required    string    body    **参数解释**：Python作业文件的OBS路径，用于指定Python作业的入口脚本或作业包。
    **约束限制**：以 .py 结尾时不允许配置 entry_module；非 .py 时必须配置 entry_module。
    **取值范围**：长度为1~512个字符，以obs://开头。
    **默认取值**：不涉及。
  --job_config.sql_script_file
    required    string    body    **参数解释**：SQL脚本所在的OBS文件路径，用于指定SQL作业的脚本文件。
    **约束限制**：不涉及。
    **取值范围**：OBS URL格式，长度为1~512个字符，以obs://开头。
    **默认取值**：不涉及。
  --job_config.type
    required    string    body    -
  --name
    required    string    body    **参数解释**：作业名称，用于标识Flink作业。
    **约束限制**：不涉及。
    **取值范围**：长度为1~128个字符，以字母或数字开头和结尾，中间可包含字母、数字、下划线和中划线。
    **默认取值**：不涉及。
  --alert_enabled
    optional    boolean    body    **参数解释**：是否对该作业开启失败告警通知，用于按作业控制是否向客户发送告警消息。
    **约束限制**：仅提交作业时指定，作业运行期间不支持修改。
    **取值范围**：
      - true：开启。作业运行失败或提交失败时，通过消息中心向客户发送告警通知。
      - false：关闭。该作业失败时不发送告警通知。
    **默认取值**：false，不指定时默认关闭（不发送该作业的失败告警通知），需要告警时显式指定为 true。
  --autoscaling_policy
    optional    string    body    **参数解释**：自动调优配置，用于自动调整作业并行度。不指定时默认不开启自动扩缩容。
    **约束限制**：不涉及。
  --autoscaling_policy.custom_config.{*}
    optional    string    body    **参数解释**：用户自定义的自动调优配置参数，为键值对形式，传入Flink Kubernetes Operator支持的job.autoscaler.*参数。最多支持50个参数，每个值长度为1~1024个字符。
    **约束限制**：采用全量替换模式，传入该字段时以本次传入内容为准；不传该字段时不修改自定义自动调优配置。参数名必须以job.autoscaler.开头。结构化字段同名键（job.autoscaler.enabled、job.autoscaler.vertex.max-parallelism、job.autoscaler.quota.cpu、job.autoscaler.quota.memory）配置不生效。
  --autoscaling_policy.enabled
    optional    boolean    body    **参数解释**：自动调优开关。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启自动调优。
      - false：关闭自动调优。
    **默认取值**：false。
  --autoscaling_policy.quota_cpu
    optional    integer    body    **参数解释**：CPU配额（单位：毫核）。
    **约束限制**：不涉及。
    **取值范围**：500~40000000。
    **默认取值**：16000。
  --autoscaling_policy.quota_memory
    optional    integer    body    **参数解释**：内存配额（单位：MB）。
    **约束限制**：不涉及。
    **取值范围**：2048~81920000。
    **默认取值**：65536。
  --autoscaling_policy.vertex_max_parallelism
    optional    integer    body    **参数解释**：算子最大并行度。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：1000。
  --deployment_id
    optional    string    body    **参数解释**：已部署作业ID，用于关联聚合Flink实例。
    **约束限制**：不涉及。
    **取值范围**：长度为1~64个字符，只能由英文字母、数字、下划线和中划线组成。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：描述信息，用于说明作业用途。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  --execution_mode
    optional    string    body    **参数解释**：执行模式，用于指定Flink作业的执行模式。
    **约束限制**：不涉及。
    **取值范围**：
      - STREAMING：流模式。
      - BATCH：批模式。
    **默认取值**：STREAMING。
  --execution_mode
    optional    string    body    **参数解释**：执行模式枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - STREAMING：流模式。
      - BATCH：批模式。
    **默认取值**：不涉及。
  --flink_config.{*}
    optional    string    body    **参数解释**：用户自定义的Flink配置参数，为键值对形式。最多支持100个参数，每个值长度为1~1024个字符。不允许配置execution.checkpointing.dir、execution.checkpointing.savepoint-dir、high-availability.storageDir等系统保留参数，上述系统保留参数由平台根据端点配置自动填充并在查询响应中返回，无需用户配置。
    **约束限制**：不涉及。
  --image_config
    optional    string    body    **参数解释**：镜像配置，用于指定Flink作业运行所需的镜像信息。不指定时系统将根据端点配置自动选择默认镜像。
    **约束限制**：不涉及。
  --image_config.image_id
    optional    string    body    **参数解释**：镜像ID，用于指定Flink作业运行所需的镜像。须为平台镜像管理中已存在的镜像，传入不存在的镜像时接口返回错误，可通过平台镜像管理功能获取。
    **约束限制**：须与image_version_id配合使用，二者对应的镜像版本须已存在。
    **取值范围**：长度为2~64个字符，字符组成不限制。
    **默认取值**：不涉及。
  --image_config.image_version_id
    optional    string    body    **参数解释**：镜像版本ID，用于指定Flink作业运行所需的镜像版本。须为平台镜像管理中已存在的镜像版本，传入不存在的镜像版本时接口返回错误，可通过平台镜像管理功能获取。
    **约束限制**：须与image_id配合使用，二者对应的镜像版本须已存在。
    **取值范围**：长度为2~64个字符，字符组成不限制。
    **默认取值**：不涉及。
  --job_agency
    optional    string    body    **参数解释**：用户自定义委托名称，用于授权作业访问OBS等外部资源。
    **约束限制**：须为当前租户下已存在的委托，系统管理委托不可用于提交作业。
    **取值范围**：长度为1~64个字符，字符组成不限制。
    **默认取值**：不指定时默认使用端点作业委托。
  --job_config.dependency_files.[N]
    optional    array<string>    body    **参数解释**：JAR作业依赖文件的OBS路径列表，用于指定作业运行所需的依赖文件，单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
    **约束限制**：依赖文件数量不能超过100个。
  --job_config.dependency_files.[N]
    optional    array<string>    body    **参数解释**：Python作业依赖文件的OBS路径列表，用于指定作业运行所需的依赖文件，单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
    **约束限制**：依赖文件数量不能超过100个。
  --job_config.dependency_files.[N]
    optional    array<string>    body    **参数解释**：SQL作业依赖文件的OBS路径列表，用于指定作业运行所需的依赖文件。
    **约束限制**：依赖文件数量不能超过100个。单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **参数解释**：JAR作业依赖JAR包的OBS路径列表，用于指定作业运行所需的依赖JAR包，单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
    **约束限制**：依赖JAR包数量不能超过100个。
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **参数解释**：Python作业依赖JAR包的OBS路径列表，用于指定作业运行所需的依赖JAR包，单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
    **约束限制**：依赖JAR包数量不能超过100个。
  --job_config.dependency_jars.[N]
    optional    array<string>    body    **参数解释**：SQL作业依赖的JAR包OBS路径列表，用于指定作业运行所需的依赖JAR包，单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
    **约束限制**：依赖JAR包数量不能超过100个。
  --job_config.entry_module
    optional    string    body    **参数解释**：Python程序入口模块名，用于指定作业包内的入口模块。
    **约束限制**：python_job_file 以 .py 结尾时必须为空；非 .py 时必填。
    **取值范围**：长度为1~512个字符。
    **默认取值**：不涉及。
  --job_config.idle_enabled
    optional    boolean    body    **参数解释**：是否开启空闲自动释放。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启空闲自动释放。
      - false：关闭空闲自动释放。
    **默认取值**：false。
  --job_config.idle_timeout
    optional    integer    body    **参数解释**：最大空闲时长，单位为分钟，用于指定SQL Gateway空闲多长时间后自动停止。空闲指会话内没有正在运行的作业，创建会话等其他操作不计为非空闲。
    **约束限制**：不涉及。
    **取值范围**：10~1440。
    **默认取值**：30。
  --job_config.main_args.[N]
    optional    array<string>    body    **参数解释**：JAR作业入口类参数列表，按数组顺序传入。
    **约束限制**：参数数量不能超过100个。
  --job_config.main_args.[N]
    optional    array<string>    body    **参数解释**：Python作业入口参数，多个参数之间空格分隔。
    **约束限制**：参数数量不能超过100个。
  --job_config.main_class
    optional    string    body    **参数解释**：JAR作业入口类全限定名，用于指定作业的入口类。当主程序包manifest中已指定主类时可省略。
    **约束限制**：不涉及。
    **取值范围**：长度为1~512个字符，字符组成不限制。
    **默认取值**：不涉及。
  --job_config.python_archives.[N]
    optional    array<string>    body    **参数解释**：Python归档文件的OBS路径列表，用于指定Python运行环境或数据文件的压缩包。
    **约束限制**：归档文件数量不能超过100个。
  --job_config.python_libraries.[N]
    optional    array<string>    body    **参数解释**：第三方Python依赖的OBS路径列表，用于指定Python UDF所需的依赖。
    **约束限制**：依赖文件数量不能超过100个。
  --job_config.python_parameter.python_archives.[N]
    optional    array<string>    body    **参数解释**：Python归档文件的OBS路径列表，用于指定Python运行环境或数据文件的压缩包。
    **约束限制**：归档文件数量不能超过100个。单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
  --job_config.python_parameter.python_archives.[N]
    optional    array<string>    body    **参数解释**：Python归档文件的OBS路径列表，用于指定Python运行环境或数据文件的压缩包。
    **约束限制**：归档文件数量不能超过100个。单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
  --job_config.python_parameter.python_libraries.[N]
    optional    array<string>    body    **参数解释**：第三方Python依赖的OBS路径列表，用于指定Python UDF所需的依赖。
    **约束限制**：依赖文件数量不能超过100个。单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
  --job_config.python_parameter.python_libraries.[N]
    optional    array<string>    body    **参数解释**：第三方Python依赖的OBS路径列表，用于指定Python UDF所需的依赖。
    **约束限制**：依赖文件数量不能超过100个。单个路径为OBS URL格式，长度为1~512个字符，以obs://开头。
  --job_config.sql_gateway_token
    optional    string    body    **参数解释**：用户自定义的SQL Gateway访问鉴权Token，调用方通过HTTP请求头 Authorization: Bearer {token} 携带。
    **约束限制**：不涉及。
    **取值范围**：长度为1~256个字符。
    **默认取值**：不涉及。
  --job_config.type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：固定值为 FLINK_SQL_GATEWAY。
    **取值范围**：不涉及。
    **默认取值**：FLINK_SQL_GATEWAY。
  --job_config.type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：固定值为 FLINK_PYTHON_JOB。
    **取值范围**：不涉及。
    **默认取值**：FLINK_PYTHON_JOB。
  --job_config.type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：固定值为 FLINK_SQL_JOB。
    **取值范围**：不涉及。
    **默认取值**：FLINK_SQL_JOB。
  --job_config.type
    optional    string    body    **参数解释**：作业类型。
    **约束限制**：固定值为 FLINK_JAR_JOB。
    **取值范围**：不涉及。
    **默认取值**：FLINK_JAR_JOB。
  --labels.[N].key
    optional    string    body    **参数解释**：标签键。
    **约束限制**：不涉及。
    **取值范围**：1~128个字符，不支持输入等号。
    **默认取值**：不涉及。
  --labels.[N].value
    optional    string    body    **参数解释**：标签值。
    **约束限制**：不涉及。
    **取值范围**：1~512个字符，字符组成不限制。
    **默认取值**：不涉及。
  --logging_config
    optional    string    body    **参数解释**：日志配置，可设置根目录日志级别和自定义日志类级别。
    **约束限制**：不涉及。
  --logging_config.log4j_loggers.[N].logger_level
    optional    string    body    **参数解释**：Flink作业可控制的日志等级枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
    **默认取值**：INFO。
  --logging_config.log4j_loggers.[N].logger_level
    optional    string    body    **参数解释**：输出日志级别，用于控制该类的日志输出级别。
    **约束限制**：不涉及。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
    **默认取值**：不涉及。
  --logging_config.log4j_loggers.[N].logger_name
    optional    string    body    **参数解释**：输出日志类的名称，用于指定需要配置日志级别的类。
    **约束限制**：不涉及。
    **取值范围**：1~256个字符，字符组成不限制。
    **默认取值**：不涉及。
  --logging_config.root_logger_level
    optional    string    body    **参数解释**：根目录日志级别配置，用于控制作业的整体日志输出级别。
    **约束限制**：不涉及。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
    **默认取值**：不涉及。
  --logging_config.root_logger_level
    optional    string    body    **参数解释**：Flink作业可控制的日志等级枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - TRACE：跟踪。
      - DEBUG：调试。
      - INFO：信息。
      - WARN：警告。
      - ERROR：错误。
    **默认取值**：INFO。
  --resource_config
    optional    string    body    **参数解释**：资源配置，配置作业的并行度和各组件资源规格。
    **约束限制**：不涉及。
  --resource_config.jobmanager_resource_spec
    optional    string    body    **参数解释**：JobManager的资源规格，包含CPU、内存、磁盘等信息。
    **约束限制**：不涉及。
  --resource_config.jobmanager_resource_spec.cpu
    optional    integer    body    **参数解释**：CPU毫核数，单位为毫核，用于指定JobManager或TaskManager的CPU资源。
    **约束限制**：不涉及。
    **取值范围**：500~48000。
    **默认取值**：1000。
  --resource_config.jobmanager_resource_spec.disk
    optional    integer    body    **参数解释**：Pod临时存储容量，单位为GB，用于存放作业运行时的临时文件，临时存储不持久化。
    **约束限制**：不涉及。
    **取值范围**：30~1024。
    **默认取值**：30。
  --resource_config.jobmanager_resource_spec.memory
    optional    integer    body    **参数解释**：内存大小，单位为MB，用于指定JobManager或TaskManager的内存资源。
    **约束限制**：不涉及。
    **取值范围**：2048~393216。
    **默认取值**：4096。
  --resource_config.parallelism
    optional    integer    body    **参数解释**：作业并行度，决定作业的并发处理能力。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：1。
  --resource_config.sql_gateway_resource_spec
    optional    string    body    **参数解释**：SQL Gateway的资源规格，仅FLINK_SQL_GATEWAY类型使用。
    **约束限制**：不涉及。
  --resource_config.sql_gateway_resource_spec.cpu
    optional    integer    body    **参数解释**：CPU毫核数，单位为毫核，用于指定SQL Gateway的CPU资源。
    **约束限制**：SQL Gateway与JobManager的CPU之和不能超过48000毫核。
    **取值范围**：500~47500。
    **默认取值**：1000。
  --resource_config.sql_gateway_resource_spec.memory
    optional    integer    body    **参数解释**：内存大小，单位为MB，用于指定SQL Gateway的内存资源。
    **约束限制**：SQL Gateway与JobManager的内存之和不能超过393216 MB。
    **取值范围**：2048~391168。
    **默认取值**：4096。
  --resource_config.taskmanager_resource_spec
    optional    string    body    **参数解释**：TaskManager的资源规格，包含CPU、内存、磁盘等信息。
    **约束限制**：不涉及。
  --resource_config.taskmanager_resource_spec.cpu
    optional    integer    body    **参数解释**：CPU毫核数，单位为毫核，用于指定JobManager或TaskManager的CPU资源。
    **约束限制**：不涉及。
    **取值范围**：500~48000。
    **默认取值**：1000。
  --resource_config.taskmanager_resource_spec.disk
    optional    integer    body    **参数解释**：Pod临时存储容量，单位为GB，用于存放作业运行时的临时文件，临时存储不持久化。
    **约束限制**：不涉及。
    **取值范围**：30~1024。
    **默认取值**：30。
  --resource_config.taskmanager_resource_spec.memory
    optional    integer    body    **参数解释**：内存大小，单位为MB，用于指定JobManager或TaskManager的内存资源。
    **约束限制**：不涉及。
    **取值范围**：2048~393216。
    **默认取值**：4096。
  --restore_strategy
    optional    string    body    **参数解释**：恢复策略配置，用于指定Flink作业的状态恢复策略。
    **约束限制**：不涉及。
  --restore_strategy.allow_non_restored_state
    optional    boolean    body    **参数解释**：允许忽略部分算子状态。仅当JAR类型作业且restore_type为FROM_SAVEPOINT_ID或FROM_CHECKPOINT_PATH时必填。
    **约束限制**：不涉及。
    **取值范围**：
      - true：允许忽略部分算子状态。设为true时，如果快照中包含当前作业不再使用的算子状态，将跳过这些状态而非报错。
      - false：不允许忽略算子状态。
    **默认取值**：不涉及。
  --restore_strategy.checkpoint_path
    optional    string    body    **参数解释**：Checkpoint的存储路径，需指向_metadata文件的上一级目录，仅当restore_type为FROM_CHECKPOINT_PATH时必填。
    **约束限制**：不涉及。
    **取值范围**：1~512个字符，需以obs://开头。
    **默认取值**：不涉及。
  --restore_strategy.job_start_time_in_ms
    optional    integer    body    **参数解释**：源表的数据消费起始时间戳，用于指定作业启动后从源表的哪个时间点开始消费数据。仅当restore_type为FROM_SPECIFIED_TIMESTAMP时必填，且仅支持Kafka源表。
    **约束限制**：不涉及。
    **取值范围**：0~4102416000000，13位毫秒时间戳。
    **默认取值**：不涉及。
  --restore_strategy.restore_type
    optional    string    body    **参数解释**：Flink作业恢复类型枚举。
    **约束限制**：不涉及。
    **取值范围**：
      - NONE：无状态启动。
      - FROM_SAVEPOINT_ID：从指定快照恢复。
      - FROM_CHECKPOINT_PATH：从指定Checkpoint路径恢复。
      - FROM_SPECIFIED_TIMESTAMP：从指定时间戳恢复。
    **默认取值**：NONE。
  --restore_strategy.restore_type
    optional    string    body    **参数解释**：恢复类型，用于指定作业的恢复策略。
    **约束限制**：不涉及。
    **取值范围**：
      - NONE：无状态启动。
      - FROM_SAVEPOINT_ID：从指定Savepoint快照恢复。
      - FROM_CHECKPOINT_PATH：从指定Checkpoint路径恢复。
      - FROM_SPECIFIED_TIMESTAMP：从指定时间戳恢复。
    **默认取值**：不涉及。
  --restore_strategy.savepoint_id
    optional    string    body    **参数解释**：Savepoint的ID，用于唯一标识一个快照，仅当restore_type为FROM_SAVEPOINT_ID时必填。可通过[查询Flink作业Savepoint列表](ListFlinkSavepoint.xml)或[创建Flink作业Savepoint](CreateFlinkSavepoint.xml)接口获取。
    **约束限制**：须为已存在的快照ID，传入不存在的快照ID时接口返回404错误。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake RunFlinkJob --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake RunFlinkJob --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "alert_enabled": true,
    "autoscaling_policy": {
      "custom_config": {
        "job.autoscaler.target.catch-up.duration": "10 min",
        "job.autoscaler.target.utilization.max": "0.8",
        "job.autoscaler.target.utilization.min": "0.4",
        "{*}": "value"
      },
      "enabled": true,
      "quota_cpu": 4000,
      "quota_memory": 8192,
      "vertex_max_parallelism": 1000
    },
    "deployment_id": "string",
    "description": "Flink作业描述",
    "endpoint_name": "string",
    "execution_mode": {},
    "flink_config": {
      "{*}": "value"
    },
    "image_config": {
      "image_id": "string",
      "image_version_id": "string"
    },
    "job_agency": "string",
    "job_config": {
      "dependency_files": [
        {}
      ],
      "dependency_jars": [
        {}
      ],
      "entry_module": "word_count",
      "idle_enabled": false,
      "idle_timeout": 30,
      "main_args": [
        {}
      ],
      "main_class": "Main.class",
      "main_jar": "obs://bucket_name/demo/main.jar",
      "python_archives": [
        {}
      ],
      "python_job_file": "obs://bucket_name/demo/word_count.py",
      "python_libraries": [
        {}
      ],
      "python_parameter": {
        "python_archives": [
          {}
        ],
        "python_libraries": [
          {}
        ]
      },
      "sql_gateway_token": "string",
      "sql_script_file": "obs://bucket_name/demo/sql_script.sql",
      "type": "string"
    },
    "labels": [
      {
        "key": "env",
        "value": "production"
      }
    ],
    "logging_config": {
      "log4j_loggers": [
        {
          "logger_level": {},
          "logger_name": "org.apache.flink.streaming.runtime.tasks.StreamTask"
        }
      ],
      "root_logger_level": {}
    },
    "name": "string",
    "resource_config": {
      "jobmanager_resource_spec": {
        "cpu": 1000,
        "disk": 0,
        "memory": 4096
      },
      "parallelism": 0,
      "sql_gateway_resource_spec": {
        "cpu": 1000,
        "memory": 4096
      },
      "taskmanager_resource_spec": {
        "cpu": 1000,
        "disk": 0,
        "memory": 4096
      }
    },
    "restore_strategy": {
      "allow_non_restored_state": false,
      "checkpoint_path": "obs://my-flink-bucket/aidatalake/workspace_57fd5733-xxxx-xxxx-85a9-c6e7f39b1891/flink/endpoint_4702a179-xxxx-xxxx-81c3-6cd4d8090671/jobs/checkpoint/019f609a-e90c-xxxx-xxxx-a4ec9018e7f2/2025-01-15_10-30-00/{flink_uuid}/chk-1/",
      "job_start_time_in_ms": 0,
      "restore_type": {},
      "savepoint_id": "019f68a2-5e11-xxxx-xxxx-6e670d65ab03"
    }
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake RunFlinkJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  job_id
    string    **参数解释**：Flink作业ID。
    **取值范围**：UUIDv7格式，固定36位，由英文小写字母、数字及中划线组成。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "job_id": "019f609a-e90c-xxxx-xxxx-a4ec9018e7f2"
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
  "error_code": "AIDataLake.01051101",
  "error_msg": "Flink savepoint 019f68a2-5e11-xxxx-xxxx-6e670d65ab03 does not exist",
  "solution_msg": "Please check if Flink savepoint 019f68a2-5e11-xxxx-xxxx-6e670d65ab03 is entered correctly or has been deleted"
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
