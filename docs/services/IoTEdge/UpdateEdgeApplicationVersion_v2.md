# UpdateEdgeApplicationVersion

修改应用版本

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-apps/{{edge_app_id}}/versions/{{version}}`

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
  --arch
    optional    object    body    架构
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
  --container_settings.image_url
    optional    string    body    镜像存储地址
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
    optional    string    body    部署类型docker|process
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
  --tpl_id
    optional    string    body    模板id
```

## 请求示例

1. 执行 `hcloud IoTEdge UpdateEdgeApplicationVersion/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateEdgeApplicationVersion/v2 --skeleton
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
    "tpl_id": "value"
  },
  "path": {
    "edge_app_id": "value",
    "project_id": "value",
    "version": "value"
  }
}
```

```bash
hcloud IoTEdge UpdateEdgeApplicationVersion/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  version
    string    应用名称
  sdk_version
    string    应用集成的边缘SDK版本
  description
    string    应用描述
  deploy_type
    string    部署类型docker|process
  deploy_multi_instance
    boolean    是否允许部署多实例
  create_time
    string    创建时间
  update_time
    string    最后一次修改时间
  state
    string    应用版本状态
  arch.[N]
    array<string>    架构
  publish_time
    string    发布时间
  off_shelf_time
    string    下线时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "arch": [
    "string"
  ],
  "create_time": "2020-05-28T11:31:29.740Z",
  "deploy_multi_instance": false,
  "deploy_type": "string",
  "description": "this is a test app",
  "edge_app_id": "test-app",
  "name": "string",
  "off_shelf_time": "2020-05-28T11:31:29.740Z",
  "publish_time": "2020-05-28T11:31:29.740Z",
  "sdk_version": "string",
  "state": "PUBLISHED",
  "update_time": "2020-05-28T11:31:29.740Z",
  "version": "1.0.0"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
