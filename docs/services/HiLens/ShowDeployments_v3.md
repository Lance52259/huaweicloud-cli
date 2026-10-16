# ShowDeployments

获取部署列表。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/deployments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --cluster_id
    optional    string    query    集群ID，查询部署在该节点组的应用列表，和node_id不可同时请求
  --limit
    optional    integer    query    每页显示的条目数量, 最大 100，默认值 10
  --name
    optional    string    query    部署名称(支持模糊匹配)
  --node_id
    optional    string    query    节点ID，查询部署在该节点下的应用列表，和cluster_id不可同时请求
  --offset
    optional    integer    query    查询的起始位置, 默认值 0
  --provider
    optional    string    query    平台提供者，分别为hilens及ief。当为hilens时，请求部署在hilens平台的相关数据
  --sort
    optional    string    query    查询结果排序，如按照创建时间降序排序为created_at:desc，升序排序为created_at:asc
```

## 请求示例

1. 执行 `hcloud HiLens ShowDeployments/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ShowDeployments/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "cluster_id": "value",
    "limit": 1,
    "name": "value",
    "node_id": "value",
    "offset": 1,
    "provider": "value",
    "sort": "value"
  }
}
```

```bash
hcloud HiLens ShowDeployments/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    部署的全部数量
  deployments.[N].template.configs.host_network
    boolean    应用实例是否启用主机网络，不启用则使用端口映射,默认值false
  deployments.[N].template.configs.host_pid
    boolean    应用实例是否与主机共PID命名空间,默认值false
  deployments.[N].template.configs.migration
    boolean    应用实例故障是否迁移,指定节点组部署时必选，默认值false
  deployments.[N].template.configs.restart_policy
    string    应用实例重启策略,可选值Always、OnFailure、Never
  deployments.[N].template.configs.toleration_seconds
    integer    应用实例故障容忍时间,容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  deployments.[N].template.apps.[N].app_order_id
    string    app应用的订单ID，技能来源是市场时，如果不填，则自动选择默认订单。
  deployments.[N].template.apps.[N].app_url
    string    app应用的地址，可以是镜像地址或者OBS地址
  deployments.[N].template.apps.[N].channel_limit
    integer    路数限制，添加作业的时候，摄像头和VCN的最大路数不超过该值，范围是0到1000
  deployments.[N].template.apps.[N].channel_upper_limit
    integer    用户可以指定的路数限制上限，范围是0到1000
  deployments.[N].template.apps.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536，不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  deployments.[N].template.apps.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。 command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。不允许^#~^$|%&*<>()'"\[\]{}]等特殊字符
  deployments.[N].template.apps.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  deployments.[N].template.apps.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  deployments.[N].template.apps.[N].envs.[N].value_from.configmap.key
    string    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  deployments.[N].template.apps.[N].envs.[N].value_from.configmap.name
    string    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  deployments.[N].template.apps.[N].envs.[N].value_from.secret.name
    string    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  deployments.[N].template.apps.[N].envs.[N].value_from.secret.key
    string    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  deployments.[N].template.apps.[N].envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  deployments.[N].template.apps.[N].is_modelbox
    boolean    是否是modelbox镜像
  deployments.[N].template.apps.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  deployments.[N].template.apps.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  deployments.[N].template.apps.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  deployments.[N].template.apps.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  deployments.[N].template.apps.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  deployments.[N].template.apps.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  deployments.[N].template.apps.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  deployments.[N].template.apps.[N].msgs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  deployments.[N].template.apps.[N].msgs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用
  deployments.[N].template.apps.[N].msgs.[N].value_from.configmap.key
    string    配置项的名称，以英文字母或中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1到63个字符。
  deployments.[N].template.apps.[N].msgs.[N].value_from.configmap.name
    string    配置项的属性名，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位。
  deployments.[N].template.apps.[N].msgs.[N].value_from.secret.name
    string    密钥的名称，以英文小写字母开头，由中文字符，英文字母，数字，下划线和中划线组成，不能以中划线结尾，长度4-64位
  deployments.[N].template.apps.[N].msgs.[N].value_from.secret.key
    string    密钥的属性名，以英文字母和中划线开头，由英文字母、数字、点号、中划线和下划线组成，长度1-63位
  deployments.[N].template.apps.[N].msgs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。value、value_from和field_path必须三选一使用
  deployments.[N].template.apps.[N].name
    string    应用名字，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾。该名称同时对应技能名称，当不传订单id的时候，默认通过该名称和版本号version字段，选择指定技能版本，进行部署，并选择可用的订单（默认订单优先）扣除份额。
  deployments.[N].template.apps.[N].npu_type
    string    npu类型，支持D310类型和D910类型。D310表示D310类型。
    
    D910表示D910类型。不填表示为D310类型
  deployments.[N].template.apps.[N].ports.[N].container_port
    integer    容器端口,1到65535之间的整数
  deployments.[N].template.apps.[N].ports.[N].host_ip
    string    对应主机网卡地址，形如192.168.0.1
  deployments.[N].template.apps.[N].ports.[N].host_port
    integer    主机端口,1到65535之间的整数，与主机端口范围二选一
  deployments.[N].template.apps.[N].ports.[N].host_port_range.max_port
    integer    主机端口上限值,1到65535之间的整数；max_port需大于min_port
  deployments.[N].template.apps.[N].ports.[N].host_port_range.min_port
    integer    主机端口下限制,1到65535之间的整数
  deployments.[N].template.apps.[N].privileged
    boolean    是否启用特权容器,默认值false
  deployments.[N].template.apps.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符。不允许^#~^$|%&*<>()'"[]{}这些特殊字符
  deployments.[N].template.apps.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  deployments.[N].template.apps.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  deployments.[N].template.apps.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  deployments.[N].template.apps.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  deployments.[N].template.apps.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  deployments.[N].template.apps.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  deployments.[N].template.apps.[N].resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  deployments.[N].template.apps.[N].resources.limits.gpu
    string    gpu数量，值在0到1000
  deployments.[N].template.apps.[N].resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  deployments.[N].template.apps.[N].resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  deployments.[N].template.apps.[N].resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  deployments.[N].template.apps.[N].resources.requests.gpu
    string    gpu数量，值在0到1000
  deployments.[N].template.apps.[N].resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  deployments.[N].template.apps.[N].resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  deployments.[N].template.apps.[N].version
    string    版本号，长度不操作128，支持大小写数字，下划线，点，中划线
  deployments.[N].template.apps.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  deployments.[N].template.apps.[N].volumes.[N].key
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  deployments.[N].template.apps.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  deployments.[N].template.apps.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  deployments.[N].template.apps.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  deployments.[N].template.apps.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  deployments.[N].template.apps.[N].start_resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  deployments.[N].template.apps.[N].start_resources.limits.gpu
    string    gpu数量，值在0到1000
  deployments.[N].template.apps.[N].start_resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  deployments.[N].template.apps.[N].start_resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  deployments.[N].template.apps.[N].start_resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  deployments.[N].template.apps.[N].start_resources.requests.gpu
    string    gpu数量，值在0到1000
  deployments.[N].template.apps.[N].start_resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  deployments.[N].template.apps.[N].start_resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  deployments.[N].template.apps.[N].channel_resources.limits.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  deployments.[N].template.apps.[N].channel_resources.limits.gpu
    string    gpu数量，值在0到1000
  deployments.[N].template.apps.[N].channel_resources.limits.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  deployments.[N].template.apps.[N].channel_resources.limits.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  deployments.[N].template.apps.[N].channel_resources.requests.cpu
    string    cpu数量，字符串所对应的数值在0.01到1000之间
  deployments.[N].template.apps.[N].channel_resources.requests.gpu
    string    gpu数量，值在0到1000
  deployments.[N].template.apps.[N].channel_resources.requests.memory
    string    内存数量，如果是资源限制，其值范围在4到1024000之间，否则在0.01到1024000之间
  deployments.[N].template.apps.[N].channel_resources.requests.npu
    string    npu数量，字符串所对应的数值在0.到1000之间
  deployments.[N].template.apps.[N].skill_project_id
    string    技能管理ID，技能来源source是skill的时候，需要传入该ID
  deployments.[N].reason
    string    部署成功失败的理由
  deployments.[N].ready_replicas
    integer    已经就绪的实例节点数
  deployments.[N].replicas
    integer    实例节点节点数
  deployments.[N].description
    string    应用部署描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  deployments.[N].created_at
    string    创建时间
  deployments.[N].source
    string    应用部署来源: HiLens市场(hlm) or aigallery(aig) or 自定义(userdefined)
  deployments.[N].api_version
    string    应用部署版本
  deployments.[N].node_ids.[N]
    array<string>    应用部署的指定节点，与clouster_id二选一
  deployments.[N].cluster_id
    string    应用部署的集群ID，与node_id二选一
  deployments.[N].updated_at
    string    更新时间
  deployments.[N].project_id
    string    项目ID
  deployments.[N].name
    string    部署名称
  deployments.[N].id
    string    部署ID
  deployments.[N].state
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
  deployments.[N].node_num
    integer    部署的节点数，最小为1，集群部署也为1
  deployments.[N].result.[N].node_id
    string    部署的节点ID
  deployments.[N].result.[N].error_message
    string    部署到该节点失败时，返回的错误信息
  deployments.[N].result.[N].error_code
    string    部署到该节点失败时，返回的错误码
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "deployments": [
    {
      "api_version": null,
      "cluster_id": null,
      "created_at": "2022-01-13 16:56:27 GMT+08:00",
      "description": null,
      "id": "hilens-849c8575bc2a401c8cd7a979d999c8ef",
      "name": "food-detection",
      "node_ids": [
        "hilens-ddafe05724364df7bcd1f5e1f9971793"
      ],
      "project_id": "fff47e1722f94c4e98531bae56821372",
      "ready_replicas": 0,
      "reason": null,
      "replicas": 1,
      "source": "userdefined",
      "state": "RUNNING",
      "template": {
        "apps": [
          {
            "app_id": "hilens-54773fbbeedf4335a34182395d8286f3",
            "app_url": "https://xiafei-test.obs.cn-north-7.ulanqab.huawei.com/rk_rpm/food_detection-rk-1.0.5-1.aarch64.rpm",
            "args": [],
            "command": [],
            "envs": [],
            "is_modelbox": false,
            "msgs": [],
            "name": "food-detection-skill",
            "ports": [],
            "privileged": false,
            "resources": {
              "limits": {
                "cpu": "0.25",
                "memory": "128"
              },
              "requests": {}
            },
            "version": "1.0.5",
            "volumes": []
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
      "updated_at": "2022-01-13 16:56:27 GMT+08:00"
    }
  ]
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
