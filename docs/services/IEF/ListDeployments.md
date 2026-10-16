# ListDeployments

查询部署列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/edgemgr/deployments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --group_id
    optional    string    query    节点组ID，查询部署在该节点组的应用列表，和node_id不可同时请求
  --limit
    optional    integer    query    每页显示的条目数量，最大100，默认值10
  --name
    optional    string    query    deployment名称（支持模糊匹配）
  --node_id
    optional    string    query    节点ID，查询部署在该节点下的应用列表，和group_id不可同时请求
  --offset
    optional    integer    query    查询的起始位置，默认值0
  --sort
    optional    string    query    查询结果排序，如按照创建时间降序排序为created_at:desc，升序排序为created_at:asc
```

## 请求示例

1. 执行 `hcloud IEF ListDeployments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListDeployments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "group_id": "value",
    "limit": 1,
    "name": "value",
    "node_id": "value",
    "offset": 1,
    "sort": "value"
  }
}
```

```bash
hcloud IEF ListDeployments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    应用部署总数
  deployments.[N].id
    string    应用部署uuid
  deployments.[N].name
    string    应用部署名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  deployments.[N].replicas
    integer    应用部署总副本数
  deployments.[N].ready_replicas
    integer    应用部署正常副本数
  deployments.[N].description
    string    应用部署描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  deployments.[N].group_id
    string    应用部署到指定节点组，与node_ids二选一
  deployments.[N].node_ids.[N]
    array<string>    应用部署到指定节点，当前只支持一个边缘节点
  deployments.[N].tags.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  deployments.[N].tags.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  deployments.[N].api_version
    string    应用部署版本
  deployments.[N].source
    string    应用部署来源：边缘市场（iem）或自定义（userdefined）
  deployments.[N].project_id
    string    项目ID
  deployments.[N].created_at
    string    应用部署创建时间
  deployments.[N].updated_at
    string    应用部署更新时间
  deployments.[N].template.configs.host_network
    boolean    应用实例是否启用主机网络，不启用则使用端口映射，默认值false
  deployments.[N].template.configs.host_pid
    boolean    应用实例是否与主机共PID命名空间，默认值false
  deployments.[N].template.configs.migration
    boolean    应用实例故障是否迁移，指定节点组部署时必选，默认值false
  deployments.[N].template.configs.restart_policy
    string    应用实例重启策略，可选值Always、OnFailure、Never
  deployments.[N].template.configs.toleration_seconds
    integer    应用实例故障容忍时间，容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  deployments.[N].template.configs.dns_policy
    string    应用实例DNS策略，可选值Default、ClusterFirst、ClusterFirstWithHostNet，默认为Default。应用实例启用主机网络时只能选填Default、ClusterFirstWithHostNet，不启用主机网络时只能选填Default、ClusterFirst
  deployments.[N].template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].key
    string    规则的标签
  deployments.[N].template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  deployments.[N].template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].preference.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  deployments.[N].template.affinity.nodeAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    权重，范围为1-100
  deployments.[N].template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].key
    string    规则的标签
  deployments.[N].template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  deployments.[N].template.affinity.nodeAffinity.requiredDuringSchedulingIgnoredDuringExecution.nodeSelectorTerms.[N].matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  deployments.[N].template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    规则的标签
  deployments.[N].template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  deployments.[N].template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  deployments.[N].template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  deployments.[N].template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    命名空间
  deployments.[N].template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  deployments.[N].template.affinity.podAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    权重，范围为1-100
  deployments.[N].template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    规则的标签
  deployments.[N].template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  deployments.[N].template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  deployments.[N].template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  deployments.[N].template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    命名空间
  deployments.[N].template.affinity.podAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  deployments.[N].template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].key
    string    规则的标签
  deployments.[N].template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  deployments.[N].template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  deployments.[N].template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  deployments.[N].template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.namespaces.[N]
    array<string>    命名空间
  deployments.[N].template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].podAffinityTerm.topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  deployments.[N].template.affinity.podAntiAffinity.preferredDuringSchedulingIgnoredDuringExecution.[N].weight
    integer    权重，范围为1-100
  deployments.[N].template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].key
    string    规则的标签
  deployments.[N].template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].operator
    string    操作符，取值如下：
    - In：标签值需要在values的列表中
    - NotIn：标签的值不在某个列表中
    - Exists：某个标签存在
    - DoesNotExist：某个标签不存在
    - Gt：标签的值大于某个值（字符串比较）
    - Lt：标签的值小于某个值（字符串比较）
  deployments.[N].template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchExpressions.[N].values.[N]
    array<string>    一组标签值。
    - 如果运算符为In或NotIn，则值数组必须非空。
    - 如果运算符为Exists 或DoesNotExist，则值数组必须为空。
    - 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数。
  deployments.[N].template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].labelSelector.matchLabels.{*}
    string    匹配的标签，格式为key:value键值对。
    单个键值对相当于matchExpressions的一个元素，key字段为key，操作符为In，values数组中只有value。
  deployments.[N].template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].namespaces.[N]
    array<string>    命名空间
  deployments.[N].template.affinity.podAntiAffinity.requiredDuringSchedulingIgnoredDuringExecution.[N].topologyKey
    string    拓扑标签。先圈定topologyKey指定的范围，然后再选择labelSelector定义的内容，即亲和调度只会在有topologyKey指定的标签节点上调度。
  deployments.[N].template.init_containers.[N].name
    string    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  deployments.[N].template.init_containers.[N].image_url
    string    容器镜像URL
  deployments.[N].template.init_containers.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536
  deployments.[N].template.init_containers.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  deployments.[N].template.init_containers.[N].resources.limits.{*}
    string    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  deployments.[N].template.init_containers.[N].resources.requests.{*}
    string    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  deployments.[N].template.init_containers.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  deployments.[N].template.init_containers.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  deployments.[N].template.init_containers.[N].envs.[N].value_from.secret.name
    string    密钥的名称
  deployments.[N].template.init_containers.[N].envs.[N].value_from.secret.key
    string    密钥的属性名
  deployments.[N].template.init_containers.[N].envs.[N].value_from.configmap.name
    string    配置项的名称
  deployments.[N].template.init_containers.[N].envs.[N].value_from.configmap.key
    string    配置项的属性名
  deployments.[N].template.init_containers.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  deployments.[N].template.init_containers.[N].ports.[N].container_port
    integer    构成一堆映射的容器端口
  deployments.[N].template.init_containers.[N].ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  deployments.[N].template.init_containers.[N].ports.[N].host_ip
    string    对应网卡地址
  deployments.[N].template.init_containers.[N].ports.[N].host_port_range.min_port
    integer    主机端口下限制，1到65535之间的整数
  deployments.[N].template.init_containers.[N].ports.[N].host_port_range.max_port
    integer    主机端口上限值，1到65535之间的整数；max_port需大于min_port
  deployments.[N].template.init_containers.[N].privileged
    boolean    是否启用特权容器,默认值false
  deployments.[N].template.init_containers.[N].run_as_user
    integer    容器运行用户ID，输入范围为0~65534的整数
  deployments.[N].template.init_containers.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  deployments.[N].template.init_containers.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  deployments.[N].template.init_containers.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  deployments.[N].template.init_containers.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  deployments.[N].template.init_containers.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  deployments.[N].template.init_containers.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  deployments.[N].template.init_containers.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  deployments.[N].template.init_containers.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  deployments.[N].template.init_containers.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  deployments.[N].template.init_containers.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  deployments.[N].template.init_containers.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  deployments.[N].template.init_containers.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  deployments.[N].template.init_containers.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  deployments.[N].template.init_containers.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  deployments.[N].template.init_containers.[N].version
    string    容器镜像版本
  deployments.[N].template.init_containers.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  deployments.[N].template.init_containers.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  deployments.[N].template.init_containers.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  deployments.[N].template.init_containers.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  deployments.[N].template.init_containers.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  deployments.[N].template.init_containers.[N].volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  deployments.[N].template.init_containers.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  deployments.[N].template.containers.[N].name
    string    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  deployments.[N].template.containers.[N].image_url
    string    容器镜像URL
  deployments.[N].template.containers.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536
  deployments.[N].template.containers.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  deployments.[N].template.containers.[N].resources.limits.{*}
    string    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  deployments.[N].template.containers.[N].resources.requests.{*}
    string    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  deployments.[N].template.containers.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  deployments.[N].template.containers.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  deployments.[N].template.containers.[N].envs.[N].value_from.secret.name
    string    密钥的名称
  deployments.[N].template.containers.[N].envs.[N].value_from.secret.key
    string    密钥的属性名
  deployments.[N].template.containers.[N].envs.[N].value_from.configmap.name
    string    配置项的名称
  deployments.[N].template.containers.[N].envs.[N].value_from.configmap.key
    string    配置项的属性名
  deployments.[N].template.containers.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  deployments.[N].template.containers.[N].ports.[N].container_port
    integer    构成一堆映射的容器端口
  deployments.[N].template.containers.[N].ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  deployments.[N].template.containers.[N].ports.[N].host_ip
    string    对应网卡地址
  deployments.[N].template.containers.[N].ports.[N].host_port_range.min_port
    integer    主机端口下限制，1到65535之间的整数
  deployments.[N].template.containers.[N].ports.[N].host_port_range.max_port
    integer    主机端口上限值，1到65535之间的整数；max_port需大于min_port
  deployments.[N].template.containers.[N].privileged
    boolean    是否启用特权容器,默认值false
  deployments.[N].template.containers.[N].run_as_user
    integer    容器运行用户ID，输入范围为0~65534的整数
  deployments.[N].template.containers.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  deployments.[N].template.containers.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  deployments.[N].template.containers.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  deployments.[N].template.containers.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  deployments.[N].template.containers.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  deployments.[N].template.containers.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  deployments.[N].template.containers.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  deployments.[N].template.containers.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  deployments.[N].template.containers.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  deployments.[N].template.containers.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  deployments.[N].template.containers.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  deployments.[N].template.containers.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  deployments.[N].template.containers.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  deployments.[N].template.containers.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  deployments.[N].template.containers.[N].version
    string    容器镜像版本
  deployments.[N].template.containers.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  deployments.[N].template.containers.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  deployments.[N].template.containers.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  deployments.[N].template.containers.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  deployments.[N].template.containers.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  deployments.[N].template.containers.[N].volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  deployments.[N].template.containers.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  deployments.[N].state
    string    应用状态，仅包括冻结（FREEZE）、删除中（PENDING_DELETE）、删除失败（DELETE_FAILED），保留字段
  deployments.[N].source_id
    string    预留字段
  deployments.[N].annotations.ring_controller
    string    生成ranktablefile。该参数目前只支持赋值"ascend-1980"。
  deployments.[N].annotations.autonomy_edge_selector
    string    离线自愈功能配置字段，须填写调度的节点组id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "deployments": [
    {
      "api_version": "v3",
      "created_at": "2019-10-10T02:20:40.630Z",
      "description": "this is a test app",
      "group_id": "",
      "id": "3e64d98a-37c5-43a6-9bfe-052b9083e362",
      "name": "app-test",
      "node_ids": [
        "29d20c18-c20c-4a45-a087-42c766fc5d97"
      ],
      "project_id": "bcd83056c918480f8f190844bd425b23",
      "ready_replicas": 1,
      "replicas": 1,
      "source": "userdefine",
      "tags": [
        {
          "key": "app",
          "value": "test"
        }
      ],
      "template": {
        "configs": {
          "host_network": true,
          "host_pid": true,
          "migration": true,
          "restart_policy": "Always",
          "toleration_seconds": 300
        },
        "containers": [
          {
            "args": [
              "-c",
              "sleep 1000"
            ],
            "command": [
              "/bin/bash"
            ],
            "envs": [
              {
                "name": "CERT_PATH",
                "value": "/opt/cert"
              }
            ],
            "image_url": "nginx:latest",
            "liveness_probe": {
              "http_get": {
                "path": "/",
                "port": 80,
                "scheme": "http"
              },
              "initial_delay_seconds": 10,
              "timeout_seconds": 10
            },
            "name": "container-0",
            "npu_type": "",
            "ports": [
              {
                "container_port": 80,
                "host_port": 80
              }
            ],
            "privileged": true,
            "readiness_probe": {
              "http_get": {
                "path": "/",
                "port": 80,
                "scheme": "http"
              },
              "initial_delay_seconds": 10,
              "timeout_seconds": 10
            },
            "resources": {
              "limits": {
                "cpu": "0.25",
                "gpu": "500",
                "memory": "500"
              },
              "requests": {
                "cpu": "0.25",
                "gpu": "500",
                "memory": "500"
              }
            },
            "version": "1.0",
            "volumes": [
              {
                "destination": "/var/IEF",
                "name": "log-volume",
                "read_only": false,
                "source": "/var/IEF",
                "type": "hostPath"
              }
            ]
          }
        ],
        "init_containers": []
      },
      "updated_at": "2019-10-10T02:20:40.630Z"
    }
  ]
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
