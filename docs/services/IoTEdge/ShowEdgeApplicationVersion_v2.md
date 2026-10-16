# ShowEdgeApplicationVersion

查询应用版本详情

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/edge-apps/{{edge_app_id}}/versions/{{version}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_app_id
    required    string    path    应用ID，应用唯一。
  --version
    required    string    path    应用版本,应用内版本唯一。
```

## 请求示例

```bash
hcloud IoTEdge ShowEdgeApplicationVersion/v2 --cli-profile=profileName --project_id=value --edge_app_id=value --version=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

```json
{
  "arch": [
    "string"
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
