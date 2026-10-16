# ShowDeploymentPods

获取用户实例列表。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/pods`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    集群ID，查询部署在该节点组的应用列表，和node_id不可同时请求
  --deployment_id
    optional    string    query    应用部署ID
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --node_id
    optional    string    query    节点ID，查询部署在该节点下的应用列表，和cluster_id不可同时请求
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --provider
    optional    string    query    平台提供者，分别为hilens及ief。当为hilens时，请求部署在hilens平台的相关数据
  --workspace_id
    optional    string    query    工作空间ID，默认为注册账号/子账号的default工作空间。主账号默认ID为0，子账号默认空间id为该子账号user_id
```

## 请求示例

1. 执行 `hcloud HiLens ShowDeploymentPods/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ShowDeploymentPods/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "deployment_id": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "provider": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud HiLens ShowDeploymentPods/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    pod总个数
  pods.[N].configs.host_network
    boolean    应用实例是否启用主机网络，不启用则使用端口映射,默认值false
  pods.[N].configs.host_pid
    boolean    应用实例是否与主机共PID命名空间,默认值false
  pods.[N].configs.migration
    boolean    应用实例故障是否迁移,指定节点组部署时必选，默认值false
  pods.[N].configs.restart_policy
    string    应用实例重启策略,可选值Always、OnFailure、Never
  pods.[N].configs.toleration_seconds
    integer    应用实例故障容忍时间,容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  pods.[N].reason
    string    部署失败的原因
  pods.[N].host_ip
    string    对应网卡地址
  pods.[N].created_at
    string    创建时间
  pods.[N].cluster_id
    string    集群ID
  pods.[N].updated_at
    string    更新时间
  pods.[N].project_id
    string    项目ID
  pods.[N].name
    string    实例名字
  pods.[N].id
    string    实例ID
  pods.[N].deployment_id
    string    部署ID
  pods.[N].affinity.node_affinity.[N].key
    string    规则的标签
  pods.[N].affinity.node_affinity.[N].operator
    string    操作符，取值如下：
    In：标签值需要在values的列表中
    NotIn：标签的值不在某个列表中
    Exists：某个标签存在
    DoesNotExist：某个标签不存在
    Gt：标签的值大于某个值（字符串比较）
     Lt：标签的值小于某个值（字符串比较）
  pods.[N].affinity.node_affinity.[N].values.[N]
    array<string>    一组标签值。 如果运算符为In或NotIn，则值数组必须非空。 如果运算符为Exists 或DoesNotExist，则值数组必须为空。 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数
  pods.[N].affinity.pod_affinity.[N].key
    string    规则的标签
  pods.[N].affinity.pod_affinity.[N].operator
    string    操作符，取值如下：
    In：标签值需要在values的列表中
    NotIn：标签的值不在某个列表中
    Exists：某个标签存在
    DoesNotExist：某个标签不存在
    Gt：标签的值大于某个值（字符串比较）
     Lt：标签的值小于某个值（字符串比较）
  pods.[N].affinity.pod_affinity.[N].values.[N]
    array<string>    一组标签值。 如果运算符为In或NotIn，则值数组必须非空。 如果运算符为Exists 或DoesNotExist，则值数组必须为空。 如果运算符是Gt或Lt，则值数组必须具有单个元素，该元素将被解释为整数
  pods.[N].apps.[N].app_order_id
    string    app应用的订单ID，技能来源是市场时，如果不填，则自动选择默认订单。
  pods.[N].apps.[N].app_url
    string    app应用的地址，可以是镜像地址或者OBS地址
  pods.[N].apps.[N].channel_limit
    integer    路数限制，添加作业的时候，摄像头和VCN的最大路数不超过该值，范围是0到1000
  pods.[N].apps.[N].channel_upper_limit
    integer    用户可以指定的路数限制上限，范围是0到1000
  pods.[N].apps.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536，不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  pods.[N].apps.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。 command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  pods.[N].apps.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  pods.[N].apps.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  pods.[N].apps.[N].envs.[N].value_from.configmap.key
    string    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  pods.[N].apps.[N].envs.[N].value_from.configmap.name
    string    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  pods.[N].apps.[N].envs.[N].value_from.secret.name
    string    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  pods.[N].apps.[N].envs.[N].value_from.secret.key
    string    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  pods.[N].apps.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  pods.[N].apps.[N].is_modelbox
    boolean    是否是modelbox镜像
  pods.[N].apps.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  pods.[N].apps.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  pods.[N].apps.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  pods.[N].apps.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  pods.[N].apps.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  pods.[N].apps.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  pods.[N].apps.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  pods.[N].apps.[N].msgs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  pods.[N].apps.[N].msgs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  pods.[N].apps.[N].msgs.[N].value_from.configmap.key
    string    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  pods.[N].apps.[N].msgs.[N].value_from.configmap.name
    string    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  pods.[N].apps.[N].msgs.[N].value_from.secret.name
    string    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  pods.[N].apps.[N].msgs.[N].value_from.secret.key
    string    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  pods.[N].apps.[N].msgs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  pods.[N].apps.[N].name
    string    应用名字，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾。该名称同时对应技能名称，当不传订单id的时候，默认通过该名称和版本号version字段，选择指定技能版本，进行部署，并选择可用的订单（默认订单优先）扣除份额。
  pods.[N].apps.[N].npu_type
    string    npu类型，支持D310类型和D910类型。D310表示D310类型。
    
    D910表示D910类型。不填表示为D310类型
  pods.[N].apps.[N].ports.[N].container_port
    integer    容器端口,1到65535之间的整数
  pods.[N].apps.[N].ports.[N].host_ip
    string    对应主机网卡地址，形如192.168.0.1
  pods.[N].apps.[N].ports.[N].host_port
    integer    主机端口,1到65535之间的整数，与主机端口范围二选一
  pods.[N].apps.[N].ports.[N].host_port_range.max_port
    integer    主机端口上限值,1到65535之间的整数；max_port需大于min_port
  pods.[N].apps.[N].ports.[N].host_port_range.min_port
    integer    主机端口下限制,1到65535之间的整数
  pods.[N].apps.[N].privileged
    boolean    是否启用特权容器,默认值false
  pods.[N].apps.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  pods.[N].apps.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  pods.[N].apps.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  pods.[N].apps.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  pods.[N].apps.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  pods.[N].apps.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  pods.[N].apps.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  pods.[N].apps.[N].resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  pods.[N].apps.[N].resources.limits.gpu
    string    gpu数量，值在0到1000
  pods.[N].apps.[N].resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  pods.[N].apps.[N].resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  pods.[N].apps.[N].resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  pods.[N].apps.[N].resources.requests.gpu
    string    gpu数量，值在0到1000
  pods.[N].apps.[N].resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  pods.[N].apps.[N].resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  pods.[N].apps.[N].version
    string    版本号，长度不操作128，支持大小写数字，下划线，点，中划线
  pods.[N].apps.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  pods.[N].apps.[N].volumes.[N].key
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  pods.[N].apps.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  pods.[N].apps.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  pods.[N].apps.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  pods.[N].apps.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  pods.[N].apps.[N].start_resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  pods.[N].apps.[N].start_resources.limits.gpu
    string    gpu数量，值在0到1000
  pods.[N].apps.[N].start_resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  pods.[N].apps.[N].start_resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  pods.[N].apps.[N].start_resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  pods.[N].apps.[N].start_resources.requests.gpu
    string    gpu数量，值在0到1000
  pods.[N].apps.[N].start_resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  pods.[N].apps.[N].start_resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  pods.[N].apps.[N].channel_resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  pods.[N].apps.[N].channel_resources.limits.gpu
    string    gpu数量，值在0到1000
  pods.[N].apps.[N].channel_resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  pods.[N].apps.[N].channel_resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  pods.[N].apps.[N].channel_resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  pods.[N].apps.[N].channel_resources.requests.gpu
    string    gpu数量，值在0到1000
  pods.[N].apps.[N].channel_resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  pods.[N].apps.[N].channel_resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  pods.[N].apps.[N].skill_project_id
    string    技能管理ID，技能来源source是skill的时候，需要传入该ID
  pods.[N].node_id
    string    节点ID
  pods.[N].status
    string    状态，状态包括，Pending，表示挂起，Running表示pod已经被调到到某节点，Succeeded表示Pod已经被成功终止，Failed表示左右容器都已终止，Unkonwn表示无法取得Pod状态
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "pods": [
    {
      "affinity": null,
      "apps": [
        {
          "app_id": "hilens-41f6382c44b94d8abaea5129a54121b0",
          "app_order_id": "702786922fc74954818e549383306d30",
          "app_url": "https://hilens-skill.obs.cn-north-7.ulanqab.huawei.com/test-rpm/1.0.0/skill/mask_det-rk-1.0.0-1.aarch64.rpm",
          "args": [],
          "command": [],
          "envs": [],
          "is_modelbox": false,
          "msgs": [],
          "name": "test-rpm",
          "ports": [],
          "privileged": false,
          "resources": {
            "limits": {
              "cpu": "0.25",
              "memory": "128"
            },
            "requests": {}
          },
          "version": "1.0.0",
          "volumes": []
        }
      ],
      "cluster_id": null,
      "configs": {
        "host_network": false,
        "host_pid": false,
        "migration": false,
        "restart_policy": "Always",
        "toleration_seconds": 0
      },
      "created_at": "2021-12-08 19:09:27 GMT+08:00",
      "deployment_id": "hilens-413a558214814d249d43988cc1f788b6",
      "host_ip": "192.168.2.111",
      "id": "hilens-12312312313_test-rpm_0",
      "name": "12312312313_test-rpm_0",
      "node_id": "hilens-8977fd2811464c1bb19eeb1939142841",
      "project_id": "fff47e1722f94c4e98531bae56821372",
      "reason": "open /home/hilens/apps/test-rpm-hilens-41f6382c44b94d8abaea5129a54121b0/packages/base64_decoder.toml: no such file or directory",
      "status": "Failed",
      "updated_at": "2021-12-08 20:26:20 GMT+08:00"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
