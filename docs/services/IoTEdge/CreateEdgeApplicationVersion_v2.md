# CreateEdgeApplicationVersion

创建应用版本

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-apps/{{edge_app_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_app_id
    required    string    path    应用ID，应用唯一。
  --arch
    required    object    body    架构（x86_64|arm32|arm64）,示例：["x86_64"]
  --container_settings.image_url
    required    string    body    镜像存储地址
  --version
    required    string    body    应用版本
  --args
    optional    object    body    启动参数
  --command
    optional    object    body    启动命令
  --container_settings.configs.container_port_list.[N].container_port
    optional    integer    body    构成一对映射的容器端口
  --container_settings.configs.container_port_list.[N].host_ip
    optional    string    body    对应网卡地址
  --container_settings.configs.container_port_list.[N].host_port
    optional    integer    body    构成一对映射的物理机对应网卡端口
  --container_settings.configs.host_network
    optional    boolean    body    是否使用主机网络模式
  --container_settings.configs.privileged
    optional    boolean    body    开启容器特权模式
  --container_settings.configs.restart_policy
    optional    string    body    重启策略，容器执行健康检查后失败后的策略
  --container_settings.envs
    optional    object    body    环境变量
  --container_settings.ext_devices.[N].cgroup_permissions
    optional    string    body    只读，默认MRW
  --container_settings.ext_devices.[N].destination
    optional    string    body    卷挂载路径
  --container_settings.ext_devices.[N].source
    optional    string    body    源路径
  --container_settings.npu_type
    optional    string    body    NPU类型
  --container_settings.resources.limits.cpu
    optional    number    body    cpu个数
  --container_settings.resources.limits.gpu
    optional    number    body    gpu内存大小，单位为M
  --container_settings.resources.limits.memory
    optional    number    body    内存大小
  --container_settings.resources.limits.npu
    optional    number    body    使用npu加速卡个数
  --container_settings.resources.requests.cpu
    optional    number    body    cpu个数
  --container_settings.resources.requests.gpu
    optional    number    body    gpu内存大小，单位为M
  --container_settings.resources.requests.memory
    optional    number    body    内存大小
  --container_settings.resources.requests.npu
    optional    number    body    使用npu加速卡个数
  --container_settings.vnpu_template
    optional    string    body    NPU算力切分模板，可在对应芯片的机器上通过npu-smi info -t template-info命令查询其详细信息
  --container_settings.volumes.[N].destination
    optional    string    body    卷挂载路径
  --container_settings.volumes.[N].name
    optional    string    body    卷名称
  --container_settings.volumes.[N].read_only
    optional    boolean    body    只读，默认只读
  --container_settings.volumes.[N].source
    optional    string    body    源路径
  --container_settings.volumes.[N].type
    optional    string    body    挂载类型
  --deploy_multi_instance
    optional    boolean    body    是否允许部署多实例
  --deploy_type
    optional    string    body    应用部署类型，分为docker容器部署类型和process进程部署类型，兼容之前数据，此字段可以为空，为空情况为docker类型
  --description
    optional    string    body    应用描述
  --inputs
    optional    object    body    应用输入路由
  --liveness_probe.exec_command
    optional    string    body    执行探测的命令行命令
  --liveness_probe.failure_threshold
    optional    integer    body    失败多少次算不健康
  --liveness_probe.http_get.host
    optional    string    body    主机地址
  --liveness_probe.http_get.path
    optional    string    body    请求路径
  --liveness_probe.http_get.port
    optional    integer    body    端口
  --liveness_probe.http_get.scheme
    optional    string    body    协议类型
  --liveness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测
  --liveness_probe.period_seconds
    optional    integer    body    检查周期
  --liveness_probe.tcp_socket.port
    optional    integer    body    端口
  --liveness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间
  --outputs
    optional    object    body    应用输出路由端点
  --pre_upgrade_probe.interval
    optional    integer    body    轮询间隔
  --pre_upgrade_probe.path
    optional    string    body    请求路径
  --pre_upgrade_probe.port
    optional    integer    body    端口
  --pre_upgrade_probe.protocol
    optional    string    body    协议类型
  --pre_upgrade_probe.timeout_config.failure_threshold
    optional    integer    body    失败阈值
  --pre_upgrade_probe.timeout_config.timeout
    optional    integer    body    超时时间
  --readiness_probe.exec_command
    optional    string    body    执行探测的命令行命令
  --readiness_probe.failure_threshold
    optional    integer    body    失败多少次算不健康
  --readiness_probe.http_get.host
    optional    string    body    主机地址
  --readiness_probe.http_get.path
    optional    string    body    请求路径
  --readiness_probe.http_get.port
    optional    integer    body    端口
  --readiness_probe.http_get.scheme
    optional    string    body    协议类型
  --readiness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测
  --readiness_probe.period_seconds
    optional    integer    body    检查周期
  --readiness_probe.tcp_socket.port
    optional    integer    body    端口
  --readiness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间
  --sdk_version
    optional    string    body    应用集成的边缘SDK版本
  --services
    optional    object    body    应用实现的服务列表
  --supplier
    optional    string    body    驱动厂商
  --tpl_id
    optional    string    body    模板id
```

## 请求示例

1. 执行 `hcloud IoTEdge CreateEdgeApplicationVersion/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateEdgeApplicationVersion/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "arch": "value",
    "args": "value",
    "command": "value",
    "container_settings": {
      "configs": {
        "container_port_list": [
          {
            "container_port": 1,
            "host_ip": "value",
            "host_port": 1
          }
        ],
        "host_network": true,
        "privileged": true,
        "restart_policy": "value"
      },
      "envs": "value",
      "ext_devices": [
        {
          "cgroup_permissions": "value",
          "destination": "value",
          "source": "value"
        }
      ],
      "image_url": "value",
      "npu_type": "value",
      "resources": {
        "limits": {
          "cpu": 1,
          "gpu": 1,
          "memory": 1,
          "npu": 1
        },
        "requests": {
          "cpu": 1,
          "gpu": 1,
          "memory": 1,
          "npu": 1
        }
      },
      "vnpu_template": "value",
      "volumes": [
        {
          "destination": "value",
          "name": "value",
          "read_only": true,
          "source": "value",
          "type": "value"
        }
      ]
    },
    "deploy_multi_instance": true,
    "deploy_type": "value",
    "description": "value",
    "inputs": "value",
    "liveness_probe": {
      "exec_command": "value",
      "failure_threshold": 1,
      "http_get": {
        "host": "value",
        "path": "value",
        "port": 1,
        "scheme": "value"
      },
      "initial_delay_seconds": 1,
      "period_seconds": 1,
      "tcp_socket": {
        "port": 1
      },
      "timeout_seconds": 1
    },
    "outputs": "value",
    "pre_upgrade_probe": {
      "interval": 1,
      "path": "value",
      "port": 1,
      "protocol": "value",
      "timeout_config": {
        "failure_threshold": 1,
        "timeout": 1
      }
    },
    "readiness_probe": {
      "exec_command": "value",
      "failure_threshold": 1,
      "http_get": {
        "host": "value",
        "path": "value",
        "port": 1,
        "scheme": "value"
      },
      "initial_delay_seconds": 1,
      "period_seconds": 1,
      "tcp_socket": {
        "port": 1
      },
      "timeout_seconds": 1
    },
    "sdk_version": "value",
    "services": "value",
    "supplier": "value",
    "tpl_id": "value",
    "version": "value"
  },
  "path": {
    "edge_app_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IoTEdge CreateEdgeApplicationVersion/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  edge_app_id
    string    应用ID
  name
    string    应用名称
  deploy_type
    string    部署类型docker|process
  deploy_multi_instance
    boolean    是否允许部署多实例
  version
    string    应用版本
  sdk_version
    string    应用集成的边缘SDK版本
  description
    string    应用描述
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
  state
    string    应用版本状态
  liveness_probe.exec_command
    string    执行探测的命令行命令
  liveness_probe.tcp_socket.port
    integer    端口
  liveness_probe.http_get.path
    string    请求路径
  liveness_probe.http_get.port
    integer    端口
  liveness_probe.http_get.host
    string    主机地址
  liveness_probe.http_get.scheme
    string    协议类型
  liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测
  liveness_probe.timeout_seconds
    integer    表示探测超时时间
  liveness_probe.period_seconds
    integer    检查周期
  liveness_probe.failure_threshold
    integer    失败多少次算不健康
  readiness_probe.exec_command
    string    执行探测的命令行命令
  readiness_probe.tcp_socket.port
    integer    端口
  readiness_probe.http_get.path
    string    请求路径
  readiness_probe.http_get.port
    integer    端口
  readiness_probe.http_get.host
    string    主机地址
  readiness_probe.http_get.scheme
    string    协议类型
  readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测
  readiness_probe.timeout_seconds
    integer    表示探测超时时间
  readiness_probe.period_seconds
    integer    检查周期
  readiness_probe.failure_threshold
    integer    失败多少次算不健康
  arch.[N]
    array<string>    架构
  command.[N]
    array<string>    启动命令
  args.[N]
    array<string>    启动参数
  container_settings.configs.privileged
    boolean    开启容器特权模式
  container_settings.configs.host_network
    boolean    是否使用主机网络模式
  container_settings.configs.restart_policy
    string    重启策略，容器执行健康检查后失败后的策略
  container_settings.configs.container_port_list.[N].container_port
    integer    构成一对映射的容器端口
  container_settings.configs.container_port_list.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  container_settings.configs.container_port_list.[N].host_ip
    string    对应网卡地址
  container_settings.image_url
    string    镜像存储地址
  container_settings.envs
    object    环境变量
  container_settings.volumes.[N].name
    string    卷名称
  container_settings.volumes.[N].type
    string    挂载类型
  container_settings.volumes.[N].source
    string    源路径
  container_settings.volumes.[N].destination
    string    卷挂载路径
  container_settings.volumes.[N].read_only
    boolean    只读，默认只读
  container_settings.npu_type
    string    NPU类型
  container_settings.vnpu_template
    string    NPU算力切分模板，可在对应芯片的机器上通过npu-smi info -t template-info命令查询其详细信息
  container_settings.resources.limits.cpu
    number    cpu个数
  container_settings.resources.limits.memory
    number    内存大小
  container_settings.resources.limits.gpu
    number    gpu内存大小，单位为M
  container_settings.resources.limits.npu
    number    使用npu加速卡个数
  container_settings.resources.requests.cpu
    number    cpu个数
  container_settings.resources.requests.memory
    number    内存大小
  container_settings.resources.requests.gpu
    number    gpu内存大小，单位为M
  container_settings.resources.requests.npu
    number    使用npu加速卡个数
  container_settings.ext_devices.[N].source
    string    源路径
  container_settings.ext_devices.[N].destination
    string    卷挂载路径
  container_settings.ext_devices.[N].cgroup_permissions
    string    只读，默认MRW
  outputs.[N]
    array<string>    应用输出路由端点
  inputs.[N]
    array<string>    应用输入路由
  services.[N]
    array<string>    应用实现的服务列表
  publish_time
    string    发布时间
  off_shelf_time
    string    下线时间
  supplier
    string    驱动厂商
  tpl_id
    string    模板id
  pre_upgrade_probe.port
    integer    端口
  pre_upgrade_probe.path
    string    请求路径
  pre_upgrade_probe.interval
    integer    轮询间隔
  pre_upgrade_probe.protocol
    string    协议类型
  pre_upgrade_probe.timeout_config.timeout
    integer    超时时间
  pre_upgrade_probe.timeout_config.failure_threshold
    integer    失败阈值
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "arch": [
    "x86_64"
  ],
  "args": [
    "string"
  ],
  "command": [
    "string"
  ],
  "container_settings": {
    "configs": {
      "container_port_list": [
        {
          "container_port": 65535,
          "host_ip": "string",
          "host_port": 65535
        }
      ],
      "host_network": true,
      "privileged": false,
      "restart_policy": "string"
    },
    "envs": {},
    "ext_devices": [
      {
        "cgroup_permissions": "string",
        "destination": "string",
        "source": "string"
      }
    ],
    "image_url": "string",
    "resources": {
      "limits": {
        "cpu": 1000,
        "gpu": 1024000,
        "memory": 1024000,
        "npu": 1000
      },
      "requests": {
        "cpu": 1000,
        "gpu": 1024000,
        "memory": 1024000,
        "npu": 1000
      }
    },
    "volumes": [
      {
        "destination": "string",
        "name": "string",
        "read_only": true,
        "source": "string",
        "type": "string"
      }
    ]
  },
  "create_time": "string",
  "deploy_multi_instance": false,
  "deploy_type": "string",
  "description": "string",
  "edge_app_id": "string",
  "inputs": [
    "string"
  ],
  "liveness_probe": {
    "exec_command": "string",
    "failure_threshold": 3,
    "http_get": {
      "host": "string",
      "path": "string",
      "port": 65535,
      "scheme": "HTTP"
    },
    "initial_delay_seconds": 3600,
    "period_seconds": 30,
    "tcp_socket": {
      "port": 65535
    },
    "timeout_seconds": 3600
  },
  "name": "string",
  "off_shelf_time": "2020-05-28T11:31:29.740Z",
  "outputs": [
    "string"
  ],
  "publish_time": "2020-05-28T11:31:29.740Z",
  "readiness_probe": {
    "exec_command": "string",
    "failure_threshold": 3,
    "http_get": {
      "host": "string",
      "path": "string",
      "port": 65535,
      "scheme": "HTTP"
    },
    "initial_delay_seconds": 3600,
    "period_seconds": 30,
    "tcp_socket": {
      "port": 65535
    },
    "timeout_seconds": 3600
  },
  "sdk_version": "string",
  "services": [
    "string"
  ],
  "state": "DRAFT",
  "supplier": "华为",
  "tpl_id": "sys_general_opcua",
  "update_time": "string",
  "version": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
