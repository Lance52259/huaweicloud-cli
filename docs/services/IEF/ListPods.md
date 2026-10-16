# ListPods

查询应用实例列表

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/edgemgr/pods`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --deployment_id
    optional    string    query    指定应用部署ID查询应用实例，可选，
    与node_id、group_id、deployment_ids四选一
  --deployment_ids
    optional    string    query    指定应用部署ID列表查询应用实例，多个ID使用逗号分隔，可选，
    与node_id、group_id、deployment_id四选一
  --group_id
    optional    string    query    指定节点组查询应用实例，可选，与node_id、deployment_id、deployment_ids四选一
  --limit
    optional    integer    query    查询返回记录的数量限制
  --node_id
    optional    string    query    指定节点查询应用实例，可选，
    与group_id、deployment_id、deployment_ids四选一
  --offset
    optional    integer    query    偏移量，表示查询该偏移量后面的记录
  --plugin_instance_name
    optional    string    query    指定插件实例名称查询对应的应用实例列表，可选
```

## 请求示例

1. 执行 `hcloud IEF ListPods --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListPods --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "deployment_id": "value",
    "deployment_ids": "value",
    "group_id": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "plugin_instance_name": "value"
  }
}
```

```bash
hcloud IEF ListPods --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    应用实例总数
  pods.[N].id
    string    应用实例uuid
  pods.[N].name
    string    应用实例名称
  pods.[N].configs.host_network
    boolean    应用实例是否启用主机网络，不启用则使用端口映射，默认值false
  pods.[N].configs.host_pid
    boolean    应用实例是否与主机共PID命名空间，默认值false
  pods.[N].configs.migration
    boolean    应用实例故障是否迁移，指定节点组部署时必选，默认值false
  pods.[N].configs.restart_policy
    string    应用实例重启策略，可选值Always、OnFailure、Never
  pods.[N].configs.toleration_seconds
    integer    应用实例故障容忍时间，容忍时间到达后迁移应用实例，只在指定节点组部署时生效
  pods.[N].configs.dns_policy
    string    应用实例DNS策略，可选值Default、ClusterFirst、ClusterFirstWithHostNet，默认为Default。应用实例启用主机网络时只能选填Default、ClusterFirstWithHostNet，不启用主机网络时只能选填Default、ClusterFirst
  pods.[N].init_containers.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536
  pods.[N].init_containers.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  pods.[N].init_containers.[N].name
    string    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  pods.[N].init_containers.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  pods.[N].init_containers.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  pods.[N].init_containers.[N].image_url
    string    容器镜像URL
  pods.[N].init_containers.[N].version
    string    容器镜像版本
  pods.[N].init_containers.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  pods.[N].init_containers.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  pods.[N].init_containers.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  pods.[N].init_containers.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  pods.[N].init_containers.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  pods.[N].init_containers.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  pods.[N].init_containers.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  pods.[N].init_containers.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  pods.[N].init_containers.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  pods.[N].init_containers.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  pods.[N].init_containers.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  pods.[N].init_containers.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  pods.[N].init_containers.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  pods.[N].init_containers.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  pods.[N].init_containers.[N].ports.[N].container_port
    integer    构成一堆映射的容器端口
  pods.[N].init_containers.[N].ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  pods.[N].init_containers.[N].ports.[N].host_ip
    string    对应网卡地址
  pods.[N].init_containers.[N].resources.limits.{*}
    string    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  pods.[N].init_containers.[N].resources.requests.{*}
    string    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  pods.[N].init_containers.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  pods.[N].init_containers.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  pods.[N].init_containers.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  pods.[N].init_containers.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  pods.[N].init_containers.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  pods.[N].init_containers.[N].volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  pods.[N].init_containers.[N].restarts
    integer    容器重启次数
  pods.[N].init_containers.[N].message
    string    容器故障详情
  pods.[N].init_containers.[N].reason
    string    容器故障原因
  pods.[N].init_containers.[N].is_ready
    string    健康检查结果
  pods.[N].init_containers.[N].privileged
    boolean    是否启用特权容器，默认值false
  pods.[N].init_containers.[N].container_id
    string    容器ID
  pods.[N].init_containers.[N].state
    string    容器状态
  pods.[N].init_containers.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 不填表示为D310类型。
  pods.[N].containers.[N].args.[N]
    array<string>    容器启动参数，字符总长度最大为65536
  pods.[N].containers.[N].command.[N]
    array<string>    容器启动命令，字符总长度最大为65536。
    command支持使用数组定义多条命令，但在IEF控制台界面只会显示第一条命令。
  pods.[N].containers.[N].name
    string    容器名称，只允许英文小写字母、数字、中划线，最大长度32， 英文小写字母或数字开头和结尾
  pods.[N].containers.[N].envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  pods.[N].containers.[N].envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  pods.[N].containers.[N].image_url
    string    容器镜像URL
  pods.[N].containers.[N].version
    string    容器镜像版本
  pods.[N].containers.[N].liveness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  pods.[N].containers.[N].liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  pods.[N].containers.[N].liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  pods.[N].containers.[N].liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  pods.[N].containers.[N].liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  pods.[N].containers.[N].liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  pods.[N].containers.[N].liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  pods.[N].containers.[N].readiness_probe.exec.command
    string    探针执行命令，最大长度10240个字符
  pods.[N].containers.[N].readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  pods.[N].containers.[N].readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  pods.[N].containers.[N].readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  pods.[N].containers.[N].readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  pods.[N].containers.[N].readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  pods.[N].containers.[N].readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  pods.[N].containers.[N].ports.[N].container_port
    integer    构成一堆映射的容器端口
  pods.[N].containers.[N].ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  pods.[N].containers.[N].ports.[N].host_ip
    string    对应网卡地址
  pods.[N].containers.[N].resources.limits.{*}
    string    - 允许容器使用的最大资源，key值支持填写：cpu, memory, gpu, npu。
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  pods.[N].containers.[N].resources.requests.{*}
    string    - 容器需要使用的最小资源，key值支持填写：cpu, memory, gpu, npu
    - 申请NPU资源时可填写指定的NPU芯片类型，支持填写：D310、D310B。注意：key值填写为npu时，默认使用npu_type字段指定的芯片类型。如果npu_type字段为空，默认使用D310芯片类型。
  pods.[N].containers.[N].volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  pods.[N].containers.[N].volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  pods.[N].containers.[N].volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  pods.[N].containers.[N].volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  pods.[N].containers.[N].volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  pods.[N].containers.[N].volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  pods.[N].containers.[N].restarts
    integer    容器重启次数
  pods.[N].containers.[N].message
    string    容器故障详情
  pods.[N].containers.[N].reason
    string    容器故障原因
  pods.[N].containers.[N].is_ready
    string    健康检查结果
  pods.[N].containers.[N].privileged
    boolean    是否启用特权容器，默认值false
  pods.[N].containers.[N].container_id
    string    容器ID
  pods.[N].containers.[N].state
    string    容器状态
  pods.[N].containers.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 不填表示为D310类型。
  pods.[N].node_id
    string    应用实例所在节点
  pods.[N].deployment_id
    string    应用ID
  pods.[N].project_id
    string    项目ID
  pods.[N].reason
    string    应用实例故障原因
  pods.[N].message
    string    应用实例故障详情
  pods.[N].created_at
    string    应用实例创建时间
  pods.[N].state
    string    应用实例状态：
    - RUNNING：实例运行中
    - PENDING：实例等待创建
    - SUCCEEDED：实例执行成功
    - FAILED：实例运行失败
    - CREATE_FAIL：实例创建失败
    - TERMINATING：实例终止中
    - PENDING_DELETE：实例等待删除
    - DELETE_FAILED：实例删除失败
    - FREEZE：实例冻结
    - UNKNOWN：实例状态未知
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "pods": [
    {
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
          "message": "",
          "name": "container-0",
          "npu_type": "",
          "ports": [
            {
              "container_port": 80,
              "host_port": 80
            }
          ],
          "readiness_probe": {
            "http_get": {
              "path": "/",
              "port": 80,
              "scheme": "http"
            },
            "initial_delay_seconds": 10,
            "timeout_seconds": 10
          },
          "reason": "",
          "resources": {
            "limits": {
              "cpu": 0.25,
              "gpu": 500,
              "memory": 500
            },
            "requests": {
              "cpu": 0.25,
              "gpu": 500,
              "memory": 500
            }
          },
          "restarts": 0,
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
      "created_at": "2019-10-10T02:24:02.325Z",
      "id": "3e64d98a-37c5-43a6-9bfe-052b9083e362",
      "message": "",
      "name": "app-test-69f9dc4b67-wfwn6",
      "node_id": "bcd83056c918480f8f190844bd425b23",
      "project_id": "bcd83056c918480f8f190844bd425b23",
      "reason": "",
      "state": "RUNNING"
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
