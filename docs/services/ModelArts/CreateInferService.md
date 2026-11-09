# CreateInferService

将模型部署为在线服务，适用于用户在开发或运维过程中需要将训练好的模型部署为在线服务，以便通过API或HTTP接口提供预测或处理能力的场景。调用此接口前，用户必须具有创建服务的权限，并提供合法的模型镜像路径和完整的服务配置信息（如服务名称、模型镜像路径、资源配置、升级配置等）。调用成功后，系统将成功创建并部署服务，服务状态变为“部署中”，并生成服务的唯一ID返回给用户。服务的详细信息（如状态、创建时间、更新时间等）也会记录在系统中。如果用户没有创建服务的权限，或提供的模型镜像路径不合法，或服务配置信息不完整，调用将返回相应的错误信息。如果系统在部署过程中遇到资源不足或其他内部错误，也将返回错误信息并记录日志。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/services`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Auth-Token-Provider
    optional    string    header    **参数解释：**
    服务提供者的domain级或project级Token，创建服务携带该请求头时，系统将解析该token并将账号id保存为服务的提供者即provider，该服务将被系统保护，仅携带该提供者的domain级或project级Token的更新操作允许执行。[通过调用IAM服务获取用户Token接口获取响应消息头中X-Subject-Token的值。](tag:hws,hws_hk)获取方法请参见[[获取IAM用户Token（使用密码）](modelarts_03_0004.xml)](tag:hws,hws_hk)[[获取Token](modelarts_03_0015.xml)](tag:hcs,hcs_sm)。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --custom_metrics_path
    required    string    body    **参数解释：** 该参数值由英文逗号隔开的协议、端口号、地址组成，比如：[http,8080,metrics]，其中地址长度不超过255 ，且需要与镜像给定的协议、地址、端口一致，否则指标无法上报。
    **约束限制：**
    长度不超过255。
    **取值范围：**
    - 协议范围：http/https。
    - 端口范围：1-65535。
    - 地址范围：仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径，非斜杠（/）开头。
    **默认取值：**
    不涉及。
  --deploy_type
    required    string    body    **参数解释：**
    部署类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
    **默认取值：**
    不涉及。
  --group_configs.[N].name
    required    string    body    **参数解释：**
    部署名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].weight
    required    integer    body    **参数解释：**
    权重百分比，分配到此模型的流量权重，仅当模型部署为在线服务时需要配置。
    **约束限制：**
    不涉及。
    **取值范围：**
    [0, 100]。
    **默认取值：**
    不涉及。
  --name
    required    string    body    **参数解释：**
    服务名，用户在[创建服务](CreateInferService.xml)时自定义的名称。
    **约束限制：**
    服务在删除之前名字不能重复。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.auth_type
    required    string    body    **参数解释：**
    认证类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - TOKEN：IAM Token认证。
    - API_KEY：API Key认证。
    - NONE：无认证。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.port
    required    integer    body    **参数解释：**
    服务端口号。
    **约束限制：**
     不涉及。	
    **取值范围：**
    [1, 65535]。
    **默认取值：**
     不涉及。
  --runtime_config.service_invoke.protocol
    required    string    body    参数解释：
    服务请求协议。当选择WSS与WS时，服务接口会升级为WebSocket。开启WebSocket时，不支持同时设置“服务流量限制”。
    约束限制：
    异步服务仅支持HTTPS, HTTP。
    取值范围：
    HTTP：HTTP协议。
    HTTPS：HTTPS协议。
    WSS：WebSocket Secure协议。
    WS：WebSocket协议。
    默认取值：
    不涉及。
  --runtime_config.service_limit.rate_limit.num
    required    integer    body    **参数解释：**
    服务流量限制是指指定单位内一个服务能够被访问的次数上限。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-10000。
    **默认取值：**
    不涉及。
  --runtime_config.service_limit.rate_limit.unit
    required    string    body    **参数解释：**
    流量限制单元。
    **约束限制：**
    不涉及。
    **取值范围：**
    - SECONDS（秒）。
    - MINUTES（分钟）。
    **默认取值：**
    不涉及。
  --runtime_config.service_limit.request_size_limit
    required    integer    body    **参数解释：**
    请求大小限制。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-50M。
    **默认取值：**
    不涉及。
  --runtime_config.service_limit.request_timeout
    required    integer    body    **参数解释：**
    超时时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    1到7200秒。
    **默认取值：**
    不涉及。
  --type
    required    string    body    **参数解释：**
    推理服务类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - REAL_TIME：在线服务。
    - ASYNC_REAL_TIME：异步服务。
    **默认取值：**
    不涉及。
  --deploy_timeout_minutes
    optional    integer    body    **参数解释：**
    服务部署超时时间，integer类型，取值在1~300 （860版本该参数在服务层级做保留兼容）。
    **约束限制：**
    不涉及。
    **取值范围：**
    [0, 300]。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    服务备注。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不可以超过512，不能包含大于号，小于号。
    **默认取值：**
    默认为空。
  --group_configs.[N].advanced_config.custom_metrics_path
    optional    string    body    **参数解释：**
    自定义监控采集指标地址
  --group_configs.[N].advanced_config.deploy_timeout_minutes
    optional    integer    body    **参数解释：**
    部署超时时间
  --group_configs.[N].advanced_config.dynamic_routing_enable
    optional    boolean    body    **参数解释：**
    智能路由开关
  --group_configs.[N].advanced_config.ems_enable
    optional    boolean    body    **参数解释：**
    EMS加速开关
  --group_configs.[N].advanced_config.metric_api_path
    optional    string    body    **参数解释：**
    智能路由指标采集地址
  --group_configs.[N].advanced_config.metric_api_port
    optional    string    body    **参数解释：**
    智能路由指标采集端口
  --group_configs.[N].advanced_config.metric_api_scheme
    optional    string    body    **参数解释：**
    智能路由指标采集scheme
  --group_configs.[N].advanced_config.mooncake_enable
    optional    boolean    body    **参数解释：**
    Mooncake缓存开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：开启Mooncake缓存开关。
    - false：关闭Mooncake缓存开关。
    **默认取值：**
    false
  --group_configs.[N].advanced_config.port
    optional    integer    body    **参数解释：**
    容器端口
  --group_configs.[N].advanced_config.protocol
    optional    string    body    **参数解释：**
    容器请求协议。当选择WSS与WS时，服务接口会升级为WebSocket。开启WebSocket时，不支持同时设置“服务流量限制”。
    **取值范围：**
    - HTTP：HTTP协议。
    - HTTPS：HTTPS协议。
    - WSS：WebSocket Secure协议。
    - WS：WebSocket协议。
    - TCP：传输控制协议。
    - NA：不使用任何协议。
  --group_configs.[N].advanced_config.service_secret.group_enable
    optional    boolean    body    **参数解释：**
    是否启用镜像的用户组。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用镜像的用户组。
    - false：不启用镜像的用户组。
    **默认取值：**
    false。
  --group_configs.[N].advanced_config.service_secret.group_id
    optional    integer    body    **参数解释：**
    镜像的用户组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    1000~4294967294。
    **默认取值：**
    不涉及。
  --group_configs.[N].advanced_config.service_secret.secret_enable
    optional    boolean    body    **参数解释：**
    是否启用密钥。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用密钥。
    - false：不启用密钥。
    **默认取值：**
    false。
  --group_configs.[N].advanced_config.service_secret.secret_type
    optional    string    body    **参数解释：**
    密钥类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - custom：自定义密钥。
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
    **默认取值：**
    不涉及。
  --group_configs.[N].advanced_config.service_secret.secret_volumes.[N].mount_path
    optional    string    body    **参数解释：**
    挂载路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  --group_configs.[N].advanced_config.service_secret.secret_volumes.[N].secret_key
    optional    string    body    **参数解释：**
    密钥key。
    **约束限制：**
    匹配一个长度在1到63之间的字符串，只能包含字母、数字、点、下划线和连字符，并且不能以两个连续的点（..）开头。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].advanced_config.service_secret.secret_volumes.[N].secret_name
    optional    string    body    **参数解释：**
    密钥名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].advanced_config.service_secret.secret_volumes.[N].secret_value
    optional    string    body    **参数解释：**
    密钥值。
    **约束限制：**
    长度在1~32768，Base64编码后的密钥值。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].advanced_config.strategy
    optional    string    body    **参数解释：**
    智能路由策略
  --group_configs.[N].advanced_config.upgrade_config.rolling_update.max_surge
    optional    string    body    **参数解释：**
    滚动更新时最多可以启动多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  --group_configs.[N].advanced_config.upgrade_config.rolling_update.max_unavailable
    optional    string    body    **参数解释：**
    滚动更新时最多可以删除多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  --group_configs.[N].advanced_config.upgrade_config.type
    optional    string    body    **参数解释：**
    升级类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ROLLING：滚动升级，默认值。
    **默认取值：**
    不涉及。
  --group_configs.[N].count
    optional    integer    body    **参数解释：**
    部署场景下，服务实例数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 128]。
    **默认取值：**
    不涉及。
  --group_configs.[N].deploy_type
    optional    string    body    **参数解释：**
    部署类型。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
  --group_configs.[N].description
    optional    string    body    **参数解释：**
    服务备注。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度不可以超过512，不能包含大于号，小于号。
    **默认取值：**
    默认为空。
  --group_configs.[N].framework
    optional    string    body    **参数解释：**
    服务框架。
    **约束限制：**
    仅支持以下枚举值：COMMON | VLLM | MINDIE。
    **取值范围：**
    仅支持以下枚举值：COMMON | VLLM | MINDIE。
    **默认取值：**
    COMMON。
  --group_configs.[N].high_avail_switch
    optional    boolean    body    **参数解释：**
    高可用开关，开启后不同实例的pod将尽量均匀分布到不同的节点上。（准备下线，请使用schedule_strategy字段）
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：高可用开启。
    - false：高可用关闭。
    **默认取值：**
    true。
  --group_configs.[N].id
    optional    string    body    **参数解释：**
    部署ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].mirror_traffic_enable
    optional    boolean    body    **参数解释：**
    是否开启镜像流量。
    **取值范围：**
    不涉及。
  --group_configs.[N].mirror_traffic_weight
    optional    string    body    **参数解释：**
    镜像流量权重。
    **取值范围：**
    50。
  --group_configs.[N].model.address
    optional    string    body    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].model.asset_id
    optional    string    body    **参数解释：**
    预置资产id。
    **约束限制：**
    使用预置资产时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  --group_configs.[N].model.efs_sub_path
    optional    string    body    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].model.host_cache
    optional    boolean    body    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  --group_configs.[N].model.mount_path
    optional    string    body    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线、反斜杠、下划线、点号、字母、数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  --group_configs.[N].model.os_warm_up
    optional    boolean    body    **参数解释：**
    OS预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  --group_configs.[N].model.read_only
    optional    boolean    body    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  --group_configs.[N].model.source
    optional    string    body    **参数解释：**
    代码来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    如下参数不区分大小写
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    - LOCAL：挂载宿主机本地存储目录。
    **默认取值：**
    不涉及。
  --group_configs.[N].model.source_name
    optional    string    body    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  --group_configs.[N].pool_id
    optional    string    body    **参数解释：**
    资源池ID，查询指定资源池下的服务，默认不过滤。可通过[查询资源池列表](ShowPool.xml)获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].priority
    optional    integer    body    **参数解释：**
    服务优先级。
    **约束限制：**
    - 如服务处于"运行中"，priority字段为必要参数，且value必须与原服务的priority值相同；
    - 如服务处于"停止"，priority字段为非必要参数。
    **取值范围：**
    [1, 3]。
    **默认取值：**
    不涉及。
  --group_configs.[N].running_count
    optional    integer    body    **参数解释：**
    部署场景下，服务运行实例数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 128]。
    **默认取值：**
    不涉及。
  --group_configs.[N].schedule_strategy
    optional    string    body    **参数解释：**
    调度策略。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HIGH_AVAILABILITY：高可用调度
    - HIGH_UTILIZATION：紧凑调度
    - HIGH_PERFORMANCE：高性能调度
    **默认取值：**
    HIGH_AVAILABILITY。
  --group_configs.[N].secret_name
    optional    string    body    **参数解释**：
    凭证名称，用户使用dew类型凭证时可以在此处选择使用的凭证。
    **约束限制**：
    不涉及。
  --group_configs.[N].secret_type
    optional    string    body    **参数解释：**
    凭证类型相关配置，用户可以在此处选择使用的凭证类型（dew，agency）
    **约束限制：**
    1.使用临时委托凭证类型约束限制:集群已安装CCE容器存储（Everest）v2.4.204及以上版本，且集群版本为v1.28及以上且确保局点已启用IAM5服务。
    2.若插件版本不足或集群不支持临时委托凭证，则需通过DEW服务挂载。
    **取值范围：**
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
    - agency：临时委托凭证。
    **默认取值：**
    不涉及。
  --group_configs.[N].system_log_dump_enable
    optional    boolean    body    **参数解释：**
    系统日志转储开关。
    **约束限制：**
    只有NPU资源池有，且逻辑池是没有的。
    **取值范围：**
    不涉及。
    **默认取值：**
    false。
  --group_configs.[N].unit_configs.[N].affinity.affinity_type
    optional    string    body    **参数解释：**
    节点亲和类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - AFFINITY：亲和。
    - ANTI_AFFINITY：反亲和。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].affinity.required
    optional    boolean    body    **参数解释：**
    是否设置强亲和。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：设置强亲和。
    - false：不设置强亲和。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].affinity.selection_mode
    optional    string    body    **参数解释：**
    选择节点方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    IP
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].affinity.targets.{*}
    optional    string    body    **参数解释：**
    通过上述方式选择的列表，长度不能超过20。
    **约束限制：**
    不涉及。
  --group_configs.[N].unit_configs.[N].cmd
    optional    string    body    **参数解释：**
    启动命令。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].codes.[N].address
    optional    string    body    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].codes.[N].efs_sub_path
    optional    string    body    **参数解释：**
    EFS子路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].codes.[N].mount_path
    optional    string    body    **参数解释：**
    挂载到容器内的路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].codes.[N].read_only
    optional    boolean    body    **参数解释：**
    挂载权限设置, 是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].codes.[N].source
    optional    string    body    **参数解释：**
    代码来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].codes.[N].source_id
    optional    string    body    **参数解释：**
    代码来源ID，与address二选一，当且仅当source为EFS时，可以传入sfs turbo的ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].count
    optional    integer    body    **参数解释：**
    配置实例个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].cpu_affinity
    optional    boolean    body    **参数解释：**
    表示是否启用绑核加速。
    **取值范围：**
    - true：启用绑核加速。
    - false：不启用绑核加速。
  --group_configs.[N].unit_configs.[N].custom_spec.arch
    optional    string    body    **参数解释：**
    架构类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    枚举值：x86 | arm64。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].custom_spec.ascend
    optional    integer    body    **参数解释：**
    Ascend芯片个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].custom_spec.cpu
    optional    number    body    **参数解释：**
    CPU核数。
    **约束限制：**
    不涉及。
    **取值范围：**
    支持配置小数，输入值不能小于0.01（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].custom_spec.gpu
    optional    number    body    **参数解释：**
    GPU个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    支持配置小数，输入值不能小于0（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].custom_spec.memory
    optional    integer    body    **参数解释：**
    内存，单位为MB。
    **约束限制：**
    不涉及。
    **取值范围：**
    仅支持整数。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].dumps.[N].address
    optional    string    body    **参数解释：**
    转储挂载目录来源地址，支持https或obs协议的obs地址。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].dumps.[N].mount_path
    optional    string    body    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].dumps.[N].source
    optional    string    body    **参数解释：**
    转储挂载目录来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    - [OBS：对象存储服务。](tag:hws,hws_hk)
    - OBSFS：OBS的文件系统接口。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].envs.{*}
    optional    string    body    **参数解释：**
    环境变量。
    **约束限制：**
    变量键长度不大于64，由字母、数字、下划线、中划线、点组成，不能以数字开头。值的输入内容不能存在HTML标签，包括<^>。
  --group_configs.[N].unit_configs.[N].files.[N].address
    optional    string    body    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].files.[N].efs_sub_path
    optional    string    body    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].files.[N].host_cache
    optional    boolean    body    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  --group_configs.[N].unit_configs.[N].files.[N].mount_path
    optional    string    body    **参数解释：**
    挂载到容器内的路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].files.[N].os_warm_up
    optional    boolean    body    **参数解释：**
    OS预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].files.[N].read_only
    optional    boolean    body    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].files.[N].source
    optional    string    body    **参数解释：**
    代码来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    如下参数不区分大小写
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    - LOCAL：挂载宿主机本地存储目录。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].files.[N].source_name
    optional    string    body    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].flavor
    optional    string    body    **参数解释：**
    资源规格，根据所提供版本选择适合业务的规格。当specification为custom为自定义规格。由custom_spec指定部署的规格配置。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].flavor_display_name
    optional    string    body    **参数解释：**
    资源规格的显示名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].group_count
    optional    integer    body    **参数解释：**
    单元副本数，当部署类型deploy_type为SINGLE或工作负载类型workload_type为DEPLOYMENT时，该参数无效。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 100] 或者为空。
    **默认取值：**
    默认值为1。
  --group_configs.[N].unit_configs.[N].group_policy.schedule_scope
    optional    string    body    **参数解释：**
    调度范围，仅A5超节点规格生效。
    **约束限制：**
    - 仅当资源池包含A5(snt9e)规格时有效，非A5规格不执行调度范围校验。
    - A5规格仅支持LWS工作负载类型，不支持DEPLOYMENT。
    - A5规格需要Volcano调度插件版本满足要求。
    **取值范围：**
    - HYPERNODE：超节点调度
    - SLICE：柜级调度
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].id
    optional    string    body    **参数解释：**
    实例单元ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].image.category
    optional    string    body    **参数解释：**
    镜像支持的规格。
    **约束限制：**
    不涉及。
    **取值范围：**
    - GPU：图形处理器。
    - CPU：中央处理器。
    - ASCEND：昇腾芯片。
    **默认取值：**
    CPU。
  --group_configs.[N].unit_configs.[N].image.id
    optional    string    body    **参数解释：**
    镜像ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].image.source
    optional    string    body    **参数解释：**
    镜像类别，标识镜像来源。
    **约束限制：**
    不涉及。
    **取值范围：**
    - SWR：软件仓库服务。
    - [IMAGE：[通用镜像]。](tag:hws,hws_hk)
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].image.swr_path
    optional    string    body    **参数解释：**
    镜像地址，source不同取值时，地址为不同值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].liveness_health.check_method
    optional    string    body    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    创建的时候，check_method不传值，默认：HTTP。
    更新的时候，check_method不传值，会报错。
  --group_configs.[N].unit_configs.[N].liveness_health.cmd
    optional    string    body    **参数解释：**
    当健康检查方式为EXEC时必填，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].liveness_health.failure_threshold
    optional    integer    body    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  --group_configs.[N].unit_configs.[N].liveness_health.initial_delay_seconds
    optional    integer    body    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  --group_configs.[N].unit_configs.[N].liveness_health.period_seconds
    optional    integer    body    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  --group_configs.[N].unit_configs.[N].liveness_health.protocol
    optional    string    body    **参数解释：**
    连接协议。默认HTTP。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTPS：超文本传输协议安全版。
    - HTTP：超文本传输协议。
    - WSS：网络通信协议安全版。
    - WS：网络通信协议。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].liveness_health.timeout_seconds
    optional    integer    body    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  --group_configs.[N].unit_configs.[N].liveness_health.url
    optional    string    body    **参数解释：**
    当健康检查方式为HTTP 时必填，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].address
    optional    string    body    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].asset_id
    optional    string    body    **参数解释：**
    预置资产id。
    **约束限制：**
    使用预置资产时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].efs_sub_path
    optional    string    body    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].host_cache
    optional    boolean    body    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  --group_configs.[N].unit_configs.[N].models.[N].mount_path
    optional    string    body    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线、反斜杠、下划线、点号、字母、数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].os_warm_up
    optional    boolean    body    **参数解释：**
    OS预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].read_only
    optional    boolean    body    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].source
    optional    string    body    **参数解释：**
    代码来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    如下参数不区分大小写
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    - LOCAL：挂载宿主机本地存储目录。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].models.[N].source_name
    optional    string    body    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].name
    optional    string    body    **参数解释：**
    实例单元角色名称。
    **约束限制：**
    最大长度为16字符，且需满足正则：^\[a-z0-9]([-a-z0-9]*[a-z0-9])?$
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].npu_reset_enable
    optional    boolean    body    **参数解释：**
    是否开启恢复策略。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：开启恢复策略。
    - false：不开启恢复策略。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].pool_resource_flavor
    optional    string    body    **参数解释：**
    节点池资源规格。
    **约束限制：**
    只能包含字母、数字、点、中划线和下划线。
    **取值范围：**
    长度不超过128字符。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].port
    optional    integer    body    **参数解释：**
    端口。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,65535]。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].readiness_health.check_method
    optional    string    body    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    创建的时候，check_method不传值，默认：HTTP。
    更新的时候，check_method不传值，会报错。
  --group_configs.[N].unit_configs.[N].readiness_health.cmd
    optional    string    body    **参数解释：**
    当健康检查方式为EXEC时必填，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].readiness_health.failure_threshold
    optional    integer    body    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  --group_configs.[N].unit_configs.[N].readiness_health.initial_delay_seconds
    optional    integer    body    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  --group_configs.[N].unit_configs.[N].readiness_health.period_seconds
    optional    integer    body    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  --group_configs.[N].unit_configs.[N].readiness_health.protocol
    optional    string    body    **参数解释：**
    连接协议。默认HTTP。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTPS：超文本传输协议安全版。
    - HTTP：超文本传输协议。
    - WSS：网络通信协议安全版。
    - WS：网络通信协议。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].readiness_health.timeout_seconds
    optional    integer    body    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  --group_configs.[N].unit_configs.[N].readiness_health.url
    optional    string    body    **参数解释：**
    当健康检查方式为HTTP 时必填，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].recovery
    optional    string    body    **参数解释：**
    自动重建策略，开启后，由于部署配置变更或者故障等原因导致Pod重启时，平台将按策略自动执行重建。若不开启，平台将不会主动干预处理。
    **约束限制：**
    不涉及。
    **取值范围：**
    - Instance：部署副本重建，故障时重新拉起整个部署。
    - Role：单元重建，当部署单元内的Pod出现故障时，重启该单元内的所有Pod。
    - Pod：Pod重建，故障时重新拉起故障pod。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].role
    optional    string    body    **参数解释：**
    实例单元角色。
    **约束限制：**
    不涉及。
    **取值范围：**
    - COMMON：表示其他角色。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].security_config.group_id
    optional    integer    body    **参数解释：**
    启动业务容器时设置的group_id，默认可为空。
    **取值范围：**
    [1, 60000]。
  --group_configs.[N].unit_configs.[N].security_config.user_id
    optional    integer    body    **参数解释：**
    启动业务容器时设置的user_id，默认可为空。
    **取值范围：**
    [1, 60000]。
  --group_configs.[N].unit_configs.[N].startup_health.check_method
    optional    string    body    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    创建的时候，check_method不传值，默认：HTTP。
    更新的时候，check_method不传值，会报错。
  --group_configs.[N].unit_configs.[N].startup_health.cmd
    optional    string    body    **参数解释：**
    当健康检查方式为EXEC时必填，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].startup_health.failure_threshold
    optional    integer    body    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  --group_configs.[N].unit_configs.[N].startup_health.initial_delay_seconds
    optional    integer    body    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  --group_configs.[N].unit_configs.[N].startup_health.period_seconds
    optional    integer    body    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  --group_configs.[N].unit_configs.[N].startup_health.protocol
    optional    string    body    **参数解释：**
    连接协议。默认HTTP。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTPS：超文本传输协议安全版。
    - HTTP：超文本传输协议。
    - WSS：网络通信协议安全版。
    - WS：网络通信协议。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].startup_health.timeout_seconds
    optional    integer    body    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  --group_configs.[N].unit_configs.[N].startup_health.url
    optional    string    body    **参数解释：**
    当健康检查方式为HTTP 时必填，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].termination_grace.pre_stop_cmd
    optional    string    body    **参数解释：** 停机命令在容器收到停止信号时触发，但必须在停机时间的宽限期内完成，否则容器会被强制停止。您可以通过该命令精细化操作，如关闭数据库连接、释放文件句柄、停止子进程等。
    **约束限制：**
    长度不超过255。
    **取值范围：**
    - 协议范围：http/https。
    - 端口范围：1-65535。
    - 地址范围：仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径，非斜杠（/）开头。
    **默认取值：**
    不涉及。
  --group_configs.[N].unit_configs.[N].termination_grace.termination_grace_period_seconds
    optional    integer    body    **参数解释：**
    该参数表示 Pod 收到停止信号到强制停止的最大时间窗口，用于 Pod 执行清理操作（如关闭连接、释放资源、保存状态等）。
    **约束限制：**
    长度不超过255。
    **取值范围：**
    - 协议范围：http/https。
    - 端口范围：1-65535。
    - 地址范围：仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径，非斜杠（/）开头。
    **默认取值：**
    不涉及。
  --group_configs.[N].update_at
    optional    integer    body    **参数解释：**
    更新时间，根据更新时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字。
  --group_configs.[N].version
    optional    string    body    **参数解释：**
    服务版本号，以数字及点号组成，形如1.0.1。
    **约束限制：**
    不涉及。
    **取值范围：**
    1.0.0 ~ 99.99.99，长度不超过8位。
    **默认取值：**
    不涉及。
  --group_configs.[N].version_count
    optional    integer    body    **参数解释：**
    服务版本数量。
    **取值范围：**
    不涉及。
  --group_configs.[N].version_id
    optional    string    body    **参数解释：**
    版本id，可通过查询version列表查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --group_configs.[N].workload_type
    optional    string    body    **参数解释：**
    工作负载类型。
    **取值范围：**
    - DEPLOYMENT：DEPLOYMENT类型
    - LWS：LWS类型
  --log_configs.[N].files.[N].file_pattern
    optional    string    body    **参数解释：**
    日志文件名称。
    **约束限制：**
    只能包含大写字母，小写字母，数字或特殊字符-_*?，不支持.gz .tar .zip后缀类型，长度不能超过 255 个字符。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及。
  --log_configs.[N].files.[N].log_path
    optional    string    body    **参数解释：**
    日志文件路径。
    **约束限制：**
    1.路径必须以 / 开头，且第一级目录不能使用通配符，只能包含大写字母，小写字母，数字或特殊符号-_/*?，长度不能超过 512 个字符。
    2.最多允许三级目录使用通配符进行匹配。
    **取值范围：**
    不涉及
    **默认取值：**
    不涉及。
  --log_configs.[N].log_group_id
    optional    string    body    **参数解释：**
    日志组ID，用户选择自己已有的日志组，不填时，会自动创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --log_configs.[N].log_stream_id
    optional    string    body    **参数解释：**
    日志流id，用户选择自己已有的日志组。不填时，会自动创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --log_configs.[N].status
    optional    string    body    **参数解释：**
    日志服务状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
    **默认取值：**
    ON。
  --log_configs.[N].type
    optional    string    body    **参数解释：**
    LTS日志类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - STDOUT：容器标准输出
    - EVENT：Kubernetes事件
    - FILE：容器日志文件
    **默认取值：**
    不涉及。
  --lts_strategy
    optional    string    body    **参数解释：**
    日志策略。
    **约束限制：**
    不涉及。
    **取值范围：**
    - POOL：使用资源池日志插件配置的日志流。
    - AUTO_CREATE：自动创建日志流。
    - DEFAULT: 由系统决定日志策略
    **默认取值：**
    AUTO_CREATE：自动创建日志流。
  --runtime_config.server_task_limit.max_task
    optional    integer    body    **参数解释：**
    单个服务任务限制总数。
    **取值范围：**
    [0, 10000]。
  --runtime_config.service_invoke.custom_urls.[N]
    optional    array<string>    body    **参数解释：**
    服务的自定义调用地址。
    **取值范围：**
     不涉及。
  --runtime_config.service_invoke.dynamic_routing_enable
    optional    boolean    body    **参数解释：**
    动态路由开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    - TRUE：开启动态路由。
    - FALSE：不开启动态路由。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.elb_connection.ca_cert_id
    optional    string    body    **参数解释：**
    负载均衡器的HTTPS监听器配置的客户端证书ID。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置，否则忽略该配置
    **取值范围：**
    不涉及。
    **默认取值：**
     不涉及。
  --runtime_config.service_invoke.elb_connection.elb_id
    optional    string    body    **参数解释：**
    负载均衡器ID。
    **约束限制：**
     不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
     不涉及。
  --runtime_config.service_invoke.elb_connection.m_tls
    optional    boolean    body    **参数解释：**
    负载均衡器的HTTPS监听器是否开启双向认证。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置为true，否则忽略该配置
    **取值范围：**
    不涉及。
    **默认取值：**
    false
  --runtime_config.service_invoke.elb_connection.server_cert_id
    optional    string    body    **参数解释：**
    负载均衡器的HTTPS监听器配置的服务端证书ID。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置，否则忽略该配置。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.elb_connection.sni_cert_ids.[N]
    optional    array<string>    body    **参数解释：**
    负载均衡器的HTTPS监听器配置的SNI（服务器名称指示）证书ID列表。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置，否则忽略该配置。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.ems_enable
    optional    boolean    body    **参数解释：**
    是否开启EMS加速。
    **约束限制：**
    不涉及。
    **取值范围：**
    - TRUE：开启EMS加速。
    - FALSE：不开启EMS加速。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.fuse_configs.error_rate_fuse_enable
    optional    boolean    body    **参数解释：**
    错误率熔断开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    * true：开启错误率熔断。
    * false：不打开错误率熔断。
    **默认取值：**
    false：不打开错误率熔断。
  --runtime_config.service_invoke.fuse_configs.error_rate_threshold
    optional    number    body    **参数解释：**
    错误率熔断阈值。
    **约束限制：**
    不涉及。
    **取值范围：**
    (0, 1]（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.internet_access_enable
    optional    boolean    body    **参数解释：**
    外网访问。
    不涉及。
    **约束限制：**
    不涉及。
    **取值范围：**
    - TRUE：要外网访问。
    - FALSE：无需内网审批。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.intranet_approval_enable
    optional    boolean    body    **参数解释：**
    内网审批。
    **约束限制：**
    不涉及。
    **取值范围：**
    - TRUE：要内网审批。
    - FALSE：无需内网审批。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.metric_api_path
    optional    string    body    **参数解释：**
    指标接口path。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.metric_api_port
    optional    string    body    **参数解释：**
    指标接口端口号。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 65535]。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.metric_api_scheme
    optional    string    body    **参数解释：**
    指标接口服务请求协议。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：HTTP协议。
    - HTTPS：HTTPS协议。
    **默认取值：**
    不涉及。
  --runtime_config.service_invoke.request_retry_cnt_max
    optional    integer    body    **参数解释：**
    proxy支持请求重调度的重试次数
    **约束限制：**
     不涉及。	
    **取值范围：**
    [1, 10]。
    **默认取值：**
     不涉及。
  --runtime_config.service_invoke.request_retry_enable
    optional    boolean    body    **参数解释：**
    proxy支持请求重调度开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：开启proxy支持请求重调度。
    - false：不开启proxy支持请求重调度。
    **默认取值：**
    false
  --runtime_config.service_invoke.request_retry_interval_ms
    optional    integer    body    **参数解释：**
    proxy支持请求重调度的重试间隔，单位ms
    **约束限制：**
     不涉及。	
    **取值范围：**
    [1, 10000]。
    **默认取值：**
     不涉及。
  --runtime_config.service_invoke.strategy
    optional    string    body    **参数解释：**
    智能路由策略（861版本该字段在高级配置中）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ROUND_ROBIN：轮询。
    - ORIGIN_IP_HASH：源IP哈希。
    - MIN_CONN：最小连接数。
    - MIN_FIRST_TOKEN_TIME：最小首token时延。
    - COMPOSITE： 综合负载。
    - SLO_BASED：SLO优先级。
    **默认取值：**
    不涉及。
  --runtime_config.service_limit.ip_black_list.[N]
    optional    array<string>    body    **参数解释：**
    IP黑名单。
    **约束限制：**
    不涉及。
  --runtime_config.service_limit.ip_white_list.[N]
    optional    array<string>    body    **参数解释：**
    IP白名单。
    **约束限制：**
    不涉及。
  --runtime_config.service_secret.group_enable
    optional    boolean    body    **参数解释：**
    是否启用镜像的用户组。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用镜像的用户组。
    - false：不启用镜像的用户组。
    **默认取值：**
    false。
  --runtime_config.service_secret.group_id
    optional    integer    body    **参数解释：**
    镜像的用户组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    1000~4294967294。
    **默认取值：**
    不涉及。
  --runtime_config.service_secret.secret_enable
    optional    boolean    body    **参数解释：**
    是否启用密钥。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用密钥。
    - false：不启用密钥。
    **默认取值：**
    false。
  --runtime_config.service_secret.secret_type
    optional    string    body    **参数解释：**
    密钥类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - custom：自定义密钥。
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
    **默认取值：**
    不涉及。
  --runtime_config.service_secret.secret_volumes.[N].mount_path
    optional    string    body    **参数解释：**
    挂载路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  --runtime_config.service_secret.secret_volumes.[N].secret_key
    optional    string    body    **参数解释：**
    密钥key。
    **约束限制：**
    匹配一个长度在1到63之间的字符串，只能包含字母、数字、点、下划线和连字符，并且不能以两个连续的点（..）开头。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --runtime_config.service_secret.secret_volumes.[N].secret_name
    optional    string    body    **参数解释：**
    密钥名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --runtime_config.service_secret.secret_volumes.[N].secret_value
    optional    string    body    **参数解释：**
    密钥值。
    **约束限制：**
    长度在1~32768，Base64编码后的密钥值。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --runtime_config.smart_routing_enable
    optional    boolean    body    **参数解释：**
    智能分流开启字段。
    **取值范围：**
    [true, false]。
  --schedule.[N].duration
    optional    integer    body    **参数解释：**
    对应的时间单位的数值。
    **约束限制：**
    与time_unit共同确认时间设置的范围是1分钟~7天之间。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --schedule.[N].time_unit
    optional    string    body    **参数解释：**
    时间的单位。
    **约束限制：**
    与duration共同确认时间设置的范围是1分钟~7天之间。
    **取值范围：**
    - MINUTES：分钟。
    - HOURS：小时。
    - DAYS：天。
    **默认取值：**
    不涉及。
  --schedule.[N].type
    optional    string    body    **参数解释：**
    调度类型，当前仅支持取值为STOP。
    **约束限制：**
    不涉及。
    **取值范围：**
    - STOP：停止。
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：** 标签键字段。
    **约束限制：** 不涉及。
    **取值范围：** 长度为1~128，标签的键可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
    **默认取值：** 不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签value值。
    **约束限制：**
    最大长度为256。
    **取值范围：**
    任意数量的字母、数字、空格、下划线、点、冒号、斜杠、等号、加号、减号、@等字符开始和结束的字符串。
    **默认取值：**
    不涉及。
  --task_type
    optional    string    body    **参数解释：**
    模型类型。
    **取值范围：**
    - TEXT_GENERATION：文本生成
    - IMAGE_UNDERSTANDING：图像理解
    - VIDEO_GENERATION：视频生成
    - IMAGE_GENERATION：图像生成
    - RERANK：重排序
    - VECTOR_MODEL：向量模型
    - EMBEDDING：Embedding嵌入
  --upgrade_config.rolling_update.max_surge
    optional    string    body    **参数解释：**
    滚动更新时最多可以启动多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  --upgrade_config.rolling_update.max_unavailable
    optional    string    body    **参数解释：**
    滚动更新时最多可以删除多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  --upgrade_config.type
    optional    string    body    **参数解释：**
    升级类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ROLLING：滚动升级，默认值。
    **默认取值：**
    不涉及。
  --version
    optional    string    body    **参数解释：**
    服务版本号，以数字及点号组成，形如1.0.1。
    **约束限制：**
    不涉及。
    **取值范围：**
    1.0.0 ~ 99.99.99，长度不超过8位。
    **默认取值：**
    前端可不传默认设置为1.0.0。
  --workload_type
    optional    string    body    **参数解释：**
    工作负载类型。
    **取值范围：**
    - DEPLOYMENT：DEPLOYMENT类型
    - LWS：LWS类型
  --workspace_id
    optional    string    body    **参数解释：**
    工作空间ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 0：默认空间ID。
    - 由数字和小写字母组成的32位字符：其他空间ID，可参考[工作空间创建](CreateWorkspace.xml)。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ModelArts CreateInferService --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ModelArts CreateInferService --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "custom_metrics_path": "string",
    "deploy_timeout_minutes": 0,
    "deploy_type": "SINGLE",
    "description": "sample",
    "group_configs": [
      {
        "advanced_config": {
          "custom_metrics_path": "string",
          "deploy_timeout_minutes": 0,
          "dynamic_routing_enable": true,
          "ems_enable": true,
          "metric_api_path": "string",
          "metric_api_port": "string",
          "metric_api_scheme": "string",
          "mooncake_enable": true,
          "port": 0,
          "protocol": "string",
          "service_secret": {
            "group_enable": true,
            "group_id": 0,
            "secret_enable": true,
            "secret_type": "string",
            "secret_volumes": [
              {
                "mount_path": "string",
                "secret_key": "string",
                "secret_name": "string",
                "secret_value": "string"
              }
            ]
          },
          "strategy": "string",
          "upgrade_config": {
            "rolling_update": {
              "max_surge": "string",
              "max_unavailable": "string"
            },
            "type": "string"
          }
        },
        "count": 0,
        "deploy_type": "string",
        "description": "string",
        "framework": "COMMON",
        "high_avail_switch": true,
        "id": "string",
        "mirror_traffic_enable": true,
        "mirror_traffic_weight": "string",
        "model": {
          "address": "string",
          "asset_id": "string",
          "efs_sub_path": "string",
          "host_cache": true,
          "mount_path": "string",
          "os_warm_up": true,
          "read_only": true,
          "source": "string",
          "source_name": "string"
        },
        "name": "string",
        "pool_id": "string",
        "priority": 0,
        "running_count": 0,
        "schedule_strategy": "string",
        "secret_name": "string",
        "secret_type": "string",
        "system_log_dump_enable": true,
        "unit_configs": [
          {
            "affinity": {
              "affinity_type": "string",
              "required": true,
              "selection_mode": "string",
              "targets": {
                "{*}": "value"
              }
            },
            "cmd": "string",
            "codes": [
              {
                "address": "string",
                "efs_sub_path": "string",
                "mount_path": "string",
                "read_only": true,
                "source": "string",
                "source_id": "string"
              }
            ],
            "count": 0,
            "cpu_affinity": true,
            "custom_spec": {
              "arch": "string",
              "ascend": 0,
              "cpu": 0,
              "gpu": 0,
              "memory": 0
            },
            "dumps": [
              {
                "address": "string",
                "mount_path": "string",
                "source": "string"
              }
            ],
            "envs": {
              "{*}": "value"
            },
            "files": [
              {
                "address": "string",
                "efs_sub_path": "string",
                "host_cache": true,
                "mount_path": "string",
                "os_warm_up": true,
                "read_only": true,
                "source": "string",
                "source_name": "string"
              }
            ],
            "flavor": "string",
            "flavor_display_name": "string",
            "group_count": 0,
            "group_policy": {
              "schedule_scope": "string"
            },
            "id": "string",
            "image": {
              "category": "string",
              "id": "string",
              "source": "string",
              "swr_path": "string"
            },
            "liveness_health": {
              "check_method": "string",
              "cmd": "string",
              "failure_threshold": 0,
              "initial_delay_seconds": 0,
              "period_seconds": 0,
              "protocol": "string",
              "timeout_seconds": 0,
              "url": "string"
            },
            "models": [
              {
                "address": "string",
                "asset_id": "string",
                "efs_sub_path": "string",
                "host_cache": true,
                "mount_path": "string",
                "os_warm_up": true,
                "read_only": true,
                "source": "string",
                "source_name": "string"
              }
            ],
            "name": "string",
            "npu_reset_enable": true,
            "pool_resource_flavor": "string",
            "port": 0,
            "readiness_health": {
              "check_method": "string",
              "cmd": "string",
              "failure_threshold": 0,
              "initial_delay_seconds": 0,
              "period_seconds": 0,
              "protocol": "string",
              "timeout_seconds": 0,
              "url": "string"
            },
            "recovery": "string",
            "role": "string",
            "security_config": {
              "group_id": 0,
              "user_id": 0
            },
            "startup_health": {
              "check_method": "string",
              "cmd": "string",
              "failure_threshold": 0,
              "initial_delay_seconds": 0,
              "period_seconds": 0,
              "protocol": "string",
              "timeout_seconds": 0,
              "url": "string"
            },
            "termination_grace": {
              "pre_stop_cmd": "string",
              "termination_grace_period_seconds": 0
            }
          }
        ],
        "update_at": 1727320855887,
        "version": "string",
        "version_count": 2,
        "version_id": "string",
        "weight": 0,
        "workload_type": "string"
      }
    ],
    "log_configs": [
      {
        "files": [
          {
            "file_pattern": "string",
            "log_path": "string"
          }
        ],
        "log_group_id": "string",
        "log_stream_id": "string",
        "status": "string",
        "type": "string"
      }
    ],
    "lts_strategy": "POOL",
    "name": "service001",
    "runtime_config": {
      "server_task_limit": {
        "max_task": 0
      },
      "service_invoke": {
        "auth_type": "string",
        "custom_urls": [
          {}
        ],
        "dynamic_routing_enable": true,
        "elb_connection": {
          "ca_cert_id": "string",
          "elb_id": "string",
          "m_tls": true,
          "server_cert_id": "string",
          "sni_cert_ids": [
            {}
          ]
        },
        "ems_enable": true,
        "fuse_configs": {
          "error_rate_fuse_enable": true,
          "error_rate_threshold": 0
        },
        "internet_access_enable": true,
        "intranet_approval_enable": true,
        "metric_api_path": "string",
        "metric_api_port": "string",
        "metric_api_scheme": "string",
        "port": 0,
        "protocol": "string",
        "request_retry_cnt_max": 0,
        "request_retry_enable": true,
        "request_retry_interval_ms": 0,
        "strategy": "string"
      },
      "service_limit": {
        "ip_black_list": [
          {}
        ],
        "ip_white_list": [
          {}
        ],
        "rate_limit": {
          "num": 0,
          "unit": "string"
        },
        "request_size_limit": 0,
        "request_timeout": 0
      },
      "service_secret": {
        "group_enable": true,
        "group_id": 0,
        "secret_enable": true,
        "secret_type": "string",
        "secret_volumes": [
          {
            "mount_path": "string",
            "secret_key": "string",
            "secret_name": "string",
            "secret_value": "string"
          }
        ]
      },
      "smart_routing_enable": true
    },
    "schedule": [
      {
        "duration": 0,
        "time_unit": "string",
        "type": "string"
      }
    ],
    "tags": [
      {
        "key": "key1",
        "value": "value1"
      }
    ],
    "task_type": "string",
    "type": "REAL_TIME",
    "upgrade_config": {
      "rolling_update": {
        "max_surge": "string",
        "max_unavailable": "string"
      },
      "type": "string"
    },
    "version": "0.0.1",
    "workload_type": "string",
    "workspace_id": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ModelArts CreateInferService --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    服务ID，在[创建服务](CreateInferService.xml)时即可在返回体中获取，也可通过[查询服务列表](ListInferServices.xml)获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **取值范围：**
    不涉及。
  name
    string    **参数解释：**
    服务名，用户在[创建服务](CreateInferService.xml)时自定义的名称。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
  workspace_id
    string    **参数解释：**
    工作空间ID。
    **取值范围：**
    - 0：默认空间ID。
    - 由数字和小写字母组成的32位字符：其他空间ID，可参考[工作空间创建](CreateWorkspace.xml)。
  type
    string    **参数解释：**
    推理服务类型。
    **取值范围：**
    - REAL_TIME：在线服务。
    - ASYNC_REAL_TIME：异步服务。
  deploy_type
    string    **参数解释：**
    部署方式。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
  status
    string    **参数解释：**
    服务当前状态。
    **取值范围：**
    - DEPLOYING：部署中 。
    - FAILED：失败 。
    - STOPPED：停止。
    - RUNNING：运行中。
    - DELETING：删除中 。
    - STOPPING：停止中 。
    - CONCERNING：告警 。
    - UPGRADING：升级中 。
    - ERROR：异常 。
    - INIT：待部署。
  failure_reason
    string    **参数解释：**
    在线服务失败原因。
    **取值范围：**
    不涉及。
  version.id
    string    **参数解释：**
    版本id。
    **取值范围：**
    不涉及。
  version.version
    string    **参数解释：**
    版本号。
    **取值范围：**
    不涉及。
  version.description
    string    **参数解释：**
    描述。
    **取值范围：**
    不涉及。
  version.predict_url
    string    **参数解释：**
    推理请求的访问地址。
    **取值范围：**
    不涉及。
  version.runtime_config.service_invoke.port
    integer    **参数解释：**
    服务端口号。
    **取值范围：**
    [1, 65535]。
  version.runtime_config.service_invoke.protocol
    string    **参数解释：**
    服务请求协议。当选择WSS与WS时，服务接口会升级为WebSocket。开启WebSocket时，不支持同时设置“服务流量限制”。
    **取值范围：**
    - HTTP：HTTP协议。
    - HTTPS：HTTPS协议。
    - WSS：WebSocket Secure协议。
    - WS：WebSocket协议。
  version.runtime_config.service_invoke.auth_type
    string    **参数解释：**
    认证类型。
    **取值范围：**
    - TOKEN：IAM Token认证。
    - API_KEY：API Key认证。
    - NONE：无认证。
  version.runtime_config.service_invoke.internet_access_enable
    boolean    **参数解释：**
    外网访问。
    **取值范围：**
    - TRUE：要外网访问。
    - FALSE：不要外网访问。
  version.runtime_config.service_invoke.intranet_approval_enable
    boolean    **参数解释：**
    内网审批。
    **取值范围：**
    - TRUE：要内网审批。
    - FALSE：不要内网审批。
  version.runtime_config.service_invoke.dynamic_routing_enable
    boolean    **参数解释：**
    动态路由开关。
    **取值范围：**
    - TRUE：开启动态路由。
    - FALSE：不开启动态路由。
  version.runtime_config.service_invoke.strategy
    string    **参数解释：**
    智能路由策略。
    **取值范围：**
    - ROUND_ROBIN：轮询。
    - ORIGIN_IP_HASH：源IP哈希。
    - MIN_CONN：最小连接数。
    - MIN_FIRST_TOKEN_TIME：最小首token时延。
    - COMPOSITE：综合负载。
    - SLO_BASED：SLO优先级。
  version.runtime_config.service_invoke.metric_api_scheme
    string    **参数解释：**
    指标接口服务请求协议。
    **取值范围：**
    - HTTP：HTTP协议。
    - HTTPS：HTTPS协议。
  version.runtime_config.service_invoke.metric_api_port
    string    **参数解释：**
    指标接口端口号。
    **取值范围：**
    [1, 65535]。
  version.runtime_config.service_invoke.metric_api_path
    string    **参数解释：**
    指标接口path。
    **取值范围：**
    不涉及。
  version.runtime_config.service_invoke.ems_enable
    boolean    **参数解释：**
    是否开启EMS加速。
    **取值范围：**
    - TRUE：开启EMS加速。
    - FALSE：不开启EMS加速。
  version.runtime_config.service_invoke.request_retry_enable
    boolean    **参数解释：**
    proxy支持请求重调度开关。
    **取值范围：**
    - true：开启proxy支持请求重调度。
    - false：不开启proxy支持请求重调度。
  version.runtime_config.service_invoke.request_retry_cnt_max
    integer    **参数解释：**
    proxy支持请求重调度的重试次数
    **取值范围：**
    [1, 10]。
  version.runtime_config.service_invoke.request_retry_interval_ms
    integer    **参数解释：**
    proxy支持请求重调度的重试间隔，单位ms
    **取值范围：**
    [1, 10000]。
  version.runtime_config.service_invoke.fuse_configs.error_rate_fuse_enable
    boolean    **参数解释：**
    错误率熔断开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    * true：开启错误率熔断。
    * false：不打开错误率熔断。
    **默认取值：**
    false：不打开错误率熔断。
  version.runtime_config.service_invoke.fuse_configs.error_rate_threshold
    number    **参数解释：**
    错误率熔断阈值。
    **约束限制：**
    不涉及。
    **取值范围：**
    (0, 1]（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  version.runtime_config.service_invoke.elb_connection.elb_id
    string    **参数解释：**
    负载均衡器ID。
    **约束限制：**
     不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
     不涉及。
  version.runtime_config.service_invoke.elb_connection.listener_id
    string    **参数解释：**
    负载均衡器的监听器ID。
    **约束限制：**
     不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
     不涉及。
  version.runtime_config.service_invoke.elb_connection.m_tls
    boolean    **参数解释：**
    负载均衡器的HTTPS监听器是否开启双向认证。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置为true，否则忽略该配置
    **取值范围：**
    不涉及。
    **默认取值：**
    false
  version.runtime_config.service_invoke.elb_connection.ca_cert_id
    string    **参数解释：**
    负载均衡器的HTTPS监听器配置的客户端证书ID。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置，否则忽略该配置
    **取值范围：**
    不涉及。
    **默认取值：**
     不涉及。
  version.runtime_config.service_invoke.elb_connection.server_cert_id
    string    **参数解释：**
    负载均衡器的HTTPS监听器配置的服务端证书ID。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置，否则忽略该配置。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.runtime_config.service_invoke.elb_connection.sni_cert_ids.[N]
    array<string>    **参数解释：**
    负载均衡器的HTTPS监听器配置的SNI（服务器名称指示）证书ID列表。
    **约束限制：**
    仅推理服务协议为HTTPS或WSS时可配置，否则忽略该配置。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.runtime_config.service_invoke.elb_connection.status
    string    **参数解释：**
    ELB连接状态。
    **约束限制：**
    仅在响应中返回，请求中传入不生效。
    **取值范围：**
    - CONNECTING：连接中。
    - CONNECTED：已连接。
    - CONNECT_FAILED：连接失败。
    - DISCONNECTING：断开中
    - DISCONNET_FAILED：断开失败
    **默认取值：**
    不涉及。
  version.runtime_config.service_invoke.elb_connection.message
    string    **参数解释：**
    ELB连接失败时的错误信息。
    **约束限制：**
    仅在响应中返回，请求中传入不生效；仅当ELB连接状态为CONNECT_FAILED时返回。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.runtime_config.service_invoke.elb_connection.residual_resources.elb_listener_id
    string    **参数解释：**
    负载均衡器监听器ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.runtime_config.service_invoke.elb_connection.residual_resources.elb_pool_id
    string    **参数解释：**
    后端服务器组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.runtime_config.service_invoke.elb_connection.residual_resources.vpcep_id
    string    **参数解释：**
    终端节点ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.runtime_config.service_limit.rate_limit.num
    integer    **参数解释：**
    服务流量限制是指指定单位内一个服务能够被访问的次数上限。
    **取值范围：**
    1-10000。
  version.runtime_config.service_limit.rate_limit.unit
    string    **参数解释：**
    流量限制单元。
    **取值范围：**
    - NANOS（纳秒）。
    - MICROS（微秒）。
    - MILLIS（毫秒）。
    - SECONDS（秒）。
    - MINUTES（分钟）。
    - HOURS（小时）。
    - DAYS（天）。
  version.runtime_config.service_limit.request_size_limit
    integer    **参数解释：**
    请求大小限制。
    **取值范围：**
    1-50M。
  version.runtime_config.service_limit.request_timeout
    integer    **参数解释：**
    超时时间。
    **取值范围：**
    1到7200秒。
  version.runtime_config.service_limit.ip_white_list.[N]
    array<string>    **参数解释：**
    IP白名单。
  version.runtime_config.service_limit.ip_black_list.[N]
    array<string>    **参数解释：**
    IP黑名单。
  version.runtime_config.service_secret.secret_enable
    boolean    **参数解释：**
    是否启用密钥。
    **取值范围：**
    - true：启用密钥。
    - false：不启用密钥。
  version.runtime_config.service_secret.secret_type
    string    **参数解释：**
    密钥类型。
    **取值范围：**
    - custom：自定义密钥。
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
  version.runtime_config.service_secret.secret_volumes.[N].secret_name
    string    **参数解释：**
    密钥名称。
    **取值范围：**
    不涉及。
  version.runtime_config.service_secret.secret_volumes.[N].secret_key
    string    **参数解释：**
    密钥key。
    **取值范围：**
    长度不大于63。
  version.runtime_config.service_secret.secret_volumes.[N].secret_value
    string    **参数解释：**
    密钥值。
    **取值范围：**
    长度不大于32768。
  version.runtime_config.service_secret.secret_volumes.[N].mount_path
    string    **参数解释：**
    挂载路径。
    **取值范围：**
    不涉及。
  version.runtime_config.service_secret.group_enable
    boolean    **参数解释：**
    是否启用镜像的用户组。
    **取值范围：**
    - true：启用镜像的用户组。
    - false：不启用镜像的用户组。
  version.runtime_config.service_secret.group_id
    integer    **参数解释：**
    镜像的用户组ID。
    **取值范围：**
    1000~4294967294。
  version.runtime_config.server_task_limit.max_task
    integer    **参数解释：**
    单个服务任务限制总数。
    **取值范围：**
    [0, 10000]。
  version.runtime_config.smart_routing_enable
    boolean    **参数解释：**
    智能分流开启字段。
    **取值范围：**
    [true, false]。
  version.upgrade_config.type
    string    **参数解释：**
    升级类型。
    **取值范围：**
    - ROLLING：滚动升级，默认值。
  version.upgrade_config.rolling_update.max_surge
    string    **参数解释：**
    滚动更新时最多可以启动多少个Pod。
    **取值范围：**
    不涉及。
  version.upgrade_config.rolling_update.max_unavailable
    string    **参数解释：**
    滚动更新时最多可以删除多少个Pod。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].id
    string    **参数解释：**
    部署ID。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].name
    string    **参数解释：**
    部署名称。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].pool_id
    string    **参数解释：**
    资源池ID，查询指定资源池下的服务，默认不过滤。可通过[查询资源池列表](ShowPool.xml)获取。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].count
    integer    **参数解释：**
    部署场景下，服务实例数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 128]。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].system_log_dump_enable
    boolean    **参数解释：**
    系统日志转储开关。
    **约束限制：**
    只有NPU资源池有，且逻辑池是没有的。
    **取值范围：**
    不涉及。
    **默认取值：**
    false。
  version.instance_groups.[N].unit_configs.[N].id
    string    **参数解释：**
    实例单元ID。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].name
    string    **参数解释：**
    实例单元名称。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].role
    string    **参数解释：**
    实例单元角色。
    **取值范围：**
    - COMMON：表示其他角色。
  version.instance_groups.[N].unit_configs.[N].custom_spec.gpu
    number    **参数解释：**
    GPU个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    支持配置小数，输入值不能小于0（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].custom_spec.memory
    integer    **参数解释：**
    内存，单位为MB。
    **约束限制：**
    不涉及。
    **取值范围：**
    仅支持整数。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].custom_spec.cpu
    number    **参数解释：**
    CPU核数。
    **约束限制：**
    不涉及。
    **取值范围：**
    支持配置小数，输入值不能小于0.01（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].custom_spec.ascend
    integer    **参数解释：**
    Ascend芯片个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].custom_spec.arch
    string    **参数解释：**
    架构类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    枚举值：x86 | arm64。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].flavor
    string    **参数解释：**
    资源规格，根据所提供版本选择适合业务的规格。当specification为custom时表示自定义规格。由custom_spec指定部署的规格配置。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].image.id
    string    **参数解释：**
    镜像id。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].image.source
    string    **参数解释：**
    镜像类别，标识镜像来源。
    **取值范围：**
    - SWR：软件仓库服务。
  version.instance_groups.[N].unit_configs.[N].image.swr_path
    string    **参数解释：**
    镜像地址，source不同取值时，地址为不同值。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].image.category
    string    **参数解释：**
    镜像支持的规格。
    **取值范围：**
    - GPU：图形处理器。
    - CPU：中央处理器。
    - ASCEND：昇腾芯片。
  version.instance_groups.[N].unit_configs.[N].models.[N].source
    string    **参数解释：**
    代码来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    如下参数不区分大小写
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    - [TRAIN：训练作业。](tag:hws)
    - LOCAL：挂载宿主机本地存储目录。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].source_id
    string    **参数解释：**
    来源ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线、反斜杠、下划线、点号、字母、数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].host_cache
    boolean    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  version.instance_groups.[N].unit_configs.[N].models.[N].efs_sub_path
    string    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].read_only
    boolean    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].os_warm_up
    boolean    **参数解释：**
    OS预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].source_name
    string    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].models.[N].asset_id
    string    **参数解释：**
    预置资产id。
    **约束限制：**
    使用预置资产时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].files.[N].source
    string    **参数解释：**
    代码来源类别。
    **取值范围：**
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    - LOCAL：挂载宿主机本地存储目录。
  version.instance_groups.[N].unit_configs.[N].files.[N].address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].files.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].files.[N].host_cache
    boolean    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **取值范围：**
    - true：支持。
    - false：不支持。
  version.instance_groups.[N].unit_configs.[N].files.[N].efs_sub_path
    string    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].files.[N].read_only
    boolean    **参数解释：**
    挂载权限设置，是否只读。
    **取值范围：**
    - true：只读。
    - false：非只读。
  version.instance_groups.[N].unit_configs.[N].files.[N].os_warm_up
    boolean    **参数解释：**
    OS预热。
    **取值范围：**
    - true：预热。
    - false：不预热。
  version.instance_groups.[N].unit_configs.[N].files.[N].source_name
    string    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].codes.[N].source
    string    **参数解释：**
    代码来源类别。
    **取值范围：**
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
  version.instance_groups.[N].unit_configs.[N].codes.[N].address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].codes.[N].source_id
    string    **参数解释：**
    代码来源ID，与address二选一，当且仅当source为EFS时，可以传入sfs turbo的ID。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].codes.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].codes.[N].efs_sub_path
    string    **参数解释：**
    EFS子路径。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].codes.[N].read_only
    boolean    **参数解释：**
    挂载权限设置, 是否只读。
    **取值范围：**
    - true：只读。
    - false：非只读。
  version.instance_groups.[N].unit_configs.[N].dumps.[N].source
    string    **参数解释：**
    用户转储来源类别。
    **取值范围：**
    - [OBS：对象存储服务。](tag:hws,hws_hk)
    - OBSFS：OBS的文件系统接口。
  version.instance_groups.[N].unit_configs.[N].dumps.[N].address
    string    **参数解释：**
    用户转储来源地址，格式遵循不同存储系统。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].dumps.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].dumps.[N].type
    string    **参数解释：**
    转储类型。
    **取值范围：**
    - DUMP：用户自定义转储。
    - DUMP_SYS：系统转储。
  version.instance_groups.[N].unit_configs.[N].count
    integer    **参数解释：**
    配置实例个数。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].cpu_affinity
    boolean    **参数解释：**
    表示是否启用绑核加速。
    **取值范围：**
    - true：启用绑核加速。
    - false：不启用绑核加速。
  version.instance_groups.[N].unit_configs.[N].group_count
    integer    **参数解释：**
    单元副本数，当部署类型deploy_type为SINGLE或工作负载类型workload_type为DEPLOYMENT时，该参数无效。
    **取值范围：**
    [1, 100] 或者为空。
    **默认取值：**
    默认值为1。
  version.instance_groups.[N].unit_configs.[N].cmd
    string    **参数解释：**
    启动命令。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].envs.{*}
    string    **参数解释：**
    环境变量。
  version.instance_groups.[N].unit_configs.[N].readiness_health.check_method
    string    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].readiness_health.cmd
    string    **参数解释：**
    当健康检查方式为EXEC时，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].readiness_health.url
    string    **参数解释：**
    当健康检查方式为HTTP 时，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].readiness_health.protocol
    string    **参数解释：**
    连接协议。默认HTTP。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTPS：超文本传输协议安全版。
    - HTTP：超文本传输协议。
    - WSS：网络通信协议安全版。
    - WS：网络通信协议。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].readiness_health.initial_delay_seconds
    integer    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  version.instance_groups.[N].unit_configs.[N].readiness_health.timeout_seconds
    integer    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  version.instance_groups.[N].unit_configs.[N].readiness_health.period_seconds
    integer    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  version.instance_groups.[N].unit_configs.[N].readiness_health.failure_threshold
    integer    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  version.instance_groups.[N].unit_configs.[N].startup_health.check_method
    string    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].startup_health.cmd
    string    **参数解释：**
    当健康检查方式为EXEC时，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].startup_health.url
    string    **参数解释：**
    当健康检查方式为HTTP 时，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].startup_health.protocol
    string    **参数解释：**
    连接协议。默认HTTP。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTPS：超文本传输协议安全版。
    - HTTP：超文本传输协议。
    - WSS：网络通信协议安全版。
    - WS：网络通信协议。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].startup_health.initial_delay_seconds
    integer    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  version.instance_groups.[N].unit_configs.[N].startup_health.timeout_seconds
    integer    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  version.instance_groups.[N].unit_configs.[N].startup_health.period_seconds
    integer    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  version.instance_groups.[N].unit_configs.[N].startup_health.failure_threshold
    integer    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  version.instance_groups.[N].unit_configs.[N].liveness_health.check_method
    string    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].liveness_health.cmd
    string    **参数解释：**
    当健康检查方式为EXEC时，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].liveness_health.url
    string    **参数解释：**
    当健康检查方式为HTTP 时，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].liveness_health.protocol
    string    **参数解释：**
    连接协议。默认HTTP。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTPS：超文本传输协议安全版。
    - HTTP：超文本传输协议。
    - WSS：网络通信协议安全版。
    - WS：网络通信协议。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].liveness_health.initial_delay_seconds
    integer    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  version.instance_groups.[N].unit_configs.[N].liveness_health.timeout_seconds
    integer    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  version.instance_groups.[N].unit_configs.[N].liveness_health.period_seconds
    integer    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  version.instance_groups.[N].unit_configs.[N].liveness_health.failure_threshold
    integer    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  version.instance_groups.[N].unit_configs.[N].port
    integer    **参数解释：**
    端口。
    **取值范围：**
    [1,65535]。
  version.instance_groups.[N].unit_configs.[N].recovery
    string    **参数解释：**
    自动重建策略，开启后，由于部署配置变更或者故障等原因导致Pod重启时，平台将按策略自动执行重建。若不开启，平台将不会主动干预处理。
    **取值范围：**
    - Instance：部署副本重建，故障时重新拉起整个部署。
    - Role：单元重建，当部署单元内的Pod出现故障时，重启该单元内的所有Pod。
    - Pod：Pod重建，故障时重新拉起故障pod。
  version.instance_groups.[N].unit_configs.[N].npu_reset_enable
    boolean    **参数解释：**
    是否开启恢复策略。
    **取值范围：**
    - true：开启恢复策略。
    - false：不开启恢复策略。
  version.instance_groups.[N].unit_configs.[N].affinity.affinity_type
    string    **参数解释：**
    节点亲和类型。
    **取值范围：**
    - AFFINITY：亲和。
    - ANTI_AFFINITY：反亲和。
  version.instance_groups.[N].unit_configs.[N].affinity.required
    boolean    **参数解释：**
    是否设置强亲和。
    **取值范围：**
    - true：设置强亲和。
    - false：不设置强亲和。
  version.instance_groups.[N].unit_configs.[N].affinity.selection_mode
    string    **参数解释：**
    选择节点方式。
    **取值范围：**
    IP。
  version.instance_groups.[N].unit_configs.[N].affinity.targets.{*}
    string    **参数解释：**
    通过上述方式选择的列表，长度不能超过20。
  version.instance_groups.[N].unit_configs.[N].flavor_display_name
    string    **参数解释：**
    规格展示名。仅使用切分规格部署的服务返回有此字段。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].termination_grace.pre_stop_cmd
    string    **参数解释：** 停机命令在容器收到停止信号时触发，但必须在停机时间的宽限期内完成，否则容器会被强制停止。您可以通过该命令精细化操作，如关闭数据库连接、释放文件句柄、停止子进程等。
    **约束限制：**
    长度不超过255。
    **取值范围：**
    - 协议范围：http/https。
    - 端口范围：1-65535。
    - 地址范围：仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径，非斜杠（/）开头。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].termination_grace.termination_grace_period_seconds
    integer    **参数解释：**
    该参数表示 Pod 收到停止信号到强制停止的最大时间窗口，用于 Pod 执行清理操作（如关闭连接、释放资源、保存状态等）。
    **约束限制：**
    长度不超过255。
    **取值范围：**
    - 协议范围：http/https。
    - 端口范围：1-65535。
    - 地址范围：仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径，非斜杠（/）开头。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].security_config.user_id
    integer    **参数解释：**
    启动业务容器时设置的user_id，默认可为空。
    **取值范围：**
    [1, 60000]。
  version.instance_groups.[N].unit_configs.[N].security_config.group_id
    integer    **参数解释：**
    启动业务容器时设置的group_id，默认可为空。
    **取值范围：**
    [1, 60000]。
  version.instance_groups.[N].unit_configs.[N].pool_resource_flavor
    string    **参数解释：**
    节点池资源规格。
    **约束限制：**
    只能包含字母、数字、点、中划线和下划线。
    **取值范围：**
    长度不超过128字符。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].unit_configs.[N].group_policy.schedule_scope
    string    **参数解释：**
    调度范围。
    **取值范围：**
    HYPERNODE：超节点调度
    SLICE：柜级调度
  version.instance_groups.[N].weight
    integer    **参数解释：**
    权重百分比，分配到此模型的流量权重，仅当模型部署为在线服务时需要配置。
    **取值范围：**
    [0, 100]。
  version.instance_groups.[N].traffic_ratio
    string    **参数解释：**
    流量比例，单个部署实例预期接收用户的流量与总流量比值，是由流量权重配置和部署状态计算所得的值。
    **取值范围：**
    0.00%~100.00%。
  version.instance_groups.[N].secret_type
    string    **参数解释：**
    凭证类型相关配置，用户可以在此处选择使用的凭证类型（dew，agency）
    **约束限制：**
    不涉及。
    **取值范围：**
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
    - agency：临时委托凭证。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].secret_name
    string    **参数解释：**
    凭证名称，用户使用dew类型凭证时可以在此处选择使用的凭证。
    **约束限制：**
    不涉及。
  version.instance_groups.[N].priority
    integer    **参数解释：**
    服务优先级。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 3]。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].high_avail_switch
    boolean    **参数解释：**
    高可用开关，开启后不同实例的pod将尽量均匀分布到不同的节点上。（准备下线，请使用schedule_strategy字段）
    **取值范围：**
    - true: 高可用开启
    - false: 高可用关闭。
  version.instance_groups.[N].framework
    string    **参数解释：**
    算法框架。
    **取值范围：**
    - COMMON： 普通在线服务。
  version.instance_groups.[N].version
    string    **参数解释：**
    服务版本号，以数字及点号组成，形如1.0.1。
    **约束限制：**
    不涉及。
    **取值范围：**
    1.0.0 ~ 99.99.99，长度不超过8位。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].version_id
    string    **参数解释：**
    版本id，可通过查询version列表查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].status
    string    **参数解释：**
    服务当前状态。
    **取值范围：**
    - DEPLOYING：部署中。
    - FAILED：失败。
    - STOPPED：停止。
    - RUNNING：运行中。
    - DELETING：删除中。
    - STOPPING：停止中。
    - CONCERNING：告警。
    - DELETED: 已删除。
    - RESTARTING: 重启中。
    - UPGRADING：升级中。
    - ERROR：异常。
    - INTERRUPTING：中断中。
  version.instance_groups.[N].running_count
    integer    **参数解释：**
    部署场景下，服务运行实例数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 128]。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].deploy_type
    string    **参数解释：**
    部署类型。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
  version.instance_groups.[N].mirror_traffic_enable
    boolean    **参数解释：**
    是否开启镜像流量。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].mirror_traffic_weight
    string    **参数解释：**
    镜像流量权重。
    **取值范围：**
    50。
  version.instance_groups.[N].version_count
    integer    **参数解释：**
    服务版本数量。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].workload_type
    string    **参数解释：**
    工作负载类型。
    **取值范围：**
    不涉及。
  version.instance_groups.[N].update_at
    integer    **参数解释：**
    更新时间，根据更新时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字。
  version.instance_groups.[N].lts_state
    string    **参数解释：**
    部署对接lts状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
  version.instance_groups.[N].infer_name
    string    **参数解释：**
    部署ID。
  version.instance_groups.[N].model.source
    string    **参数解释：**
    代码来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    如下参数不区分大小写
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    - [TRAIN：训练作业。](tag:hws)
    - LOCAL：挂载宿主机本地存储目录。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.source_id
    string    **参数解释：**
    来源ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.mount_path
    string    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线、反斜杠、下划线、点号、字母、数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.host_cache
    boolean    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  version.instance_groups.[N].model.efs_sub_path
    string    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.read_only
    boolean    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.os_warm_up
    boolean    **参数解释：**
    OS预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.source_name
    string    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].model.asset_id
    string    **参数解释：**
    预置资产id。
    **约束限制：**
    使用预置资产时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.deploy_timeout_minutes
    integer    **参数解释：**
    部署超时时间
  version.instance_groups.[N].advanced_config.upgrade_config.type
    string    **参数解释：**
    升级类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ROLLING：滚动升级，默认值。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.upgrade_config.rolling_update.max_surge
    string    **参数解释：**
    滚动更新时最多可以启动多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  version.instance_groups.[N].advanced_config.upgrade_config.rolling_update.max_unavailable
    string    **参数解释：**
    滚动更新时最多可以删除多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  version.instance_groups.[N].advanced_config.service_secret.secret_enable
    boolean    **参数解释：**
    是否启用密钥。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用密钥。
    - false：不启用密钥。
    **默认取值：**
    false。
  version.instance_groups.[N].advanced_config.service_secret.secret_type
    string    **参数解释：**
    密钥类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - custom：自定义密钥。
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.service_secret.secret_volumes.[N].secret_name
    string    **参数解释：**
    密钥名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.service_secret.secret_volumes.[N].secret_key
    string    **参数解释：**
    密钥key。
    **约束限制：**
    匹配一个长度在1到63之间的字符串，只能包含字母、数字、点、下划线和连字符，并且不能以两个连续的点（..）开头。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.service_secret.secret_volumes.[N].secret_value
    string    **参数解释：**
    密钥值。
    **约束限制：**
    长度在1~32768，Base64编码后的密钥值。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.service_secret.secret_volumes.[N].mount_path
    string    **参数解释：**
    挂载路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.service_secret.group_enable
    boolean    **参数解释：**
    是否启用镜像的用户组。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用镜像的用户组。
    - false：不启用镜像的用户组。
    **默认取值：**
    false。
  version.instance_groups.[N].advanced_config.service_secret.group_id
    integer    **参数解释：**
    镜像的用户组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    1000~4294967294。
    **默认取值：**
    不涉及。
  version.instance_groups.[N].advanced_config.dynamic_routing_enable
    boolean    **参数解释：**
    智能路由开关
  version.instance_groups.[N].advanced_config.strategy
    string    **参数解释：**
    智能路由策略
  version.instance_groups.[N].advanced_config.ems_enable
    boolean    **参数解释：**
    EMS加速开关
  version.instance_groups.[N].advanced_config.metric_api_scheme
    string    **参数解释：**
    智能路由指标采集scheme
  version.instance_groups.[N].advanced_config.metric_api_port
    string    **参数解释：**
    智能路由指标采集端口
  version.instance_groups.[N].advanced_config.metric_api_path
    string    **参数解释：**
    智能路由指标采集地址
  version.instance_groups.[N].advanced_config.custom_metrics_path
    string    **参数解释：**
    自定义监控采集指标地址
  version.instance_groups.[N].advanced_config.mooncake_enable
    boolean    **参数解释：**
    Mooncake缓存开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：开启Mooncake缓存开关。
    - false：关闭Mooncake缓存开关。
    **默认取值：**
    false
  version.instance_groups.[N].advanced_config.port
    integer    **参数解释：**
    容器端口
  version.instance_groups.[N].advanced_config.protocol
    string    **参数解释：**
    容器请求协议。当选择WSS与WS时，服务接口会升级为WebSocket。开启WebSocket时，不支持同时设置“服务流量限制”。
    **取值范围：**
    - HTTP：HTTP协议。
    - HTTPS：HTTPS协议。
    - WSS：WebSocket Secure协议。
    - WS：WebSocket协议。
    - TCP：传输控制协议。
    - NA：不使用任何协议。
  version.instance_groups.[N].description
    string    **参数解释：**
    部署描述。
  version.instance_groups.[N].create_at
    string    参数解释：
    创建时间，根据创建时的当前时间自动生成。
    取值范围：
    毫秒级时间戳，13位数字，如1609459200000。
  version.instance_groups.[N].schedule_strategy
    string    **参数解释：**
    调度策略。
    **取值范围：**
    - HIGH_AVAILABILITY：高可用调度
    - HIGH_UTILIZATION：紧凑调度
    - HIGH_PERFORMANCE：高性能调度
  version.lts_strategy
    string    **参数解释：**
    日志策略。
    **取值范围：**
    - POOL：使用资源池日志插件配置的日志流。
    - AUTO_CREATE：自动创建日志流。
    - DEFAULT: 由系统决定日志策略
  version.lts_status
    string    **参数解释：**
    服务容器标准输出对接lts开关状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
  version.lts_event_status
    string    **参数解释：**
    服务对接lts k8s事件开关状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
  version.lts_file_status
    string    **参数解释：**
    服务容器日志文件对接lts开关状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
  version.log_configs.[N].type
    string    **参数解释：**
    日志输出类型。
    **取值范围：**
    - STDOUT：日志输出到控制台或终端。
    - EVENT：k8s事件。
    - FILE：容器日志文件
  version.log_configs.[N].status
    string    **参数解释：**
    日志服务状态。
    **取值范围：**
    - ON：开启。
    - OFF：关闭。
    - FAILED：开启失败。
  version.log_configs.[N].log_group_id
    string    **参数解释：**
    日志组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.log_configs.[N].log_stream_id
    string    **参数解释：**
    日志流id。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.log_configs.[N].deployment_id
    string    **参数解释：**
    日志流对应的部署ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.log_configs.[N].failure_reason
    string    **参数解释：**
    失败原因，部署开启LTS对接失败的原因。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  version.deploy_timeout_minutes
    integer    **参数解释：**
    部署超时时间。
    **取值范围：**
    不涉及。
  predict_url.[N].type
    string    **参数解释：**
    访问方式。
    **取值范围：**
    - CONSOLE：通过控制台界面访问。
    - PUBLIC：通过公网访问。
    - INTERNAL：通过内网访问。
  predict_url.[N].urls.[N]
    array<string>    **参数解释：**
    推理请求的访问地址，仅当type为REAL_TIME时，且服务部署完成后才会确保该字段有值。
  dispatcher_group_id
    string    **参数解释：**
    服务绑定的dispatcher组ID，创建服务接口无返回，详情接口中返回。
    **取值范围：**
    不涉及。
  tags.[N].key
    string    **参数解释：**
    标签键字段。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度为1~128，标签的键可以包含任意语种字母、数字、空格，以及_ . : = + - @特殊字符，但首尾不能含有空格，不能以_sys_开头。
    **默认取值：**
    不涉及。
  tags.[N].value
    string    **参数解释：**
    标签值字段。
    **取值范围：**
    长度为255，包括字母、数字、下划线、点、斜杠、等号、加号、减号和@符号。
  deploy_timeout_minutes
    integer    **参数解释：**
    部署超时时间。
  schedule.[N].due_time
    integer    **参数解释：**
    触发时间，UTC毫秒，13位时间戳。
    **取值范围：**
    不涉及。
  schedule.[N].duration
    integer    **参数解释：**
    对应的时间单位的数值。
    **取值范围：**
    不涉及。
  schedule.[N].time_unit
    string    **参数解释：**
    调度时间单位。
    **取值范围：**
    - MINUTES：分钟。
    - HOURS：小时。
    - DAYS：天。
  schedule.[N].type
    string    **参数解释：**
    调度类型，当前仅支持取值为STOP。
    **取值范围：**
    - STOP：停止。
  schedule.[N].processed
    boolean    **参数解释：**
    表示是否处理完成。
    **取值范围：**
    - true：该定时任务已经执行过。
    - false：该定时任务尚未执行。
  create_at
    string    **参数解释：**
    创建时间，根据创建时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字，如1609459200000。
  update_at
    string    **参数解释：**
    更新时间，根据更新时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字，如1609459200000。
  task_type
    string    **参数解释：**
    模型类型。
    **取值范围：**
    - TEXT_GENERATION：文本生成
    - IMAGE_UNDERSTANDING：图像理解
    - VIDEO_GENERATION：视频生成
    - IMAGE_GENERATION：图像生成
    - RERANK：重排序
    - VECTOR_MODEL：向量模型
    - EMBEDDING：Embedding嵌入
  provider
    string    **参数解释：**
    服务提供者的账号id（创建服务时通过X-Auth-Token-Provider请求头解析iam token而来），该值不为空时，该服务的所有更新操作需要在请求头中添加X-Auth-Token-Provider，取值为该账号id的domain级或project级token。
  frozen_infos.[N].scene
    string    **参数解释：**冻结场景。可选值如下：
    - ARREAR：欠费冻结
    - POLICE：公安冻结
    - ILLEGAL：违规冻结
  frozen_infos.[N].effect
    integer    **参数解释：**冻结后的影响。可选值如下：
    - 1：冻结后可释放
    - 2：冻结后不可释放
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "deploy_type": "SINGLE",
  "id": "123e4567-e89b-12d3-a456-426655440000",
  "name": "service-example",
  "schedule": [
    {
      "due_time": 0,
      "duration": 1,
      "processed": false,
      "time_unit": "HOURS",
      "type": "STOP"
    }
  ],
  "tags": [],
  "type": "REAL_TIME",
  "version": {
    "deploy_timeout_minutes": 60,
    "description": "infer-description",
    "id": "081cd8c0-af1b-4300-b077-a1b87d2d2fa8",
    "instance_groups": [
      {
        "count": 1,
        "framework": "COMMON",
        "id": "8a927efb-43f6-4a0b-8222-a1b87d2d2fa8",
        "name": "instance-example",
        "pool_id": "pool-xinfer-1216-dev-04f258c84780d5a52f3bc00dc15aa5e7",
        "priority": 1,
        "unit_configs": [
          {
            "codes": [],
            "count": 1,
            "custom_spec": {
              "cpu": 0.1,
              "memory": 50
            },
            "envs": {
              "a": "1",
              "additionalProp1": "string",
              "additionalProp2": "string"
            },
            "id": "8a0e4ab7970bc24d01970bcd7f460003",
            "image": {
              "category": "CPU",
              "id": "bc84b0e49e910cd7918b1dfaeaa478f9c7e5242c6733525ca88304f026fa24e4",
              "source": "SWR",
              "swr_path": "swr.cn-north-7.myhuaweicloud.com/example/helloworld-example:0.0.1"
            },
            "npu_reset_enable": false,
            "port": 65535,
            "role": "COMMON"
          }
        ],
        "weight": 100
      }
    ],
    "log_configs": [],
    "runtime_config": {
      "service_invoke": {
        "auth_type": "API_KEY",
        "dynamic_routing_enable": false,
        "ems_enable": false,
        "internet_access_enable": true,
        "intranet_approval_enable": true,
        "port": 9876,
        "protocol": "HTTPS"
      },
      "service_limit": {
        "ip_black_list": [],
        "ip_white_list": [],
        "rate_limit": {
          "num": 2000,
          "unit": "SECONDS"
        },
        "request_size_limit": 50,
        "request_timeout": 600
      },
      "service_secret": {
        "group_enable": false,
        "secret_enable": false,
        "secret_volumes": []
      },
      "smart_routing_enable": false
    },
    "upgrade_config": {
      "rolling_update": {
        "max_surge": "20%",
        "max_unavailable": "20%"
      },
      "type": "ROLLING"
    },
    "version": "0.0.0"
  },
  "workspace_id": "0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
