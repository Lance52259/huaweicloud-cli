# CreateV2Endpoint

在工作空间下创建端点。此接口为异步接口，可通过[查询端点详情](ShowV2Endpoint.xml)接口获取操作结果。

- 云服务：AIDataLake（AIDataLake）
- 接口版本：v2
- 请求方式：`POST /v2/workspaces/{{workspace_id}}/endpoints`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --workspace_id
    required    string    path    **参数解释**：**参数解释**：工作空间ID，可通过[获取工作空间ID](aidatalake_02_0044.xml)获取。
    **约束限制**：不涉及。 
    **取值范围**：长度为32-36个字符，支持大小写英文字母、数字、连字符。
    **默认取值**：不涉及。
  --capacity.[N].maximum_capacity
    required    integer    body    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：1~10000。
    **默认取值**：不涉及。
  --capacity.[N].minimum_capacity
    required    integer    body    **参数解释**：最小资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~10000，小于等于maximum_capacity。
    **默认取值**：不涉及。
  --capacity.[N].type
    required    string    body    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  --engine
    required    object    body    **参数解释**：引擎配置。
    **约束限制**：type取值范围：SparkJob，SparkSql，RayJob，RayCluster，FlinkJob，AuraJob，AuraJobV2，RayService。
  --engine.cluster_config.driver_resource_spec.cpu
    required    integer    body    **参数解释**：Spark Driver CPU，单位毫核。
    **约束限制**：不涉及。
    **取值范围**：1000~48000。
    **默认取值**：不涉及。
  --engine.cluster_config.driver_resource_spec.memory
    required    integer    body    **参数解释**：Spark Driver内存大小，单位MB，1GB=1024MB。
    **约束限制**：不涉及。
    **取值范围**：1024~393216。
    **默认取值**：不涉及。
  --engine.cluster_config.executor_resource_spec.cpu
    required    integer    body    **参数解释**：Spark Executor CPU，单位毫核。
    **约束限制**：不涉及。
    **取值范围**：1000~48000。
    **默认取值**：不涉及。
  --engine.cluster_config.executor_resource_spec.max_executor_numbers
    required    integer    body    **参数解释**：Spark Executor最大数量。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：不涉及。
  --engine.cluster_config.executor_resource_spec.memory
    required    integer    body    **参数解释**：Spark Executor内存大小，单位MB，1GB=1024MB。
    **约束限制**：不涉及。
    **取值范围**：1024~393216。
    **默认取值**：不涉及。
  --engine.cluster_config.executor_resource_spec.min_executor_numbers
    required    integer    body    **参数解释**：Spark Executor最小数量。
    **约束限制**：不涉及。
    **取值范围**：1~2147483647。
    **默认取值**：不涉及。
  --engine.cluster_config.head_group_spec.resource.cpu
    required    integer    body    **参数解释**：CPU核数量，单位为毫核。
    **约束限制**：不涉及。
    **取值范围**：0~1000000。
    **默认取值**：0。
  --engine.cluster_config.head_group_spec.resource.memory
    required    integer    body    **参数解释**：内存大小，单位MB。
    **约束限制**：不涉及。
    **取值范围**：0~10000000。
    **默认取值**：0。
  --engine.cluster_config.head_group_spec.resource.spec_code
    required    string    body    **参数解释**：规格编码。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.cluster_config.worker_group_specs.[N].max_replicas
    required    integer    body    **参数解释**：最大副本数。
    **约束限制**：不涉及。
    **取值范围**：1~10000。
    **默认取值**：不涉及。
  --engine.cluster_config.worker_group_specs.[N].min_replicas
    required    integer    body    **参数解释**：最小副本数。
    **约束限制**：不涉及。
    **取值范围**：0~10000。
    **默认取值**：不涉及。
  --engine.cluster_config.worker_group_specs.[N].name
    required    string    body    **参数解释**：Worker Group的名称。
    **约束限制**：不涉及。
    **取值范围**：长度0~128字母、数字、中划线的组合。
    **默认取值**：不涉及。
  --engine.cluster_config.worker_group_specs.[N].resource.cpu
    required    integer    body    **参数解释**：CPU核数量，单位为毫核。
    **约束限制**：不涉及。
    **取值范围**：0~1000000。
    **默认取值**：0。
  --engine.cluster_config.worker_group_specs.[N].resource.memory
    required    integer    body    **参数解释**：内存大小，单位MB。
    **约束限制**：不涉及。
    **取值范围**：0~10000000。
    **默认取值**：0。
  --engine.cluster_config.worker_group_specs.[N].resource.spec_code
    required    string    body    **参数解释**：规格编码。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.image.id
    required    string    body    **参数解释**：镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  --engine.image.version_id
    required    string    body    **参数解释**：镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **约束限制**：不涉及。
    **取值范围**：长度为32~36的英文、数字、中划线的组合。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].deployments.[N].name
    required    string    body    **参数解释**：Deployment 名称。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].deployments.[N].num_replicas
    required    integer    body    **参数解释**：副本数。
    **约束限制**：不涉及。
    **取值范围**：不小于1。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].import_path
    required    string    body    **参数解释**：Python 导入路径（模块:对象），如 voc_deepseek_server_v4:app。
    **约束限制**：不能包含空格。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].name
    required    string    body    **参数解释**：应用名（L7 路由/计费维度）。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].route_prefix
    required    string    body    **参数解释**：路由前缀，端点内不可重复。
    **约束限制**：必须以 / 开头，不能包含空格，且同一端点内多个应用的 route_prefix 不可重复。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].runtime_env.working_dir
    required    string    body    **参数解释**：工作目录，如 file:///home/service/works/code/.../xxx.zip。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.staging_config.obs.bucket_name
    required    string    body    **参数解释**：OBS桶名称。
    **约束限制**：不涉及。
    **取值范围**：长度为3~63个字符，支持小写字母、数字、中划线和句点的组合。
    **默认取值**：不涉及。
  --engine.worker_group_config.[N].name
    required    string    body    **参数解释**：工作组名称。
    **约束限制**：已有工作组名称不支持修改，需和当前工作组名称保持一致；新增工作组该字段必填。
    **取值范围**：长度为1~63个字符，支持字母、数字和中划线的组合。
    **默认取值**：不涉及。
  --engine.worker_group_config.[N].spec_code
    required    string    body    **参数解释**：节点规格。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度为1~64个字符。
    **默认取值**：不涉及。
  --name
    required    string    body    **参数解释**：端点名称。
    **约束限制**：不涉及。
    **取值范围**：支持小写字母、数字、中划线，必须字母开头、字母或数字结尾，长度为1~63个字符。
    **默认取值**：不涉及。
  --resource_type
    required    string    body    **参数解释**：资源使用模式。
    **约束限制**：不涉及。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
    **默认取值**：不涉及。
  --capacity.[N].spec_code
    optional    string    body    **参数解释**：资源规格。获取方式：从规格列表查询获取。
    **约束限制**：预留资源和混合模式端点此参数必填。端点创建后此参数不支持变更。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度为1~64个字符。
    **默认取值**：不涉及。
  --capacity.[N].use_ondemand_resource
    optional    boolean    body    **参数解释**：容量是否使用弹性资源。
    **约束限制**：端点创建后此参数不支持变更。
    **取值范围**：
      - true：使用弹性资源。
      - false：不使用弹性资源。
    **默认取值**：false。
  --compute_id
    optional    string    body    **参数解释**：计算资源ID。可通过[查询计算资源列表](ListV2Computes.xml)获取计算资源ID。
    **约束限制**：预留模式和混合模式端点必填。
    **取值范围**：长度为1~36个英文字母、数字和中划线的组合。
    **默认取值**：不涉及。
  --credential.agency_name
    optional    string    body    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：不涉及。
  --description
    optional    string    body    **参数解释**：引擎端点描述信息。
    **约束限制**：不涉及。
    **取值范围**：长度为0~1000个字符，支持中文字符、英文字母、数字及特殊字符。
    **默认取值**：不涉及。
  --display_name
    optional    string    body    **参数解释**：端点显示名称。
    **约束限制**：不涉及。
    **取值范围**：长度为1~63个字符，支持字母、数字、中划线、汉字。
    **默认取值**：不涉及。
  --engine.cluster_config.aging_time
    optional    integer    body    **参数解释**：集群老化时间（小时）。
    **约束限制**：不涉及。
    **取值范围**：1~12。
    **默认取值**：6。
  --engine.cluster_config.auto_stop_config.enabled
    optional    boolean    body    **参数解释**：自动停止集群开关。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启自动停止集群。
      - false：关闭自动停止集群。
    **默认取值**：不涉及。
  --engine.cluster_config.auto_stop_config.idle_timeout_minutes
    optional    integer    body    **参数解释**：指定时间不活动后自动停止集群，单位分钟。
    **约束限制**：不涉及。
    **取值范围**：5~360。
    **默认取值**：10。
  --engine.cluster_config.head_group_spec.resource.gpu
    optional    number    body    **参数解释**：GPU卡数量。
    **约束限制**：暂时只支持整数。
    **取值范围**：0~100。
    **默认取值**：0。
  --engine.cluster_config.head_group_spec.resource.npu
    optional    number    body    **参数解释**：昇腾卡数量。
    **约束限制**：暂时只支持整数。
    **取值范围**：0~100。
    **默认取值**：0。
  --engine.cluster_config.max_cluster_concurrent_queries
    optional    integer    body    **参数解释**：集群最大并发SQL数量。
    **约束限制**：不涉及。
    **取值范围**：1~30。
    **默认取值**：16。
  --engine.cluster_config.max_clusters
    optional    integer    body    **参数解释**：最大集群数量。
    **约束限制**：不涉及。
    **取值范围**：2~20。
    **默认取值**：6。
  --engine.cluster_config.min_clusters
    optional    integer    body    **参数解释**：最小集群数量。
    **约束限制**：不涉及。
    **取值范围**：0~20。
    **默认取值**：2。
  --engine.cluster_config.worker_group_specs.[N].resource.gpu
    optional    number    body    **参数解释**：GPU卡数量。
    **约束限制**：暂时只支持整数。
    **取值范围**：0~100。
    **默认取值**：0。
  --engine.cluster_config.worker_group_specs.[N].resource.npu
    optional    number    body    **参数解释**：昇腾卡数量。
    **约束限制**：暂时只支持整数。
    **取值范围**：0~100。
    **默认取值**：0。
  --engine.data_infos.[N].input_path
    optional    string    body    **参数解释**：OBS 模型输入路径（模型在 OBS 的位置）。
    **约束限制**：不涉及。
    **取值范围**：长度为1~1024的字符。
    **默认取值**：不涉及。
  --engine.expand_cpu_resource
    optional    boolean    body    **参数解释**：开启后，通算工作组作业能够使用智算工作组空闲CPU及内存资源，该操作可能会导致智算任务因资源不足而排队。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启通算工作组作业使用智算工作组空闲CPU及内存资源。
      - false：关闭通算工作组作业使用智算工作组空闲CPU及内存资源。
    **默认取值**：false。
  --engine.flink_config.{*}
    optional    string    body    **参数解释**：Flink参数配置，Map的key为Flink配置参数名，value为对应的参数值。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.history_server_config.enabled
    optional    boolean    body    **参数解释**：存储历史服务器功能的启用/禁用状态。必须将其设置为“true”才能启用该功能。
    **约束限制**：不涉及。
    **取值范围**：
      - true：启用。
      - false：禁用。
    **默认取值**：false。
  --engine.history_server_config.flow_insight_enabled
    optional    boolean    body    **参数解释**：Flow Insight是一项诊断与可观测性功能，它从Ray集群收集指标、日志及工作流执行数据，并通过History Server收集器将其传输至已配置的OBS存储。该功能仅在“enabled”参数设置为“true”时可用。
    **约束限制**：不涉及。
    **取值范围**：
      - true：启用。
      - false：禁用。
    **默认取值**：false。
  --engine.history_server_config.obs.agency_name
    optional    string    body    **参数解释**：委托名称。云服务将使用该委托操作OBS桶。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.history_server_config.obs.bucket_name
    optional    string    body    **参数解释**：OBS桶名称。该桶的类型必须是并行文件系统。
    **约束限制**：不涉及。
    **取值范围**：长度为3~63个字符，支持小写字母、数字、中划线和句点的组合。
    **默认取值**：不涉及。
  --engine.max_endpoint_concurrent_queries
    optional    integer    body    **参数解释**：端点最大并发SQL数量。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：300。
  --engine.redis_config.dcs_id
    optional    string    body    **参数解释**：DCS实例的ID。获取方式：在DCS控制台实例详情页查看，或通过调用查询DCS实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及中划线，长度为4~1024个字符。
    **默认取值**：不涉及。
  --engine.redis_config.dew_secret_name
    optional    string    body    **参数解释**：DEW的凭据名称。存储着DCS账号的密码，格式为：凭据键为password，值为实际的密码。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：不涉及。
  --engine.redis_config.ssl_enable
    optional    boolean    body    **参数解释**：是否开启SSL。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启SSL。
      - false：关闭SSL。
    **默认取值**：true。
  --engine.redis_config.username
    optional    string    body    **参数解释**：账号名称。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：default。
  --engine.redis_config.vpcep_service_id
    optional    string    body    **参数解释**：VPCEP服务端ID，用于连接客户侧网络。获取方式：在VPCEP控制台查看，或通过调用查询VPCEP服务列表接口获取。开启GCS高可用时必填，用于通过VPCEP方式连接客户侧DCS。
    **约束限制**：开启GCS高可用时必填。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.scheduling_config.fifo_tolerance_seconds
    optional    integer    body    **参数解释**：FIFO允许并发时间（秒）。
    **约束限制**：不涉及。
    **取值范围**：0~3600。
    **默认取值**：300。
  --engine.scheduling_config.max_concurrent_jobs
    optional    integer    body    **参数解释**：端点最大并发作业数量。
    **约束限制**：不涉及。
    **取值范围**：1~1000。
    **默认取值**：200。
  --engine.scheduling_config.scheduling_policy
    optional    string    body    **参数解释**：作业调度策略，支持随机和先进先出。
    **约束限制**：不涉及。
    **取值范围**：
    - RANDOM：随机。
    - FIFO：先进先出。
    **默认取值**：RANDOM。
  --engine.serve_config.applications.[N].deployments.[N].max_ongoing_requests
    optional    integer    body    **参数解释**：最大进行中请求数。
    **约束限制**：不涉及。
    **取值范围**：不小于1。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].deployments.[N].max_queued_requests
    optional    integer    body    **参数解释**：最大排队请求数。
    **约束限制**：不涉及。
    **取值范围**：不小于1。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].deployments.[N].max_replicas_per_node
    optional    integer    body    **参数解释**：单节点最大副本数。
    **约束限制**：不涉及。
    **取值范围**：不小于1。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].deployments.[N].ray_actor_options.num_cpus
    optional    number    body    **参数解释**：CPU 核数。
    **约束限制**：不涉及。
    **取值范围**：不小于0。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].deployments.[N].ray_actor_options.num_gpus
    optional    number    body    **参数解释**：GPU 卡数。
    **约束限制**：不涉及。
    **取值范围**：不小于0。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].deployments.[N].ray_actor_options.resources.{*}
    optional    number    body    **参数解释**：自定义资源映射。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.serve_config.applications.[N].runtime_env.env_vars.{*}
    optional    string    body    **参数解释**：环境变量映射。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.spark_config.{*}
    optional    string    body    **参数解释**：SparkSql参数配置。
    **约束限制**：最大数量为100。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.staging_config.obs.agency_name
    optional    string    body    **参数解释**：委托名称。云服务将使用该委托操作OBS桶。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  --engine.storages_config.files.[N].mount_path
    optional    string    body    **参数解释**：挂载到容器的路径。
    **约束限制**：容器本地支持的格式，且不能覆盖系统路径，限制必须挂载在/home/service/下。
    **取值范围**：最小长度为1，最大长度为1024。
    **默认取值**：/home/service/works。
  --engine.storages_config.files.[N].storage_id
    optional    string    body    **参数解释**：存储间ID。
    **约束限制**：不涉及。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --engine.storages_config.files.[N].storage_name
    optional    string    body    **参数解释**：存储的名称，对应PVC的名称。
    **约束限制**：不涉及。
    **取值范围**：支持小写字母、数字、中划线的组合，长度为1~63个字符。
    **默认取值**：不涉及。
  --engine.storages_config.files.[N].storage_path
    optional    string    body    **参数解释**：存储上的路径。
    **约束限制**：存储支持的格式。
    **取值范围**：最小长度为1，最大长度为1024。
    **默认取值**：/。
  --engine.type
    optional    string    body    **参数解释**：引擎类型。
    **约束限制**：不涉及。
    **取值范围**：RayService。
    **默认取值**：不涉及。
  --engine.worker_group_config.[N].cpu
    optional    integer    body    **参数解释**：通算CPU大小，单位毫核。
    **约束限制**：不涉及。
    **取值范围**：0~2147483647。
    **默认取值**：不涉及。
  --engine.worker_group_config.[N].gpu
    optional    number    body    **参数解释**：GPU卡数量。
    **约束限制**：暂时只支持整数。
    **取值范围**：0~2147483647。
    **默认取值**：不涉及。
  --engine.worker_group_config.[N].image.id
    optional    string    body    **参数解释**：镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **取值范围**：不涉及。
    **约束限制**：不涉及。
  --engine.worker_group_config.[N].image.version_id
    optional    string    body    **参数解释**：自定义镜像版本ID。可通过[查询自定义镜像版本列表](ListV2TenantImageVersions.xml)获取镜像版本ID。
    **取值范围**：不涉及。
    **约束限制**：不涉及。
  --engine.worker_group_config.[N].memory
    optional    integer    body    **参数解释**：通算内存大小，单位MB。
    **约束限制**：不涉及。
    **取值范围**：0~2147483647。
    **默认取值**：不涉及。
  --engine.worker_group_config.[N].npu
    optional    number    body    **参数解释**：NPU卡数量。
    **约束限制**：暂时只支持整数。
    **取值范围**：0~2147483647。
    **默认取值**：不涉及。
  --lts_config.enable
    optional    boolean    body    **参数解释**：是否开启LTS日志。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启。
      - false：不开启。
    **默认取值**：false。
  --lts_config.lts_group_id
    optional    string    body    **参数解释**：LTS日志组ID，可在云日志服务LTS控制台日志管理页面的日志组列表查看。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --lts_config.lts_stream_id
    optional    string    body    **参数解释**：LTS日志流ID，可在云日志服务LTS控制台日志管理页面的日志组列表展开查看对应的日志流。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  --prometheus_config.aom_prometheus_id
    optional    string    body    **参数解释**：AOM Prometheus实例ID，可通过AOM管理控制台或查询AOM Prometheus实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为0~256个字符，支持英文字符、数字、中划线和下划线的组合。
    **默认取值**：不涉及。
  --prometheus_config.enable
    optional    boolean    body    **参数解释**：是否接入AOM。
    **约束限制**：不涉及。
    **取值范围**：
      - true：接入AOM。
      - false：不接入AOM。
    **默认取值**：false。
  --tags.[N].key
    optional    string    body    **参数解释**：资源标签的键。
    **约束限制**：不涉及。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  --tags.[N].value
    optional    string    body    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AIDataLake CreateV2Endpoint --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AIDataLake CreateV2Endpoint --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "capacity": [
      {
        "maximum_capacity": 1,
        "minimum_capacity": 1,
        "spec_code": "value",
        "type": "value",
        "use_ondemand_resource": true
      }
    ],
    "compute_id": "value",
    "credential": {
      "agency_name": "value"
    },
    "description": "value",
    "display_name": "value",
    "engine": {
      "cluster_config": {
        "aging_time": 1,
        "auto_stop_config": {
          "enabled": true,
          "idle_timeout_minutes": 1
        },
        "driver_resource_spec": {
          "cpu": 1,
          "memory": 1
        },
        "executor_resource_spec": {
          "cpu": 1,
          "max_executor_numbers": 1,
          "memory": 1,
          "min_executor_numbers": 1
        },
        "head_group_spec": {
          "resource": {
            "cpu": 1,
            "gpu": 1,
            "memory": 1,
            "npu": 1,
            "spec_code": "value"
          }
        },
        "max_cluster_concurrent_queries": 1,
        "max_clusters": 1,
        "min_clusters": 1,
        "worker_group_specs": [
          {
            "max_replicas": 1,
            "min_replicas": 1,
            "name": "value",
            "resource": {
              "cpu": 1,
              "gpu": 1,
              "memory": 1,
              "npu": 1,
              "spec_code": "value"
            }
          }
        ]
      },
      "data_infos": [
        {
          "input_path": "value"
        }
      ],
      "expand_cpu_resource": true,
      "flink_config": {
        "{*}": "value"
      },
      "history_server_config": {
        "enabled": true,
        "flow_insight_enabled": true,
        "obs": {
          "agency_name": "value",
          "bucket_name": "value"
        }
      },
      "image": {
        "id": "value",
        "version_id": "value"
      },
      "max_endpoint_concurrent_queries": 1,
      "redis_config": {
        "dcs_id": "value",
        "dew_secret_name": "value",
        "ssl_enable": true,
        "username": "value",
        "vpcep_service_id": "value"
      },
      "scheduling_config": {
        "fifo_tolerance_seconds": 1,
        "max_concurrent_jobs": 1,
        "scheduling_policy": "value"
      },
      "serve_config": {
        "applications": [
          {
            "deployments": [
              {
                "max_ongoing_requests": 1,
                "max_queued_requests": 1,
                "max_replicas_per_node": 1,
                "name": "value",
                "num_replicas": 1,
                "ray_actor_options": {
                  "num_cpus": 1,
                  "num_gpus": 1,
                  "resources": {
                    "{*}": 1
                  }
                }
              }
            ],
            "import_path": "value",
            "name": "value",
            "route_prefix": "value",
            "runtime_env": {
              "env_vars": {
                "{*}": "value"
              },
              "working_dir": "value"
            }
          }
        ]
      },
      "spark_config": {
        "{*}": "value"
      },
      "staging_config": {
        "obs": {
          "agency_name": "value",
          "bucket_name": "value"
        }
      },
      "storages_config": {
        "files": [
          {
            "mount_path": "value",
            "storage_id": "value",
            "storage_name": "value",
            "storage_path": "value"
          }
        ]
      },
      "type": "value",
      "worker_group_config": [
        {
          "cpu": 1,
          "gpu": 1,
          "image": {
            "id": "value",
            "version_id": "value"
          },
          "memory": 1,
          "name": "value",
          "npu": 1,
          "spec_code": "value"
        }
      ]
    },
    "lts_config": {
      "enable": true,
      "lts_group_id": "value",
      "lts_stream_id": "value"
    },
    "name": "value",
    "prometheus_config": {
      "aom_prometheus_id": "value",
      "enable": true
    },
    "resource_type": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "workspace_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AIDataLake CreateV2Endpoint --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  capacity
    string    **参数解释**：计算资源容量配置。
  capacity.maximum_capacity
    integer    **参数解释**：资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：1~10000。
    **默认取值**：不涉及。
  capacity.minimum_capacity
    integer    **参数解释**：最小资源数量。CPU资源单位为核，GPU/NPU资源单位为个。
    **约束限制**：不涉及。
    **取值范围**：0~10000，小于等于maximum_capacity。
    **默认取值**：不涉及。
  capacity.spec_code
    string    **参数解释**：资源规格。获取方式：从规格列表查询获取。
    **约束限制**：预留资源和混合模式端点此参数必填。端点创建后此参数不支持变更。
    **取值范围**：支持英文字母、数字、小数点及连字符，长度为1~64个字符。
    **默认取值**：不涉及。
  capacity.type
    string    **参数解释**：资源类型。
    **约束限制**：不涉及。
    **取值范围**：
      - CPU：中央处理器。
      - GPU：图形处理器。
      - NPU：神经网络处理器。
    **默认取值**：不涉及。
  capacity.use_ondemand_resource
    boolean    **参数解释**：容量是否使用弹性资源。
    **约束限制**：端点创建后此参数不支持变更。
    **取值范围**：
      - true：使用弹性资源。
      - false：不使用弹性资源。
    **默认取值**：false。
  compute_id
    string    -
  create_time
    string    -
  creator
    string    **参数解释**：资源所有者信息。
  creator.domain_id
    string    **参数解释**：租户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  creator.domain_name
    string    **参数解释**：租户名称。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为1~64个字符。
  creator.user_id
    string    **参数解释**：用户ID。
    **取值范围**：支持英文字母、数字及中划线，长度为1~64个字符。
  creator.user_name
    string    **参数解释**：用户名称。
    **取值范围**：支持英文字母、数字、下划线的组合，长度为1~64个字符。
  credential
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
  credential.agency_name
    string    **参数解释**：Endpoint级别用户委托名称，用于Endpoint的存储等配置权限认证，以及作为作业运行时的默认委托。
    **约束限制**：不涉及。
    **取值范围**：支持英文字母、数字及特殊字符，长度为1~64个字符。
    **默认取值**：不涉及。
  description
    string    **参数解释**：资源描述信息。
    **取值范围**：长度为0~1000个字符，支持中文字符、英文字母、数字及特殊字符。
  display_name
    string    **参数解释**：端点显示名称。
    **取值范围**：长度为1~63个字符，支持小写字母、数字、中划线、汉字。
  engine
    object    **参数解释**：引擎配置。
  error
    string    **参数解释**：失败时返回的文本消息内容，包含错误码、错误描述。
  error.error_code
    string    **参数解释**：失败状态时的错误编码。
    **取值范围**：支持英文字母、数字、小数点及下划线，长度为0~36个字符。
  error.error_msg
    string    **参数解释**：失败状态时的错误信息。
    **取值范围**：支持中文字符、英文字母、数字及特殊字符，长度为0~1024个字符。
  id
    string    **参数解释**：端点ID。
    **取值范围**：长度为1~36的英文字符、数字和中划线的组合。
  name
    string    **参数解释**：端点名称。
    **取值范围**：长度为1~63个字符，遵循RFC 1035规范，支持小写字母、数字、中划线，必须字母开头、字母或数字结尾。
  resource_type
    string    **参数解释**：资源使用模式。
    **取值范围**：
      - RESERVED：预留资源。
      - ONDEMAND：按需弹性。
      - HYBRID：混合模式。
  status
    string    **参数解释**：Endpoint状态。
    **约束限制**：不涉及。
    **取值范围**：
      - CREATING：创建中。
      - RUNNING：运行中。
      - CREATE_FAILED：创建失败。
      - DELETING：删除中。
      - DELETED：已删除。
      - UPDATING：更新中。
      - UPDATE_FAILED：更新失败。
      - DELETE_FAILED：删除失败。
      - FROZEN：冻结。
      - TRIAL_ENDED：试用结束。
      - ON_DEMAND_FROZEN：按需冻结。
    **默认取值**：不涉及。
  tags
    array    **参数解释**：资源标签列表。
  tags.key
    string    **参数解释**：资源标签的键。
    **约束限制**：不能以空格开头或结尾，也不能以_sys_开头。
    **取值范围**：长度1~128的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  tags.value
    string    **参数解释**：资源标签的值。
    **约束限制**：不涉及。
    **取值范围**：长度0~255的多语言字母、空格、数字、下划线、点、冒号、斜杠、等号、加号、减号、@符号组合。
    **默认取值**：不涉及。
  update_time
    string    -
  lts_config
    string    **参数解释**：LTS（云日志服务）配置。
    **约束限制**：不涉及。
  lts_config.enable
    boolean    **参数解释**：是否开启LTS日志。
    **约束限制**：不涉及。
    **取值范围**：
      - true：开启。
      - false：不开启。
    **默认取值**：false。
  lts_config.lts_group_id
    string    **参数解释**：LTS日志组ID，可在云日志服务LTS控制台日志管理页面的日志组列表查看。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  lts_config.lts_stream_id
    string    **参数解释**：LTS日志流ID，可在云日志服务LTS控制台日志管理页面的日志组列表展开查看对应的日志流。
    **约束限制**：enable为true的时候需要配置。
    **取值范围**：长度为1~36个字符，支持英文字符、数字和中划线的组合。
    **默认取值**：不涉及。
  prometheus_config
    string    **参数解释**：AOM接入配置。
    **约束限制**：不涉及。
    **取值范围**：不涉及。
    **默认取值**：不涉及。
  prometheus_config.aom_prometheus_id
    string    **参数解释**：AOM Prometheus实例ID，可通过AOM管理控制台或查询AOM Prometheus实例列表接口获取。
    **约束限制**：不涉及。
    **取值范围**：长度为0~256个字符，支持英文字符、数字、中划线和下划线的组合。
    **默认取值**：不涉及。
  prometheus_config.enable
    boolean    **参数解释**：是否接入AOM。
    **约束限制**：不涉及。
    **取值范围**：
      - true：接入AOM。
      - false：不接入AOM。
    **默认取值**：false。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "capacity": [
    {
      "maximum_capacity": 1000,
      "minimum_capacity": 0,
      "spec_code": "xxx",
      "type": "CPU",
      "use_ondemand_resource": true
    }
  ],
  "compute_id": "03141229-84cd-4b1b-9733-dd124320c125",
  "create_time": "2025-01-10T03:37:12.000+00:00",
  "creator": {
    "domain_id": "string",
    "domain_name": "string",
    "user_id": "string",
    "user_name": "string"
  },
  "credential": {
    "agency_name": ""
  },
  "description": "这是一个测试资源",
  "display_name": "endpoint1",
  "engine": {},
  "error": {
    "error_code": "string",
    "error_msg": "string"
  },
  "id": "b935d0ef-f4eb-4b95-aff1-9d33ae9f57b6",
  "lts_config": {
    "enable": true,
    "lts_group_id": "log-group-001",
    "lts_stream_id": "log-stream-001"
  },
  "name": "endpoint1",
  "prometheus_config": {
    "aom_prometheus_id": "prometheus-001",
    "enable": false
  },
  "resource_type": "RESERVED",
  "status": "string",
  "tags": [
    {
      "key": "key1",
      "value": "value1"
    }
  ],
  "update_time": "2025-01-10T03:37:12.000+00:00"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
