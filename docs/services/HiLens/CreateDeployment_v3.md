# CreateDeployment

创建应用部署。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/ai-mgr/deployments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Expired-Time
    optional    integer    header    离线场景超期时间，单位分钟，范围在1-86400
  --provider
    optional    string    query    平台提供者，分别为hilens及ief。当为hilens时，请求部署在hilens平台的相关数据
  --deployment.replicas
    required    integer    body    应用部署副本数，小于100。
  --deployment.template.apps.[N].app_url
    required    string    body    app应用的地址，可以是镜像地址或者OBS地址
  --deployment.template.apps.[N].name
    required    string    body    应用名字，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾。该名称同时对应技能名称，当不传订单id的时候，默认通过该名称和版本号version字段，选择指定技能版本，进行部署，并选择可用的订单（默认订单优先）扣除份额。
  --deployment.template.configs.host_network
    required    boolean    body    应用实例是否启用主机网络，不启用则使用端口映射,默认值false
  --deployment.template.configs.restart_policy
    required    string    body    应用实例重启策略,可选值Always、OnFailure、Never
  --name
    required    string    body    应用部署名称，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾
  --source
    required    string    body    应用部署来源: HiLens市场(hlm) or aigallery(aig) or 自定义(userdefined)
  --cluster_id
    optional    string    body    应用部署到指定集群，与node_ids二选一
  --deployment.template.affinity.node_affinity.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.node_affinity.[N].operator
    optional    string    body    操作符，取值如下：
    In：标签值需要在values的列表中
    NotIn：标签的值不在某个列表中
    Exists：某个标签存在
    DoesNotExist：某个标签不存在
    Gt：标签的值大于某个值（字符串比较）
     Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.node_affinity.[N].values.[N]
    optional    array<string>    body    一组标签值。 如果运算符为In或NotIn，则值数组必须非空。 如果运算符为Exists 或DoesNotExist，则值数组必须为空。 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数
  --deployment.template.affinity.pod_affinity.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.pod_affinity.[N].operator
    optional    string    body    操作符，取值如下：
    In：标签值需要在values的列表中
    NotIn：标签的值不在某个列表中
    Exists：某个标签存在
    DoesNotExist：某个标签不存在
    Gt：标签的值大于某个值（字符串比较）
     Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.pod_affinity.[N].values.[N]
    optional    array<string>    body    一组标签值。 如果运算符为In或NotIn，则值数组必须非空。 如果运算符为Exists 或DoesNotExist，则值数组必须为空。 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数
  --deployment.template.apps.[N].app_order_id
    optional    string    body    app应用的订单ID，技能来源是市场时，如果不填，则自动选择默认订单。
  --deployment.template.apps.[N].args.[N]
    optional    array<string>    body    容器启动参数，字符总长度最大为65536，不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  --deployment.template.apps.[N].channel_limit
    optional    integer    body    路数限制，添加作业的时候，摄像头和VCN的最大路数不超过该值，范围是0到1000
  --deployment.template.apps.[N].channel_resources.limits.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.apps.[N].channel_resources.limits.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.apps.[N].channel_resources.limits.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.apps.[N].channel_resources.limits.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.apps.[N].channel_resources.requests.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.apps.[N].channel_resources.requests.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.apps.[N].channel_resources.requests.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.apps.[N].channel_resources.requests.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.apps.[N].channel_upper_limit
    optional    integer    body    用户可以指定的路数限制上限，范围是0到1000
  --deployment.template.apps.[N].command.[N]
    optional    array<string>    body    容器启动命令，字符总长度最大为65536。 command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  --deployment.template.apps.[N].envs.[N].field_path
    optional    string    body    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  --deployment.template.apps.[N].envs.[N].name
    optional    string    body    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  --deployment.template.apps.[N].envs.[N].value
    optional    string    body    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  --deployment.template.apps.[N].envs.[N].value_from.configmap.key
    optional    string    body    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  --deployment.template.apps.[N].envs.[N].value_from.configmap.name
    optional    string    body    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  --deployment.template.apps.[N].envs.[N].value_from.secret.key
    optional    string    body    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  --deployment.template.apps.[N].envs.[N].value_from.secret.name
    optional    string    body    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  --deployment.template.apps.[N].is_modelbox
    optional    boolean    body    是否是modelbox镜像
  --deployment.template.apps.[N].liveness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  --deployment.template.apps.[N].liveness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --deployment.template.apps.[N].liveness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --deployment.template.apps.[N].liveness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --deployment.template.apps.[N].liveness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --deployment.template.apps.[N].liveness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --deployment.template.apps.[N].liveness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --deployment.template.apps.[N].msgs.[N].field_path
    optional    string    body    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  --deployment.template.apps.[N].msgs.[N].name
    optional    string    body    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  --deployment.template.apps.[N].msgs.[N].value
    optional    string    body    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  --deployment.template.apps.[N].msgs.[N].value_from.configmap.key
    optional    string    body    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  --deployment.template.apps.[N].msgs.[N].value_from.configmap.name
    optional    string    body    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  --deployment.template.apps.[N].msgs.[N].value_from.secret.key
    optional    string    body    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  --deployment.template.apps.[N].msgs.[N].value_from.secret.name
    optional    string    body    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  --deployment.template.apps.[N].npu_type
    optional    string    body    npu类型，支持D310类型和D910类型。D310表示D310类型。
    
    D910表示D910类型。不填表示为D310类型
  --deployment.template.apps.[N].ports.[N].container_port
    optional    integer    body    容器端口,1到65535之间的整数
  --deployment.template.apps.[N].ports.[N].host_ip
    optional    string    body    对应主机网卡地址，形如192.168.0.1
  --deployment.template.apps.[N].ports.[N].host_port
    optional    integer    body    主机端口,1到65535之间的整数，与主机端口范围二选一
  --deployment.template.apps.[N].ports.[N].host_port_range.max_port
    optional    integer    body    主机端口上限值,1到65535之间的整数；max_port需大于min_port
  --deployment.template.apps.[N].ports.[N].host_port_range.min_port
    optional    integer    body    主机端口下限制,1到65535之间的整数
  --deployment.template.apps.[N].privileged
    optional    boolean    body    是否启用特权容器,默认值false
  --deployment.template.apps.[N].readiness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  --deployment.template.apps.[N].readiness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --deployment.template.apps.[N].readiness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --deployment.template.apps.[N].readiness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --deployment.template.apps.[N].readiness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --deployment.template.apps.[N].readiness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --deployment.template.apps.[N].readiness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --deployment.template.apps.[N].resources.limits.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.apps.[N].resources.limits.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.apps.[N].resources.limits.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.apps.[N].resources.limits.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.apps.[N].resources.requests.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.apps.[N].resources.requests.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.apps.[N].resources.requests.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.apps.[N].resources.requests.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.apps.[N].skill_project_id
    optional    string    body    技能管理ID，技能来源source是skill的时候，需要传入该ID
  --deployment.template.apps.[N].start_resources.limits.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.apps.[N].start_resources.limits.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.apps.[N].start_resources.limits.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.apps.[N].start_resources.limits.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.apps.[N].start_resources.requests.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.apps.[N].start_resources.requests.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.apps.[N].start_resources.requests.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.apps.[N].start_resources.requests.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.apps.[N].version
    optional    string    body    版本号，长度不操作128，支持大小写数字，下划线，点，中划线
  --deployment.template.apps.[N].volumes.[N].destination
    optional    string    body    卷挂载路径，必须是合法的路径
  --deployment.template.apps.[N].volumes.[N].key
    optional    string    body    卷的类型，支持configMap,secret,emptyDir,hostPath
  --deployment.template.apps.[N].volumes.[N].name
    optional    string    body    卷名称，小写字母或数字，最长63个字符
  --deployment.template.apps.[N].volumes.[N].read_only
    optional    boolean    body    读写权限，configMap和secret类型只支持读权限
  --deployment.template.apps.[N].volumes.[N].source
    optional    string    body    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  --deployment.template.apps.[N].volumes.[N].type
    optional    string    body    卷的类型，支持configMap,secret,emptyDir,hostPath
  --deployment.template.configs.host_pid
    optional    boolean    body    应用实例是否与主机共PID命名空间,默认值false
  --deployment.template.configs.migration
    optional    boolean    body    应用实例故障是否迁移,指定节点组部署时必选，默认值false
  --deployment.template.configs.toleration_seconds
    optional    integer    body    应用实例故障容忍时间,容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  --deployment.template.init_containers.[N].app_order_id
    optional    string    body    app应用的订单ID，技能来源是市场时，如果不填，则自动选择默认订单。
  --deployment.template.init_containers.[N].app_url
    optional    string    body    app应用的地址，可以是镜像地址或者OBS地址
  --deployment.template.init_containers.[N].args.[N]
    optional    array<string>    body    容器启动参数，字符总长度最大为65536，不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  --deployment.template.init_containers.[N].channel_limit
    optional    integer    body    路数限制，添加作业的时候，摄像头和VCN的最大路数不超过该值，范围是0到1000
  --deployment.template.init_containers.[N].channel_resources.limits.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.init_containers.[N].channel_resources.limits.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.init_containers.[N].channel_resources.limits.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.init_containers.[N].channel_resources.limits.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.init_containers.[N].channel_resources.requests.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.init_containers.[N].channel_resources.requests.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.init_containers.[N].channel_resources.requests.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.init_containers.[N].channel_resources.requests.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.init_containers.[N].channel_upper_limit
    optional    integer    body    用户可以指定的路数限制上限，范围是0到1000
  --deployment.template.init_containers.[N].command.[N]
    optional    array<string>    body    容器启动命令，字符总长度最大为65536。 command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  --deployment.template.init_containers.[N].envs.[N].field_path
    optional    string    body    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  --deployment.template.init_containers.[N].envs.[N].name
    optional    string    body    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  --deployment.template.init_containers.[N].envs.[N].value
    optional    string    body    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  --deployment.template.init_containers.[N].envs.[N].value_from.configmap.key
    optional    string    body    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  --deployment.template.init_containers.[N].envs.[N].value_from.configmap.name
    optional    string    body    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  --deployment.template.init_containers.[N].envs.[N].value_from.secret.key
    optional    string    body    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  --deployment.template.init_containers.[N].envs.[N].value_from.secret.name
    optional    string    body    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  --deployment.template.init_containers.[N].is_modelbox
    optional    boolean    body    是否是modelbox镜像
  --deployment.template.init_containers.[N].liveness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  --deployment.template.init_containers.[N].liveness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --deployment.template.init_containers.[N].liveness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --deployment.template.init_containers.[N].liveness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --deployment.template.init_containers.[N].liveness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --deployment.template.init_containers.[N].liveness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --deployment.template.init_containers.[N].liveness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --deployment.template.init_containers.[N].msgs.[N].field_path
    optional    string    body    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  --deployment.template.init_containers.[N].msgs.[N].name
    optional    string    body    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  --deployment.template.init_containers.[N].msgs.[N].value
    optional    string    body    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  --deployment.template.init_containers.[N].msgs.[N].value_from.configmap.key
    optional    string    body    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  --deployment.template.init_containers.[N].msgs.[N].value_from.configmap.name
    optional    string    body    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  --deployment.template.init_containers.[N].msgs.[N].value_from.secret.key
    optional    string    body    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  --deployment.template.init_containers.[N].msgs.[N].value_from.secret.name
    optional    string    body    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  --deployment.template.init_containers.[N].name
    optional    string    body    应用名字，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾。该名称同时对应技能名称，当不传订单id的时候，默认通过该名称和版本号version字段，选择指定技能版本，进行部署，并选择可用的订单（默认订单优先）扣除份额。
  --deployment.template.init_containers.[N].npu_type
    optional    string    body    npu类型，支持D310类型和D910类型。D310表示D310类型。
    
    D910表示D910类型。不填表示为D310类型
  --deployment.template.init_containers.[N].ports.[N].container_port
    optional    integer    body    容器端口,1到65535之间的整数
  --deployment.template.init_containers.[N].ports.[N].host_ip
    optional    string    body    对应主机网卡地址，形如192.168.0.1
  --deployment.template.init_containers.[N].ports.[N].host_port
    optional    integer    body    主机端口,1到65535之间的整数，与主机端口范围二选一
  --deployment.template.init_containers.[N].ports.[N].host_port_range.max_port
    optional    integer    body    主机端口上限值,1到65535之间的整数；max_port需大于min_port
  --deployment.template.init_containers.[N].ports.[N].host_port_range.min_port
    optional    integer    body    主机端口下限制,1到65535之间的整数
  --deployment.template.init_containers.[N].privileged
    optional    boolean    body    是否启用特权容器,默认值false
  --deployment.template.init_containers.[N].readiness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  --deployment.template.init_containers.[N].readiness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --deployment.template.init_containers.[N].readiness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --deployment.template.init_containers.[N].readiness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --deployment.template.init_containers.[N].readiness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --deployment.template.init_containers.[N].readiness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --deployment.template.init_containers.[N].readiness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --deployment.template.init_containers.[N].resources.limits.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.init_containers.[N].resources.limits.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.init_containers.[N].resources.limits.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.init_containers.[N].resources.limits.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.init_containers.[N].resources.requests.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.init_containers.[N].resources.requests.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.init_containers.[N].resources.requests.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.init_containers.[N].resources.requests.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.init_containers.[N].skill_project_id
    optional    string    body    技能管理ID，技能来源source是skill的时候，需要传入该ID
  --deployment.template.init_containers.[N].start_resources.limits.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.init_containers.[N].start_resources.limits.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.init_containers.[N].start_resources.limits.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.init_containers.[N].start_resources.limits.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.init_containers.[N].start_resources.requests.cpu
    optional    string    body    cpu数量，字符串所对应的数值在0.01到1000之间
  --deployment.template.init_containers.[N].start_resources.requests.gpu
    optional    string    body    gpu数量，值在0到1000
  --deployment.template.init_containers.[N].start_resources.requests.memory
    optional    string    body    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  --deployment.template.init_containers.[N].start_resources.requests.npu
    optional    string    body    npu数量，字符串所对应的数值在0.到1000之间
  --deployment.template.init_containers.[N].version
    optional    string    body    版本号，长度不操作128，支持大小写数字，下划线，点，中划线
  --deployment.template.init_containers.[N].volumes.[N].destination
    optional    string    body    卷挂载路径，必须是合法的路径
  --deployment.template.init_containers.[N].volumes.[N].key
    optional    string    body    卷的类型，支持configMap,secret,emptyDir,hostPath
  --deployment.template.init_containers.[N].volumes.[N].name
    optional    string    body    卷名称，小写字母或数字，最长63个字符
  --deployment.template.init_containers.[N].volumes.[N].read_only
    optional    boolean    body    读写权限，configMap和secret类型只支持读权限
  --deployment.template.init_containers.[N].volumes.[N].source
    optional    string    body    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  --deployment.template.init_containers.[N].volumes.[N].type
    optional    string    body    卷的类型，支持configMap,secret,emptyDir,hostPath
  --description
    optional    string    body    应用部署描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  --license_quota
    optional    integer    body    本次部署所使用的license额度，配合订单中的计费量纲的实际计费类型，如：视频路数/实例数/QPS。
  --node_ids.[N]
    optional    array<string>    body    应用部署到指定节点，与cluster_id二选一
  --node_num
    optional    integer    body    标签部署的设备数量
  --node_tags.[N].key
    optional    string    body    部署节点标签的key值，长度取值范围为1~36，由英文字母，数字，中划线和下划线组成，长度1到36个字符
  --node_tags.[N].value
    optional    string    body    部署节点标签的value值，长度取值范围为1~43，由英文字母，数字，下划线，点号和中划线组成，长度0到43个字符
  --svc_order_id
    optional    string    body    购买应用管理服务的订单ID。
  --tags.[N].key
    optional    string    body    部署标签的key值，长度取值范围为1~36，由英文字母，数字，中划线和下划线组成，长度1到36个字符
  --tags.[N].value
    optional    string    body    部署标签的value值，长度取值范围为1~43，由英文字母，数字，下划线，点号和中划线组成，长度0到43个字符
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud HiLens CreateDeployment/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens CreateDeployment/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "cluster_id": "string",
    "deployment": {
      "replicas": 0,
      "template": {
        "affinity": {
          "node_affinity": [
            {
              "key": "string",
              "operator": "string",
              "values": [
                {}
              ]
            }
          ],
          "pod_affinity": [
            {
              "key": "string",
              "operator": "string",
              "values": [
                {}
              ]
            }
          ]
        },
        "apps": [
          {
            "app_order_id": "string",
            "app_url": "string",
            "args": [
              {}
            ],
            "channel_limit": 0,
            "channel_resources": {
              "limits": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              },
              "requests": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              }
            },
            "channel_upper_limit": 0,
            "command": [
              {}
            ],
            "envs": [
              {
                "field_path": "string",
                "name": "string",
                "value": "string",
                "value_from": {
                  "configmap": {
                    "key": "string",
                    "name": "string"
                  },
                  "secret": {
                    "key": "string",
                    "name": "string"
                  }
                }
              }
            ],
            "is_modelbox": true,
            "liveness_probe": {
              "exec": {
                "command": "string"
              },
              "http_get": {
                "host": "string",
                "path": "string",
                "port": 0,
                "scheme": "string"
              },
              "initial_delay_seconds": 0,
              "timeout_seconds": 0
            },
            "msgs": [
              {
                "field_path": "string",
                "name": "string",
                "value": "string",
                "value_from": {
                  "configmap": {
                    "key": "string",
                    "name": "string"
                  },
                  "secret": {
                    "key": "string",
                    "name": "string"
                  }
                }
              }
            ],
            "name": "string",
            "npu_type": "string",
            "ports": [
              {
                "container_port": 0,
                "host_ip": "string",
                "host_port": 0,
                "host_port_range": {
                  "max_port": 0,
                  "min_port": 0
                }
              }
            ],
            "privileged": true,
            "readiness_probe": {
              "exec": {
                "command": "string"
              },
              "http_get": {
                "host": "string",
                "path": "string",
                "port": 0,
                "scheme": "string"
              },
              "initial_delay_seconds": 0,
              "timeout_seconds": 0
            },
            "resources": {
              "limits": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              },
              "requests": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              }
            },
            "skill_project_id": "string",
            "start_resources": {
              "limits": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              },
              "requests": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              }
            },
            "version": "string",
            "volumes": [
              {
                "destination": "string",
                "key": "string",
                "name": "string",
                "read_only": true,
                "source": "string",
                "type": "string"
              }
            ]
          }
        ],
        "configs": {
          "host_network": true,
          "host_pid": true,
          "migration": true,
          "restart_policy": "string",
          "toleration_seconds": 0
        },
        "init_containers": [
          {
            "app_order_id": "string",
            "app_url": "string",
            "args": [
              {}
            ],
            "channel_limit": 0,
            "channel_resources": {
              "limits": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              },
              "requests": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              }
            },
            "channel_upper_limit": 0,
            "command": [
              {}
            ],
            "envs": [
              {
                "field_path": "string",
                "name": "string",
                "value": "string",
                "value_from": {
                  "configmap": {
                    "key": "string",
                    "name": "string"
                  },
                  "secret": {
                    "key": "string",
                    "name": "string"
                  }
                }
              }
            ],
            "is_modelbox": true,
            "liveness_probe": {
              "exec": {
                "command": "string"
              },
              "http_get": {
                "host": "string",
                "path": "string",
                "port": 0,
                "scheme": "string"
              },
              "initial_delay_seconds": 0,
              "timeout_seconds": 0
            },
            "msgs": [
              {
                "field_path": "string",
                "name": "string",
                "value": "string",
                "value_from": {
                  "configmap": {
                    "key": "string",
                    "name": "string"
                  },
                  "secret": {
                    "key": "string",
                    "name": "string"
                  }
                }
              }
            ],
            "name": "string",
            "npu_type": "string",
            "ports": [
              {
                "container_port": 0,
                "host_ip": "string",
                "host_port": 0,
                "host_port_range": {
                  "max_port": 0,
                  "min_port": 0
                }
              }
            ],
            "privileged": true,
            "readiness_probe": {
              "exec": {
                "command": "string"
              },
              "http_get": {
                "host": "string",
                "path": "string",
                "port": 0,
                "scheme": "string"
              },
              "initial_delay_seconds": 0,
              "timeout_seconds": 0
            },
            "resources": {
              "limits": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              },
              "requests": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              }
            },
            "skill_project_id": "string",
            "start_resources": {
              "limits": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              },
              "requests": {
                "cpu": "string",
                "gpu": "string",
                "memory": "string",
                "npu": "string"
              }
            },
            "version": "string",
            "volumes": [
              {
                "destination": "string",
                "key": "string",
                "name": "string",
                "read_only": true,
                "source": "string",
                "type": "string"
              }
            ]
          }
        ]
      }
    },
    "description": "string",
    "license_quota": 0,
    "name": "string",
    "node_ids": [
      {}
    ],
    "node_num": 0,
    "node_tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "source": "string",
    "svc_order_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  },
  "query": {
    "provider": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud HiLens CreateDeployment/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  template.configs.host_network
    boolean    应用实例是否启用主机网络，不启用则使用端口映射,默认值false
  template.configs.host_pid
    boolean    应用实例是否与主机共PID命名空间,默认值false
  template.configs.migration
    boolean    应用实例故障是否迁移,指定节点组部署时必选，默认值false
  template.configs.restart_policy
    string    应用实例重启策略,可选值Always、OnFailure、Never
  template.configs.toleration_seconds
    integer    应用实例故障容忍时间,容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  template.apps.[N].app_order_id
    string    app应用的订单ID，技能来源是市场时，如果不填，则自动选择默认订单。
  template.apps.[N].app_url
    string    app应用的地址，可以是镜像地址或者OBS地址
  template.apps.[N].channel_limit
    integer    路数限制，添加作业的时候，摄像头和VCN的最大路数不超过该值，范围是0到1000
  template.apps.[N].channel_upper_limit
    integer    用户可以指定的路数限制上限，范围是0到1000
  template.apps.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536，不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  template.apps.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。 command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  template.apps.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  template.apps.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  template.apps.[N].envs.[N].value_from.configmap.key
    string    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  template.apps.[N].envs.[N].value_from.configmap.name
    string    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  template.apps.[N].envs.[N].value_from.secret.name
    string    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  template.apps.[N].envs.[N].value_from.secret.key
    string    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  template.apps.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  template.apps.[N].is_modelbox
    boolean    是否是modelbox镜像
  template.apps.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  template.apps.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  template.apps.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  template.apps.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  template.apps.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  template.apps.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  template.apps.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  template.apps.[N].msgs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  template.apps.[N].msgs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  template.apps.[N].msgs.[N].value_from.configmap.key
    string    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  template.apps.[N].msgs.[N].value_from.configmap.name
    string    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  template.apps.[N].msgs.[N].value_from.secret.name
    string    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  template.apps.[N].msgs.[N].value_from.secret.key
    string    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  template.apps.[N].msgs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  template.apps.[N].name
    string    应用名字，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾。该名称同时对应技能名称，当不传订单id的时候，默认通过该名称和版本号version字段，选择指定技能版本，进行部署，并选择可用的订单（默认订单优先）扣除份额。
  template.apps.[N].npu_type
    string    npu类型，支持D310类型和D910类型。D310表示D310类型。
    
    D910表示D910类型。不填表示为D310类型
  template.apps.[N].ports.[N].container_port
    integer    容器端口,1到65535之间的整数
  template.apps.[N].ports.[N].host_ip
    string    对应主机网卡地址，形如192.168.0.1
  template.apps.[N].ports.[N].host_port
    integer    主机端口,1到65535之间的整数，与主机端口范围二选一
  template.apps.[N].ports.[N].host_port_range.max_port
    integer    主机端口上限值,1到65535之间的整数；max_port需大于min_port
  template.apps.[N].ports.[N].host_port_range.min_port
    integer    主机端口下限制,1到65535之间的整数
  template.apps.[N].privileged
    boolean    是否启用特权容器,默认值false
  template.apps.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  template.apps.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  template.apps.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  template.apps.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  template.apps.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  template.apps.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  template.apps.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  template.apps.[N].resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  template.apps.[N].resources.limits.gpu
    string    gpu数量，值在0到1000
  template.apps.[N].resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  template.apps.[N].resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  template.apps.[N].resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  template.apps.[N].resources.requests.gpu
    string    gpu数量，值在0到1000
  template.apps.[N].resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  template.apps.[N].resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  template.apps.[N].version
    string    版本号，长度不操作128，支持大小写数字，下划线，点，中划线
  template.apps.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  template.apps.[N].volumes.[N].key
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  template.apps.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  template.apps.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  template.apps.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  template.apps.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  template.apps.[N].start_resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  template.apps.[N].start_resources.limits.gpu
    string    gpu数量，值在0到1000
  template.apps.[N].start_resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  template.apps.[N].start_resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  template.apps.[N].start_resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  template.apps.[N].start_resources.requests.gpu
    string    gpu数量，值在0到1000
  template.apps.[N].start_resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  template.apps.[N].start_resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  template.apps.[N].channel_resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  template.apps.[N].channel_resources.limits.gpu
    string    gpu数量，值在0到1000
  template.apps.[N].channel_resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  template.apps.[N].channel_resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  template.apps.[N].channel_resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  template.apps.[N].channel_resources.requests.gpu
    string    gpu数量，值在0到1000
  template.apps.[N].channel_resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  template.apps.[N].channel_resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  template.apps.[N].skill_project_id
    string    技能管理ID，技能来源source是skill的时候，需要传入该ID
  reason
    string    部署成功失败的理由
  ready_replicas
    integer    已经就绪的实例节点数
  replicas
    integer    实例节点节点数
  description
    string    应用部署描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  created_at
    string    创建时间
  source
    string    应用部署来源: HiLens市场(hlm) or aigallery(aig) or 自定义(userdefined)
  api_version
    string    应用部署版本
  node_ids.[N]
    array<string>    应用部署的指定节点，与clouster_id二选一
  cluster_id
    string    应用部署的集群ID，与node_id二选一
  updated_at
    string    更新时间
  project_id
    string    项目ID
  name
    string    部署名称
  id
    string    部署ID
  state
    string    RUNNING：运行，
    FREEZE：冻结，
    UNFREEZE: 解冻，
    CREATING：创建中，
    CREATE_FAILED：创建失败，
    STARTING：启动中，
    START_FAILED：启动失败，
    STOPPING：停止中
    STOP_FAILED：停止失败
    DELETING：删除中
    DELETE_FIALED：删除失败
    HIBERNATED：休眠
  node_num
    integer    部署的节点数，最小为1，集群部署也为1
  result.[N].node_id
    string    部署的节点ID
  result.[N].error_message
    string    部署到该节点失败时，返回的错误信息
  result.[N].error_code
    string    部署到该节点失败时，返回的错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "api_version": null,
  "cluster_id": "",
  "created_at": "2022-01-25 15:57:07 GMT+08:00",
  "description": "",
  "id": "hilens-9eebd2c03a2e48a6a47949fcb4f3f66f",
  "name": "example1",
  "node_ids": [
    "hilens-e17b497c3a00406f89f605e5c16b40d7"
  ],
  "project_id": "fff47e1722f94c4e98531bae56821372",
  "ready_replicas": 0,
  "reason": null,
  "replicas": 1,
  "result": [
    {
      "node_id": "hilens-e17b497c3a00406f89f605e5c16b40d7"
    }
  ],
  "source": "userdefined",
  "state": "CREATING",
  "template": {
    "apps": [
      {
        "app_id": "hilens-a0af9c565a5f4486951a47e852e0999d",
        "app_url": "swr.cn-north-7.myhuaweicloud.com/ei_hilens_z00382034_01/hilens-framework-x64-image:20210318114258.8801483",
        "args": [],
        "command": [
          "--log_dir=/train --learning_rate=0.01 --batch_size=150"
        ],
        "envs": [
          {
            "name": "IVA_SVC_CONFIG",
            "value": "{\"algorithm\":{\"multiTask\":\"no\",\"algType\":\"hilens\"},\"cloud\":{\"disEndpoint\":\"https://dis.cn-north-7.myhuaweicloud.com\",\"region\":\"cn-north-7\"},\"svcInstanceId\":\"modelbox-instance-xxxx\"}"
          }
        ],
        "is_modelbox": true,
        "msgs": [],
        "name": "example1-skill-name",
        "ports": [
          {
            "container_port": 10,
            "host_ip": "10.10.10.10",
            "host_port": 23
          }
        ],
        "privileged": false,
        "resources": {
          "limits": {
            "cpu": "0.25",
            "memory": "128"
          },
          "requests": {}
        },
        "volumes": [
          {
            "destination": "/tmp",
            "name": "tmp",
            "read_only": false,
            "source": "memory",
            "type": "emptyDir"
          },
          {
            "destination": "/run",
            "name": "run",
            "read_only": false,
            "source": "memory",
            "type": "emptyDir"
          },
          {
            "destination": "/sys/fs/cgroup",
            "name": "cgroup",
            "read_only": true,
            "source": "/sys/fs/cgroup",
            "type": "hostPath"
          }
        ]
      }
    ],
    "configs": {
      "host_network": false,
      "host_pid": false,
      "migration": false,
      "restart_policy": "Always",
      "toleration_seconds": 0
    }
  },
  "updated_at": "2022-01-25 15:57:07 GMT+08:00"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_message": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
