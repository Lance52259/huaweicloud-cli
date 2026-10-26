# ShowInferDeploymentVersion

此接口用于获取指定服务部署版本的详细信息，适用于需要查看特定版本的详细配置和状态的场景，例如确认版本的功能、性能参数或发布历史。请求需包含有效的服务ID、部署ID及版本号。用户必须具有对目标服务部署的查看权限。请求成功后，返回该版本的详细信息，包括版本号、发布时间、配置参数和状态。若服务ID、部署ID无效、版本号不存在或用户无权限，则返回400 Bad Request或403 Forbidden；若服务部署无该版本信息，则返回404 Not Found。

- 云服务：ModelArts（ModelArts）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/services/{{service_id}}/deployments/{{deployment_id}}/versions/{{version}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --deployment_id
    required    string    path    部署id
  --service_id
    required    string    path    **参数解释：**
    服务ID，在创建服务时即可在返回体中获取，也可通过查询服务列表接口获取当前用户拥有的服务，其中service_id字段即为服务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --version
    required    string    path    版本
```

## 请求示例

```bash
hcloud ModelArts ShowInferDeploymentVersion --cli-profile=profileName --project_id=value --deployment_id=value --service_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    参数解释：
    部署ID，在[添加部署](CreateInferDeployment.xml)时即可在返回体中获取，也可通过[查询服务部署列表](ListInferDeployments.xml)获取当前用户拥有的部署，其中deployment_id字段即为部署ID。
    约束限制：
    不涉及。
    取值范围：
    部署ID。
    默认取值：
    不涉及。
  name
    string    **参数解释：**
    服务部署名字
  deployment_name
    string    参数解释：
    服务部署名字。
  infer_name
    string    参数解释：
    部署id（废弃字段）。
    取值范围：
    不涉及。
  description
    string    参数解释：
    描述
    取值范围：
    不涉及。
  pool_id
    string    **参数解释：**
    专属资源池ID。
    **取值范围：**
    不涉及。
  framework
    string    **参数解释：**
    算法框架。
    **取值范围：**
    - COMMON： 普通在线服务。
  version
    string    **参数解释：**
    当前部署版本信息。
  version_id
    string    **参数解释：**
    版本id，可通过查询version列表查询。
    **取值范围：**
    不涉及。
  version_count
    integer    **参数解释：**
    服务版本数量。
    **取值范围：**
    不涉及。
  count
    integer    **参数解释：**
    服务部署实例数。
  weight
    integer    **参数解释：**
    权重百分比，分配到此模型的流量权重，仅当模型部署为在线服务时需要配置。
    **约束限制：**
    不涉及。
    **取值范围：**
    [0, 100]。
    **默认取值：**
    不涉及。
  priority
    integer    **参数解释：**
    服务优先级。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 3]。
    **默认取值：**
    不涉及。
  secret_type
    string    **参数解释：**
    凭证类型相关配置，用户可以在此处选择使用的凭证类型（dew，agency）
    **约束限制：**
    不涉及。
    **取值范围：**
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
    - agency：临时委托凭证。
    **默认取值：**
    不涉及。
  secret_name
    string    **参数解释：**
    凭证名称，用户使用dew类型凭证时可以在此处选择使用的凭证。
    **取值范围：**
    1-64个字符，只能包含字母、数字、连字符和下划线。
  status
    string    **参数解释：**
    服务部署状态
  deploy_type
    string    **参数解释：**
    部署类型。
    **取值范围：**
    - SINGLE：单机单卡。
    - MULTI：多机多卡。
  workload_type
    string    **参数解释：**
    工作负载类型。
    **取值范围：**
    - LWS
    - DEPLOYMENT
    **默认取值：**
    DEPLOYMENT
  high_avail_switch
    boolean    **参数解释：**
    高可用开关，开启后不同实例的pod将尽量均匀分布到不同的节点上。
    **约束限制：**
    不涉及
    **取值范围：**
    - true: 高可用开启。
    - false: 高可用关闭。
  system_log_dump_enable
    boolean    **参数解释：**
    系统日志转储开关。
    **约束限制：**
    只有NPU资源池有，且逻辑池是没有的
    **取值范围：**
    不涉及
    **默认取值：**
    false
  schedule_strategy
    string    **参数解释：**
    调度策略。
    **取值范围：**
    不涉及。
  unit_configs.[N].id
    string    **参数解释：**
    实例单元ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].name
    string    **参数解释：**
    实例单元角色名称。
    **约束限制：**
    最大长度为16字符，且需满足正则：^\[a-z0-9]([-a-z0-9]*[a-z0-9])?$
    **默认取值：**
    不涉及。
  unit_configs.[N].role
    string    **参数解释：**
    实例单元角色。
    **约束限制：**
    不涉及。
    **取值范围：**
    - COMMON：表示其他角色。
    **默认取值：**
    不涉及。
  unit_configs.[N].custom_spec.gpu
    number    **参数解释：**
    GPU个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    支持配置小数，输入值不能小于0（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  unit_configs.[N].custom_spec.memory
    integer    **参数解释：**
    内存，单位为MB。
    **约束限制：**
    不涉及。
    **取值范围：**
    仅支持整数。
    **默认取值：**
    不涉及。
  unit_configs.[N].custom_spec.cpu
    number    **参数解释：**
    CPU核数。
    **约束限制：**
    不涉及。
    **取值范围：**
    支持配置小数，输入值不能小于0.01（最多支持2位小数，小数点后第3位做四舍五入处理）。
    **默认取值：**
    不涉及。
  unit_configs.[N].custom_spec.ascend
    integer    **参数解释：**
    Ascend芯片个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].custom_spec.arch
    string    **参数解释：**
    架构类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    枚举值：x86 | arm64。
    **默认取值：**
    不涉及。
  unit_configs.[N].flavor
    string    **参数解释：**
    资源规格，根据所提供版本选择适合业务的规格。当specification为custom为自定义规格。由custom_spec指定部署的规格配置。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].flavor_display_name
    string    **参数解释：**
    资源规格的显示名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].image.id
    string    **参数解释：**
    镜像ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].image.source
    string    **参数解释：**
    镜像类别，标识镜像来源。
    **约束限制：**
    不涉及。
    **取值范围：**
    - SWR：软件仓库服务。
    - [IMAGE：[通用镜像]。](tag:hws,hws_hk)
    **默认取值：**
    不涉及。
  unit_configs.[N].image.swr_path
    string    **参数解释：**
    镜像地址，source不同取值时，地址为不同值。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].image.category
    string    **参数解释：**
    镜像支持的规格。
    **约束限制：**
    不涉及。
    **取值范围：**
    - GPU：图形处理器。
    - CPU：中央处理器。
    - ASCEND：昇腾芯片。
    **默认取值：**
    CPU。
  unit_configs.[N].models.[N].source
    string    **参数解释：**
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
  unit_configs.[N].models.[N].address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].models.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线、反斜杠、下划线、点号、字母、数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  unit_configs.[N].models.[N].host_cache
    boolean    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  unit_configs.[N].models.[N].efs_sub_path
    string    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].models.[N].read_only
    boolean    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  unit_configs.[N].models.[N].os_warm_up
    boolean    **参数解释：**
    OS预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  unit_configs.[N].models.[N].source_name
    string    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  unit_configs.[N].models.[N].asset_id
    string    **参数解释：**
    预置资产id。
    **约束限制：**
    使用预置资产时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  unit_configs.[N].codes.[N].source
    string    **参数解释：**
    代码来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    - OBS：对象存储服务。
    - OBSFS：OBS的文件系统接口。
    - EFS：弹性文件服务。
    **默认取值：**
    不涉及。
  unit_configs.[N].codes.[N].address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].codes.[N].source_id
    string    **参数解释：**
    代码来源ID，与address二选一，当且仅当source为EFS时，可以传入sfs turbo的ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].codes.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  unit_configs.[N].codes.[N].efs_sub_path
    string    **参数解释：**
    EFS子路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].codes.[N].read_only
    boolean    **参数解释：**
    挂载权限设置, 是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  unit_configs.[N].files.[N].source
    string    **参数解释：**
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
  unit_configs.[N].files.[N].address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].files.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  unit_configs.[N].files.[N].host_cache
    boolean    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  unit_configs.[N].files.[N].efs_sub_path
    string    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].files.[N].read_only
    boolean    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  unit_configs.[N].files.[N].os_warm_up
    boolean    **参数解释：**
    OS预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  unit_configs.[N].files.[N].source_name
    string    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  unit_configs.[N].dumps.[N].source
    string    **参数解释：**
    转储挂载目录来源类别。
    **约束限制：**
    不涉及。
    **取值范围：**
    - [OBS：对象存储服务。](tag:hws,hws_hk)
    - OBSFS：OBS的文件系统接口。
    **默认取值：**
    不涉及。
  unit_configs.[N].dumps.[N].address
    string    **参数解释：**
    转储挂载目录来源地址，支持https或obs协议的obs地址。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].dumps.[N].mount_path
    string    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].count
    integer    **参数解释：**
    配置实例个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].cpu_affinity
    boolean    **参数解释：**
    表示是否启用绑核加速。
    **取值范围：**
    - true：启用绑核加速。
    - false：不启用绑核加速。
  unit_configs.[N].cmd
    string    **参数解释：**
    启动命令。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].termination_grace.pre_stop_cmd
    string    **参数解释：** 停机命令在容器收到停止信号时触发，但必须在停机时间的宽限期内完成，否则容器会被强制停止。您可以通过该命令精细化操作，如关闭数据库连接、释放文件句柄、停止子进程等。
    **约束限制：**
    长度不超过255。
    **取值范围：**
    - 协议范围：http/https。
    - 端口范围：1-65535。
    - 地址范围：仅包含字母、数字、点号（.）、中划线（-)、下划线（_）、斜杠（/）的路径，非斜杠（/）开头。
    **默认取值：**
    不涉及。
  unit_configs.[N].termination_grace.termination_grace_period_seconds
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
  unit_configs.[N].envs.{*}
    string    **参数解释：**
    环境变量。
    **约束限制：**
    变量键长度不大于64，由字母、数字、下划线、中划线、点组成，不能以数字开头。值的输入内容不能存在HTML标签，包括<^>。
  unit_configs.[N].readiness_health.check_method
    string    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    创建的时候，check_method不传值，默认：HTTP。
    更新的时候，check_method不传值，会报错。
  unit_configs.[N].readiness_health.cmd
    string    **参数解释：**
    当健康检查方式为EXEC时必填，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].readiness_health.url
    string    **参数解释：**
    当健康检查方式为HTTP 时必填，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].readiness_health.protocol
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
  unit_configs.[N].readiness_health.initial_delay_seconds
    integer    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  unit_configs.[N].readiness_health.timeout_seconds
    integer    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  unit_configs.[N].readiness_health.period_seconds
    integer    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  unit_configs.[N].readiness_health.failure_threshold
    integer    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  unit_configs.[N].startup_health.check_method
    string    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    创建的时候，check_method不传值，默认：HTTP。
    更新的时候，check_method不传值，会报错。
  unit_configs.[N].startup_health.cmd
    string    **参数解释：**
    当健康检查方式为EXEC时必填，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].startup_health.url
    string    **参数解释：**
    当健康检查方式为HTTP 时必填，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].startup_health.protocol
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
  unit_configs.[N].startup_health.initial_delay_seconds
    integer    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  unit_configs.[N].startup_health.timeout_seconds
    integer    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  unit_configs.[N].startup_health.period_seconds
    integer    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  unit_configs.[N].startup_health.failure_threshold
    integer    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  unit_configs.[N].liveness_health.check_method
    string    **参数解释：**
    健康检查方式：HTTP 或者 EXEC（命令行）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - HTTP：超文本传输协议。
    - EXEC：命令行。
    **默认取值：**
    创建的时候，check_method不传值，默认：HTTP。
    更新的时候，check_method不传值，会报错。
  unit_configs.[N].liveness_health.cmd
    string    **参数解释：**
    当健康检查方式为EXEC时必填，配置的命令行。
    **约束限制：**
    字符长度限制[0, 1024]，不能包含字符：#~^$|%&*<>()'"[]{}
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].liveness_health.url
    string    **参数解释：**
    当健康检查方式为HTTP 时必填，配置的请求地址。
    **约束限制：**
    字符长度限制[0, 1024]，首字符为/，后续字符可以是：字母 数字 中划线 下划线 / :
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  unit_configs.[N].liveness_health.protocol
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
  unit_configs.[N].liveness_health.initial_delay_seconds
    integer    **参数解释：**
    执行首次探测时，应该等待的时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    默认值为30。
  unit_configs.[N].liveness_health.timeout_seconds
    integer    **参数解释：**
    执行探测的超时时间，默认30秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为30秒。
  unit_configs.[N].liveness_health.period_seconds
    integer    **参数解释：**
    执行健康检查的周期时间，执行探测的频率。默认是10秒，最小1秒。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1秒。
    **默认取值：**
    默认值为10秒。
  unit_configs.[N].liveness_health.failure_threshold
    integer    **参数解释：**
    探测成功后，至少连续探测失败多少次才被认定为失败。默认是3。最小值是1。
    **约束限制：**
    不涉及。
    **取值范围：**
    最小值为1。
    **默认取值：**
    默认值为3。
  unit_configs.[N].port
    integer    **参数解释：**
    端口。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1,65535]。
    **默认取值：**
    不涉及。
  unit_configs.[N].recovery
    string    **参数解释：**
    自动重建策略，开启后，由于部署配置变更或者故障等原因导致Pod重启时，平台将按策略自动执行重建。若不开启，平台将不会主动干预处理。
    **约束限制：**
    不涉及。
    **取值范围：**
    - Instance：部署副本重建，故障时重新拉起整个部署。
    - Role：单元重建，当部署单元内的Pod出现故障时，重启该单元内的所有Pod。
    - Pod：Pod重建，故障时重新拉起故障pod。
    **默认取值：**
    不涉及。
  unit_configs.[N].npu_reset_enable
    boolean    **参数解释：**
    是否开启恢复策略。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：开启恢复策略。
    - false：不开启恢复策略。
    **默认取值：**
    不涉及。
  unit_configs.[N].group_count
    integer    **参数解释：**
    单元副本数，当部署类型deploy_type为SINGLE或工作负载类型workload_type为DEPLOYMENT时，该参数无效。
    **约束限制：**
    不涉及。
    **取值范围：**
    [1, 100] 或者为空。
    **默认取值：**
    默认值为1。
  unit_configs.[N].affinity.affinity_type
    string    **参数解释：**
    节点亲和类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - AFFINITY：亲和。
    - ANTI_AFFINITY：反亲和。
    **默认取值：**
    不涉及。
  unit_configs.[N].affinity.required
    boolean    **参数解释：**
    是否设置强亲和。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：设置强亲和。
    - false：不设置强亲和。
    **默认取值：**
    不涉及。
  unit_configs.[N].affinity.selection_mode
    string    **参数解释：**
    选择节点方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    IP
    **默认取值：**
    不涉及。
  unit_configs.[N].affinity.targets.{*}
    string    **参数解释：**
    通过上述方式选择的列表，长度不能超过20。
    **约束限制：**
    不涉及。
  unit_configs.[N].security_config.user_id
    integer    **参数解释：**
    启动业务容器时设置的user_id，默认可为空。
    **取值范围：**
    [1, 60000]。
  unit_configs.[N].security_config.group_id
    integer    **参数解释：**
    启动业务容器时设置的group_id，默认可为空。
    **取值范围：**
    [1, 60000]。
  unit_configs.[N].pool_resource_flavor
    string    **参数解释：**
    节点池资源规格。
    **约束限制：**
    只能包含字母、数字、点、中划线和下划线。
    **取值范围：**
    长度不超过128字符。
    **默认取值：**
    不涉及。
  unit_configs.[N].group_policy.schedule_scope
    string    **参数解释：**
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
  model.source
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
  model.address
    string    **参数解释：**
    代码来源地址，格式遵循不同存储系统。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  model.mount_path
    string    **参数解释：**
    挂载到容器内的路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  model.host_cache
    boolean    **参数解释：**
    是否支持模型本地缓存，默认是不支持。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：支持。
    - false：不支持。
    **默认取值：**
    false。
  model.efs_sub_path
    string    **参数解释：**
    当存储类别为EFS时，支持配置子目录。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  model.read_only
    boolean    **参数解释：**
    挂载权限设置，是否只读。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：只读。
    - false：非只读。
    **默认取值：**
    不涉及。
  model.os_warm_up
    boolean    **参数解释：**
    os预热。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：预热。
    - false：不预热。
    **默认取值：**
    不涉及。
  model.source_name
    string    **参数解释：**
    预热名称。
    **约束限制：**
    os_warm_up为true时必填。
    **取值范围：**
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
    **默认取值：**
    不涉及。
  model.asset_id
    string    参数解释：
    预置资产id。
    取值范围：
    支持1-64位字符，可包含字母、中文、数字、中划线、下划线。
  advanced_config.deploy_timeout_minutes
    integer    **参数解释：**
    部署超时时间
  advanced_config.upgrade_config.type
    string    **参数解释：**
    升级类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ROLLING：滚动升级，默认值。
    **默认取值：**
    不涉及。
  advanced_config.upgrade_config.rolling_update.max_surge
    string    **参数解释：**
    滚动更新时最多可以启动多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  advanced_config.upgrade_config.rolling_update.max_unavailable
    string    **参数解释：**
    滚动更新时最多可以删除多少个Pod。
    **约束限制：**
    百分数类型字符串。
    **取值范围：**
    1%-100%。
    **默认取值：**
    1%。
  advanced_config.service_secret.secret_enable
    boolean    **参数解释：**
    是否启用密钥。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用密钥。
    - false：不启用密钥。
    **默认取值：**
    false。
  advanced_config.service_secret.secret_type
    string    **参数解释：**
    密钥类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - custom：自定义密钥。
    - [dew：DEW密钥。](tag:hws,hws_hk,fcs)
    **默认取值：**
    不涉及。
  advanced_config.service_secret.secret_volumes.[N].secret_name
    string    **参数解释：**
    密钥名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  advanced_config.service_secret.secret_volumes.[N].secret_key
    string    **参数解释：**
    密钥key。
    **约束限制：**
    匹配一个长度在1到63之间的字符串，只能包含字母、数字、点、下划线和连字符，并且不能以两个连续的点（..）开头。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  advanced_config.service_secret.secret_volumes.[N].secret_value
    string    **参数解释：**
    密钥值。
    **约束限制：**
    长度在1~32768，Base64编码后的密钥值。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  advanced_config.service_secret.secret_volumes.[N].mount_path
    string    **参数解释：**
    挂载路径。
    **约束限制：**
    不涉及。
    **取值范围：**
    以(/)开头和结尾，可包含字母、数字、中划线、下划线，整个挂载路径长度不能超过255位。
    **默认取值：**
    不涉及。
  advanced_config.service_secret.group_enable
    boolean    **参数解释：**
    是否启用镜像的用户组。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：启用镜像的用户组。
    - false：不启用镜像的用户组。
    **默认取值：**
    false。
  advanced_config.service_secret.group_id
    integer    **参数解释：**
    镜像的用户组ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    1000~4294967294。
    **默认取值：**
    不涉及。
  advanced_config.dynamic_routing_enable
    boolean    **参数解释：**
    智能路由开关
  advanced_config.strategy
    string    **参数解释：**
    智能路由策略
  advanced_config.ems_enable
    boolean    **参数解释：**
    EMS加速开关
  advanced_config.metric_api_scheme
    string    **参数解释：**
    智能路由指标采集scheme
  advanced_config.metric_api_port
    string    **参数解释：**
    智能路由指标采集端口
  advanced_config.metric_api_path
    string    **参数解释：**
    智能路由指标采集地址
  advanced_config.custom_metrics_path
    string    **参数解释：**
    自定义监控采集指标地址
  advanced_config.mooncake_enable
    boolean    **参数解释：**
    Mooncake缓存开关。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：开启Mooncake缓存开关。
    - false：关闭Mooncake缓存开关。
    **默认取值：**
    false
  advanced_config.port
    integer    **参数解释：**
    容器端口
  advanced_config.protocol
    string    **参数解释：**
    容器请求协议。当选择WSS与WS时，服务接口会升级为WebSocket。开启WebSocket时，不支持同时设置“服务流量限制”。
    **取值范围：**
    - HTTP：HTTP协议。
    - HTTPS：HTTPS协议。
    - WSS：WebSocket Secure协议。
    - WS：WebSocket协议。
    - TCP：传输控制协议。
    - NA：不使用任何协议。
  mirror_traffic_enable
    boolean    **参数解释：**
    是否开启镜像流量。
    **取值范围：**
    不涉及。
  mirror_traffic_weight
    integer    **参数解释：**
    镜像流量权重。
    **取值范围：**
    不涉及。
  user_name
    string    **参数解释：**
    用户名。
    **取值范围：**
    不涉及。
  agency_name
    string    **参数解释：**
    委托名称。
    **取值范围：**
    不涉及。
  last_used_time
    string    **参数解释：**
    最后使用时间。
    **取值范围：**
    不涉及。
  deployment_task_limit.max_concurrent_task
    integer    **参数解释：**
    最大并发任务数
    **约束限制：**
    不填保留原有值。
    **取值范围：**
    [1, 100]。
    **默认取值：**
    不涉及
  frozen_infos.[N].scene
    string    **参数解释：**冻结场景。可选值如下：
    - ARREAR：欠费冻结
    - POLICE：公安冻结
    - ILLEGAL：违规冻结
  frozen_infos.[N].effect
    integer    **参数解释：**冻结后的影响。可选值如下：
    - 1：冻结后可释放
    - 2：冻结后不可释放
  create_at
    string    **参数解释：**
    创建时间，根据创建时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字
  update_at
    string    **参数解释：**
    更新时间，根据更新时的当前时间自动生成。
    **取值范围：**
    毫秒级时间戳，13位数字。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"advanced_config\": {\n    \"deploy_timeout_minutes\": 60,\n    \"dynamic_routing_enable\": false,\n    \"ems_enable\": false,\n    \"port\": 9876,\n    \"protocol\": \"HTTPS\",\n    \"service_secret\": {\n      \"group_enable\": false,\n      \"secret_enable\": false\n    },\n    \"upgrade_config\": {\n      \"rolling_update\": {\n        \"max_surge\": \"25%\",\n        \"max_unavailable\": \"25%\"\n      },\n      \"type\": \"ROLLING\"\n    }\n  },\n  \"count\": 1,\n  \"create_at\": \"2025-12-01 16:37:24\",\n  \"description\": \"\",\n  \"framework\": \"COMMON\",\n  \"high_avail_switch\": true,\n  \"id\": \"a07f5c03-547c-40cc-814b-312284779ebf\",\n  \"infer_name\": \"a07f5c03-547c-40cc-814b-312284779ebf\",\n  \"name\": \"deploy-f066\",\n  \"pool_id\": \"pool-id***example\",\n  \"priority\": 1,\n  \"secret_type\": \"dew\",\n  \"status\": \"UPGRADING\",\n  \"system_log_dump_enable\": false,\n  \"unit_configs\": [\n    {\n      \"cmd\": \"\",\n      \"codes\": [],\n      \"count\": 1,\n      \"custom_spec\": {\n        \"cpu\": 0.1,\n        \"memory\": 40\n      },\n      \"id\": \"2c9080da9ad9e11e019ada05d2cb0068\",\n      \"image\": {\n        \"category\": \"CPU\",\n        \"id\": \"a8e0bca47a25356abe87f426b8ef890db205163ff126475c7eb011d2e5643198\",\n        \"source\": \"SWR\",\n        \"swr_path\": \"swr.cn-north-7.myhuaweicloud.com/example/helloworld-example:0.0.1\"\n      },\n      \"models\": [],\n      \"npu_reset_enable\": false,\n      \"recovery\": \"Instance\",\n      \"role\": \"COMMON\"\n    }\n  ],\n  \"update_at\": \"2025-12-01 16:37:24\",\n  \"version\": \"1.0.1\",\n  \"version_count\": 2,\n  \"weight\": 100\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
