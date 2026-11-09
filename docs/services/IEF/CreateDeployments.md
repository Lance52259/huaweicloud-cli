# CreateDeployments

创建部署

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v3/{{project_id}}/edgemgr/deployments`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --deployment.replicas
    required    integer    body    副本数量
  --deployment.template.configs.restart_policy
    required    string    body    应用实例重启策略，可选值Always、OnFailure、Never
  --deployment.template.containers.[N].image_url
    required    string    body    容器镜像URL
  --deployment.template.containers.[N].name
    required    string    body    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  --name
    required    string    body    部署名称，只允许英文小写字母、数字、中划线，最大长度32，英文小写字母或数字开头和结尾
  --node_ids.[N]
    required    array<string>    body    应用部署到指定节点，当前只支持一个边缘节点
  --deployment.annotations.autonomy_edge_selector
    optional    string    body    离线自愈功能配置字段，须填写调度的节点组id
  --deployment.annotations.ring_controller
    optional    string    body    生成ranktablefile。该参数目前只支持赋值"ascend-1980"。
  --deployment.template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].operator
    optional    string    body    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].values.[N]
    optional    array<string>    body    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  --deployment.template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    optional    integer    body    权重，范围为1-100
  --deployment.template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    optional    string    body    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    optional    array<string>    body    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  --deployment.template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    optional    string    body    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  --deployment.template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    optional    string    body    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  --deployment.template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    optional    array<string>    body    命名空间
  --deployment.template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    optional    string    body    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  --deployment.template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    optional    integer    body    权重，范围为1-100
  --deployment.template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    optional    string    body    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  --deployment.template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    optional    string    body    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  --deployment.template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    optional    array<string>    body    命名空间
  --deployment.template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    optional    string    body    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  --deployment.template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    optional    string    body    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  --deployment.template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    optional    string    body    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  --deployment.template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    optional    array<string>    body    命名空间
  --deployment.template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    optional    string    body    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  --deployment.template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    optional    integer    body    权重，范围为1-100
  --deployment.template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    optional    string    body    规则的标签
  --deployment.template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    optional    string    body    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  --deployment.template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    optional    array<string>    body    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  --deployment.template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    optional    string    body    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  --deployment.template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    optional    array<string>    body    命名空间
  --deployment.template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    optional    string    body    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  --deployment.template.configs.dns_policy
    optional    string    body    应用实例DNS策略，可选值Default、ClusterFirst、ClusterFirstWithHostNet，默认为Default。应用实例启用主机网络时只能选填Default、ClusterFirstWithHostNet，不启用主机网络时只能选填Default、ClusterFirst
  --deployment.template.configs.host_network
    optional    boolean    body    应用实例是否启用主机网络，不启用则使用端口映射，默认值false
  --deployment.template.configs.host_pid
    optional    boolean    body    应用实例是否与主机共PID命名空间，默认值false
  --deployment.template.configs.migration
    optional    boolean    body    应用实例故障是否迁移，指定节点组部署时必选，默认值false
  --deployment.template.configs.toleration_seconds
    optional    integer    body    应用实例故障容忍时间，容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  --deployment.template.containers.[N].args.[N]
    optional    array<string>    body    容器启动参数，字符总长度最大为65536
  --deployment.template.containers.[N].command.[N]
    optional    array<string>    body    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  --deployment.template.containers.[N].envs.[N].field_path
    optional    string    body    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  --deployment.template.containers.[N].envs.[N].name
    optional    string    body    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  --deployment.template.containers.[N].envs.[N].value
    optional    string    body    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  --deployment.template.containers.[N].envs.[N].value_from.configmap.key
    optional    string    body    配置项的属性名
  --deployment.template.containers.[N].envs.[N].value_from.configmap.name
    optional    string    body    配置项的名称
  --deployment.template.containers.[N].envs.[N].value_from.secret.key
    optional    string    body    密钥的属性名
  --deployment.template.containers.[N].envs.[N].value_from.secret.name
    optional    string    body    密钥的名称
  --deployment.template.containers.[N].liveness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符
  --deployment.template.containers.[N].liveness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --deployment.template.containers.[N].liveness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --deployment.template.containers.[N].liveness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --deployment.template.containers.[N].liveness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --deployment.template.containers.[N].liveness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --deployment.template.containers.[N].liveness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --deployment.template.containers.[N].npu_type
    optional    string    body    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  --deployment.template.containers.[N].ports.[N].container_port
    optional    integer    body    构成一堆映射的容器端口
  --deployment.template.containers.[N].ports.[N].host_ip
    optional    string    body    对应网卡地址
  --deployment.template.containers.[N].ports.[N].host_port
    optional    integer    body    构成一对映射的物理机对应网卡端口
  --deployment.template.containers.[N].ports.[N].host_port_range.max_port
    optional    integer    body    主机端口上限值，1到65535之间的整数；max_port需大于min_port
  --deployment.template.containers.[N].ports.[N].host_port_range.min_port
    optional    integer    body    主机端口下限制，1到65535之间的整数
  --deployment.template.containers.[N].privileged
    optional    boolean    body    是否启用特权容器,默认值false
  --deployment.template.containers.[N].readiness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符
  --deployment.template.containers.[N].readiness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --deployment.template.containers.[N].readiness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --deployment.template.containers.[N].readiness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --deployment.template.containers.[N].readiness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --deployment.template.containers.[N].readiness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --deployment.template.containers.[N].readiness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --deployment.template.containers.[N].resources.limits.{*}
    optional    string    body    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  --deployment.template.containers.[N].resources.requests.{*}
    optional    string    body    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  --deployment.template.containers.[N].run_as_user
    optional    integer    body    容器运行用户ID，输入范围为0~65534的整数
  --deployment.template.containers.[N].version
    optional    string    body    容器镜像版本
  --deployment.template.containers.[N].volumes.[N].default_mode
    optional    integer    body    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  --deployment.template.containers.[N].volumes.[N].destination
    optional    string    body    卷挂载路径，必须是合法的路径
  --deployment.template.containers.[N].volumes.[N].name
    optional    string    body    卷名称，小写字母或数字，最长63个字符
  --deployment.template.containers.[N].volumes.[N].read_only
    optional    boolean    body    读写权限，configMap和secret类型只支持读权限
  --deployment.template.containers.[N].volumes.[N].source
    optional    string    body    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  --deployment.template.containers.[N].volumes.[N].type
    optional    string    body    卷的类型，支持configMap,secret,emptyDir,hostPath
  --deployment.template.init_containers.[N].args.[N]
    optional    array<string>    body    容器启动参数，字符总长度最大为65536
  --deployment.template.init_containers.[N].command.[N]
    optional    array<string>    body    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  --deployment.template.init_containers.[N].envs.[N].field_path
    optional    string    body    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  --deployment.template.init_containers.[N].envs.[N].name
    optional    string    body    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  --deployment.template.init_containers.[N].envs.[N].value
    optional    string    body    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  --deployment.template.init_containers.[N].envs.[N].value_from.configmap.key
    optional    string    body    配置项的属性名
  --deployment.template.init_containers.[N].envs.[N].value_from.configmap.name
    optional    string    body    配置项的名称
  --deployment.template.init_containers.[N].envs.[N].value_from.secret.key
    optional    string    body    密钥的属性名
  --deployment.template.init_containers.[N].envs.[N].value_from.secret.name
    optional    string    body    密钥的名称
  --deployment.template.init_containers.[N].image_url
    optional    string    body    容器镜像URL
  --deployment.template.init_containers.[N].liveness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符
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
  --deployment.template.init_containers.[N].name
    optional    string    body    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  --deployment.template.init_containers.[N].npu_type
    optional    string    body    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  --deployment.template.init_containers.[N].ports.[N].container_port
    optional    integer    body    构成一堆映射的容器端口
  --deployment.template.init_containers.[N].ports.[N].host_ip
    optional    string    body    对应网卡地址
  --deployment.template.init_containers.[N].ports.[N].host_port
    optional    integer    body    构成一对映射的物理机对应网卡端口
  --deployment.template.init_containers.[N].ports.[N].host_port_range.max_port
    optional    integer    body    主机端口上限值，1到65535之间的整数；max_port需大于min_port
  --deployment.template.init_containers.[N].ports.[N].host_port_range.min_port
    optional    integer    body    主机端口下限制，1到65535之间的整数
  --deployment.template.init_containers.[N].privileged
    optional    boolean    body    是否启用特权容器,默认值false
  --deployment.template.init_containers.[N].readiness_probe.exec.command
    optional    string    body    探针执行命令，最大长度10240个字符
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
  --deployment.template.init_containers.[N].resources.limits.{*}
    optional    string    body    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  --deployment.template.init_containers.[N].resources.requests.{*}
    optional    string    body    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  --deployment.template.init_containers.[N].run_as_user
    optional    integer    body    容器运行用户ID，输入范围为0~65534的整数
  --deployment.template.init_containers.[N].version
    optional    string    body    容器镜像版本
  --deployment.template.init_containers.[N].volumes.[N].default_mode
    optional    integer    body    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  --deployment.template.init_containers.[N].volumes.[N].destination
    optional    string    body    卷挂载路径，必须是合法的路径
  --deployment.template.init_containers.[N].volumes.[N].name
    optional    string    body    卷名称，小写字母或数字，最长63个字符
  --deployment.template.init_containers.[N].volumes.[N].read_only
    optional    boolean    body    读写权限，configMap和secret类型只支持读权限
  --deployment.template.init_containers.[N].volumes.[N].source
    optional    string    body    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  --deployment.template.init_containers.[N].volumes.[N].type
    optional    string    body    卷的类型，支持configMap,secret,emptyDir,hostPath
  --description
    optional    string    body    部署描述
  --group_id
    optional    string    body    应用部署到指定节点组，与node_ids二选一
  --source
    optional    string    body    应用部署来源：边缘市场（iem）或自定义()
  --tags.[N].key
    optional    string    body    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  --tags.[N].value
    optional    string    body    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF CreateDeployments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateDeployments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "deployment": {
      "annotations": {
        "autonomy_edge_selector": "string",
        "ring_controller": "string"
      },
      "replicas": 0,
      "template": {
        "affinity": {
          "nodeAffinity": {
            "preferredDuringSchedulingIgnoredDuringExecution": [
              {
                "preference": {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "string",
                      "values": [
                        {}
                      ]
                    }
                  ]
                },
                "weight": 0
              }
            ],
            "requiredDuringSchedulingIgnoredDuringExecution": {
              "nodeSelectorTerms": [
                {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "string",
                      "values": [
                        {}
                      ]
                    }
                  ]
                }
              ]
            }
          },
          "podAffinity": {
            "preferredDuringSchedulingIgnoredDuringExecution": [
              {
                "podAffinityTerm": {
                  "labelSelector": {
                    "matchExpressions": [
                      {
                        "key": "string",
                        "operator": "string",
                        "values": [
                          {}
                        ]
                      }
                    ],
                    "matchLabels": {
                      "{*}": "value"
                    }
                  },
                  "namespaces": [
                    {}
                  ],
                  "topologyKey": "string"
                },
                "weight": 0
              }
            ],
            "requiredDuringSchedulingIgnoredDuringExecution": [
              {
                "labelSelector": {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "string",
                      "values": [
                        {}
                      ]
                    }
                  ],
                  "matchLabels": {
                    "{*}": "value"
                  }
                },
                "namespaces": [
                  {}
                ],
                "topologyKey": "string"
              }
            ]
          },
          "podAntiAffinity": {
            "preferredDuringSchedulingIgnoredDuringExecution": [
              {
                "podAffinityTerm": {
                  "labelSelector": {
                    "matchExpressions": [
                      {
                        "key": "string",
                        "operator": "string",
                        "values": [
                          {}
                        ]
                      }
                    ],
                    "matchLabels": {
                      "{*}": "value"
                    }
                  },
                  "namespaces": [
                    {}
                  ],
                  "topologyKey": "string"
                },
                "weight": 0
              }
            ],
            "requiredDuringSchedulingIgnoredDuringExecution": [
              {
                "labelSelector": {
                  "matchExpressions": [
                    {
                      "key": "string",
                      "operator": "string",
                      "values": [
                        {}
                      ]
                    }
                  ],
                  "matchLabels": {
                    "{*}": "value"
                  }
                },
                "namespaces": [
                  {}
                ],
                "topologyKey": "string"
              }
            ]
          }
        },
        "configs": {
          "dns_policy": "string",
          "host_network": true,
          "host_pid": true,
          "migration": true,
          "restart_policy": "string",
          "toleration_seconds": 0
        },
        "containers": [
          {
            "args": [
              {}
            ],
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
            "image_url": "string",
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
                "{*}": "value"
              },
              "requests": {
                "{*}": "value"
              }
            },
            "run_as_user": 0,
            "version": "string",
            "volumes": [
              {
                "default_mode": 0,
                "destination": "string",
                "name": "string",
                "read_only": true,
                "source": "string",
                "type": "string"
              }
            ]
          }
        ],
        "init_containers": [
          {
            "args": [
              {}
            ],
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
            "image_url": "string",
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
                "{*}": "value"
              },
              "requests": {
                "{*}": "value"
              }
            },
            "run_as_user": 0,
            "version": "string",
            "volumes": [
              {
                "default_mode": 0,
                "destination": "string",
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
    "group_id": "string",
    "name": "string",
    "node_ids": [
      {}
    ],
    "source": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF CreateDeployments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    应用部署uuid
  name
    string    应用部署名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  replicas
    integer    应用部署总副本数
  ready_replicas
    integer    应用部署正常副本数
  description
    string    应用部署描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  group_id
    string    应用部署到指定节点组，与node_ids二选一
  node_ids.[N]
    array<string>    应用部署到指定节点，当前只支持一个边缘节点
  tags.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  tags.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  api_version
    string    应用部署版本
  source
    string    应用部署来源：边缘市场（iem）或自定义（userdefined）
  project_id
    string    项目ID
  created_at
    string    应用部署创建时间
  updated_at
    string    应用部署更新时间
  template.configs.host_network
    boolean    应用实例是否启用主机网络，不启用则使用端口映射，默认值false
  template.configs.host_pid
    boolean    应用实例是否与主机共PID命名空间，默认值false
  template.configs.migration
    boolean    应用实例故障是否迁移，指定节点组部署时必选，默认值false
  template.configs.restart_policy
    string    应用实例重启策略，可选值Always、OnFailure、Never
  template.configs.toleration_seconds
    integer    应用实例故障容忍时间，容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  template.configs.dns_policy
    string    应用实例DNS策略，可选值Default、ClusterFirst、ClusterFirstWithHostNet，默认为Default。应用实例启用主机网络时只能选填Default、ClusterFirstWithHostNet，不启用主机网络时只能选填Default、ClusterFirst
  template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].key
    string    规则的标签
  template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    权重，范围为1-100
  template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    string    规则的标签
  template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    规则的标签
  template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    命名空间
  template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    权重，范围为1-100
  template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    规则的标签
  template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    命名空间
  template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    规则的标签
  template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    命名空间
  template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    权重，范围为1-100
  template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    规则的标签
  template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    命名空间
  template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  template.init_containers.[N].name
    string    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  template.init_containers.[N].image_url
    string    容器镜像URL
  template.init_containers.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536
  template.init_containers.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  template.init_containers.[N].resources.limits.{*}
    string    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  template.init_containers.[N].resources.requests.{*}
    string    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  template.init_containers.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  template.init_containers.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  template.init_containers.[N].envs.[N].value_from.secret.name
    string    密钥的名称
  template.init_containers.[N].envs.[N].value_from.secret.key
    string    密钥的属性名
  template.init_containers.[N].envs.[N].value_from.configmap.name
    string    配置项的名称
  template.init_containers.[N].envs.[N].value_from.configmap.key
    string    配置项的属性名
  template.init_containers.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  template.init_containers.[N].ports.[N].container_port
    integer    构成一堆映射的容器端口
  template.init_containers.[N].ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  template.init_containers.[N].ports.[N].host_ip
    string    对应网卡地址
  template.init_containers.[N].ports.[N].host_port_range.min_port
    integer    主机端口下限制，1到65535之间的整数
  template.init_containers.[N].ports.[N].host_port_range.max_port
    integer    主机端口上限值，1到65535之间的整数；max_port需大于min_port
  template.init_containers.[N].privileged
    boolean    是否启用特权容器,默认值false
  template.init_containers.[N].run_as_user
    integer    容器运行用户ID，输入范围为0~65534的整数
  template.init_containers.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  template.init_containers.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  template.init_containers.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  template.init_containers.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  template.init_containers.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  template.init_containers.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  template.init_containers.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  template.init_containers.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  template.init_containers.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  template.init_containers.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  template.init_containers.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  template.init_containers.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  template.init_containers.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  template.init_containers.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  template.init_containers.[N].version
    string    容器镜像版本
  template.init_containers.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  template.init_containers.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  template.init_containers.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  template.init_containers.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  template.init_containers.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  template.init_containers.[N].volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  template.init_containers.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  template.containers.[N].name
    string    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  template.containers.[N].image_url
    string    容器镜像URL
  template.containers.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536
  template.containers.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  template.containers.[N].resources.limits.{*}
    string    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  template.containers.[N].resources.requests.{*}
    string    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  template.containers.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  template.containers.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  template.containers.[N].envs.[N].value_from.secret.name
    string    密钥的名称
  template.containers.[N].envs.[N].value_from.secret.key
    string    密钥的属性名
  template.containers.[N].envs.[N].value_from.configmap.name
    string    配置项的名称
  template.containers.[N].envs.[N].value_from.configmap.key
    string    配置项的属性名
  template.containers.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  template.containers.[N].ports.[N].container_port
    integer    构成一堆映射的容器端口
  template.containers.[N].ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  template.containers.[N].ports.[N].host_ip
    string    对应网卡地址
  template.containers.[N].ports.[N].host_port_range.min_port
    integer    主机端口下限制，1到65535之间的整数
  template.containers.[N].ports.[N].host_port_range.max_port
    integer    主机端口上限值，1到65535之间的整数；max_port需大于min_port
  template.containers.[N].privileged
    boolean    是否启用特权容器,默认值false
  template.containers.[N].run_as_user
    integer    容器运行用户ID，输入范围为0~65534的整数
  template.containers.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  template.containers.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  template.containers.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  template.containers.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  template.containers.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  template.containers.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  template.containers.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  template.containers.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  template.containers.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  template.containers.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  template.containers.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  template.containers.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  template.containers.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  template.containers.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  template.containers.[N].version
    string    容器镜像版本
  template.containers.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  template.containers.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  template.containers.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  template.containers.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  template.containers.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  template.containers.[N].volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  template.containers.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  state
    string    应用状态，仅包括冻结（FREEZE）、删除中（PENDING_DELETE）、删除失败（DELETE_FAILED），保留字段
  source_id
    string    预留字段
  annotations.ring_controller
    string    生成ranktablefile。该参数目前只支持赋值"ascend-1980"。
  annotations.autonomy_edge_selector
    string    离线自愈功能配置字段，须填写调度的节点组id
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "api_version": "v3",
  "created_at": "2020-09-23 02:38:17.894471458 +0000 UTC",
  "description": "this is a test app",
  "group_id": "",
  "id": "66a7fe7e-699a-41b2-9119-f9468a5ed78e",
  "name": "app",
  "node_ids": [
    "9ebd8efb-9fdd-44a1-abda-9cdbc287a867"
  ],
  "project_id": "05e1aef9040010e22fccc009adecb056",
  "ready_replicas": 0,
  "replicas": 1,
  "source": "",
  "source_id": "",
  "state": "",
  "template": {
    "configs": {
      "host_network": true,
      "host_pid": true,
      "migration": false,
      "restart_policy": "Always",
      "toleration_seconds": 300
    },
    "containers": [
      {
        "image_url": "nginx:alpine",
        "name": "container-0",
        "npu_type": "",
        "privileged": false,
        "resources": {
          "limits": {
            "cpu": "0.25",
            "memory": "500"
          },
          "requests": {
            "cpu": "0.25",
            "memory": "500"
          }
        },
        "version": ""
      }
    ],
    "init_containers": []
  },
  "updated_at": "2020-09-23 02:38:17.894471458 +0000 UTC"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "IEF.100001",
  "error_msg": "PROJECT_ID not found"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "IEF.100158",
  "error_msg": "Fail to extract gpu infomation"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
