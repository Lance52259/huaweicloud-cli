# CreateAppVersions

创建一个应用模板版本

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/apps/{{app_id}}/versions`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --app_id
    required    string    path    应用模板ID
  --version.image_url
    required    string    body    镜像存储地址
  --version.version
    required    string    body    应用版本号
  --version.arch
    optional    string    body    架构
  --version.args.[N]
    optional    array<string>    body    参数
  --version.command.[N]
    optional    array<string>    body    启动命令
  --version.configs.dns_policy
    optional    string    body    应用实例DNS策略，可选值Default、ClusterFirst、ClusterFirstWithHostNet，默认为Default。应用实例启用主机网络时只能选填Default、ClusterFirstWithHostNet，不启用主机网络时只能选填Default、ClusterFirst
  --version.configs.host_network
    optional    boolean    body    默认为true，其中true表示主机网络，而false表示端口映射
  --version.configs.host_pid
    optional    boolean    body    应用实例是否与主机共PID命名空间，默认值false
  --version.configs.ports.[N].container_port
    optional    integer    body    构成一堆映射的容器端口
  --version.configs.ports.[N].host_ip
    optional    string    body    对应网卡地址
  --version.configs.ports.[N].host_port
    optional    integer    body    构成一对映射的物理机对应网卡端口
  --version.configs.privileged
    optional    boolean    body    默认为false，表示是否开启特权模式
  --version.configs.restart_policy
    optional    string    body    应用实例重启模式：
    - Always：当容器终止退出后，总是重启容器
    - Onfailure：容器异常退出（退出码非0）时才重启容器
    - Never：容器终止退出后，不重启容器
  --version.configs.run_as_user
    optional    integer    body    容器运行用户ID，输入范围为0~65534的整数
  --version.envs.[N].field_path
    optional    string    body    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  --version.envs.[N].name
    optional    string    body    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  --version.envs.[N].value
    optional    string    body    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  --version.envs.[N].value_from.configmap.key
    optional    string    body    配置项的属性名
  --version.envs.[N].value_from.configmap.name
    optional    string    body    配置项的名称
  --version.envs.[N].value_from.secret.key
    optional    string    body    密钥的属性名
  --version.envs.[N].value_from.secret.name
    optional    string    body    密钥的名称
  --version.liveness_probe.exec_command
    optional    string    body    执行探测的命令行命令，长度1-10240内的字符串
  --version.liveness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --version.liveness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --version.liveness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --version.liveness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --version.liveness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --version.liveness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --version.npu_type
    optional    string    body    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 不填表示为D310类型。
  --version.readiness_probe.exec_command
    optional    string    body    执行探测的命令行命令，长度1-10240内的字符串
  --version.readiness_probe.http_get.host
    optional    string    body    请求的主机地址，默认为容器IP
  --version.readiness_probe.http_get.path
    optional    string    body    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  --version.readiness_probe.http_get.port
    optional    integer    body    探测的http端口，1到65535之间的整数
  --version.readiness_probe.http_get.scheme
    optional    string    body    协议类型，HTTP或HTTPS，默认HTTP
  --version.readiness_probe.initial_delay_seconds
    optional    integer    body    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  --version.readiness_probe.timeout_seconds
    optional    integer    body    表示探测超时时间，大于0且不大于3600的整数，默认为1
  --version.resources.limits.cpu
    optional    number    body    cpu核数，大于等于0.01，最大1000；请求不需要带单位
  --version.resources.limits.gpu
    optional    number    body    Gpu显存大小，单位兆，大于等于0.01，最大1024000；请求不需要带单位
  --version.resources.limits.memory
    optional    number    body    内存大小，单位兆，大于等于0.01，最大1024000。注意：内存的limits值最小为4；请求不需要带单位
  --version.resources.limits.npu
    optional    integer    body    Npu个数，大于0，最大1000；请求不需要带单位
  --version.resources.requests.cpu
    optional    number    body    cpu核数，大于等于0.01，最大1000；请求不需要带单位
  --version.resources.requests.gpu
    optional    number    body    Gpu显存大小，单位兆，大于等于0.01，最大1024000；请求不需要带单位
  --version.resources.requests.memory
    optional    number    body    内存大小，单位兆，大于等于0.01，最大1024000。注意：内存的limits值最小为4；请求不需要带单位
  --version.resources.requests.npu
    optional    integer    body    Npu个数，大于0，最大1000；请求不需要带单位
  --version.volumes.[N].default_mode
    optional    integer    body    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  --version.volumes.[N].destination
    optional    string    body    卷挂载路径，必须是合法的路径
  --version.volumes.[N].name
    optional    string    body    卷名称，小写字母或数字，最长63个字符
  --version.volumes.[N].read_only
    optional    boolean    body    读写权限，configMap和secret类型只支持读权限
  --version.volumes.[N].source
    optional    string    body    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  --version.volumes.[N].type
    optional    string    body    卷的类型，支持configMap,secret,emptyDir,hostPath
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IEF CreateAppVersions --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateAppVersions --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "version": {
      "arch": "string",
      "args": [
        {}
      ],
      "command": [
        {}
      ],
      "configs": {
        "dns_policy": "string",
        "host_network": true,
        "host_pid": true,
        "ports": [
          {
            "container_port": 0,
            "host_ip": "string",
            "host_port": 0
          }
        ],
        "privileged": true,
        "restart_policy": "string",
        "run_as_user": 0
      },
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
        "exec_command": "string",
        "http_get": {
          "host": "string",
          "path": "string",
          "port": 0,
          "scheme": "string"
        },
        "initial_delay_seconds": 0,
        "timeout_seconds": 0
      },
      "npu_type": "string",
      "readiness_probe": {
        "exec_command": "string",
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
          "cpu": 0,
          "gpu": 0,
          "memory": 0,
          "npu": 0
        },
        "requests": {
          "cpu": 0,
          "gpu": 0,
          "memory": 0,
          "npu": 0
        }
      },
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
  },
  "path": {
    "app_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IEF CreateAppVersions --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  version.id
    string    应用版本ID
  version.version
    string    应用版本号
  version.created_at
    string    创建时间
  version.updated_at
    string    更新时间
    只有更新后才会出现该字段
  version.project_id
    string    项目ID
  version.image_url
    string    镜像存储地址
  version.envs.[N].name
    string    环境变量的key，由大小写字母或下划线开头，由数字、大小写字母、下划线组成，最大长度2048个字符，不允许重复
  version.envs.[N].value
    string    环境变量的value，最大长度20480个字符。value、value_from和field_path必须三选一使用。
  version.envs.[N].value_from.secret.name
    string    密钥的名称
  version.envs.[N].value_from.secret.key
    string    密钥的属性名
  version.envs.[N].value_from.configmap.name
    string    配置项的名称
  version.envs.[N].value_from.configmap.key
    string    配置项的属性名
  version.envs.[N].field_path
    string    该参数目前只支持赋值"status.hostIP"，即引用边缘节点的IP地址作为环境变量。
  version.volumes.[N].name
    string    卷名称，小写字母或数字，最长63个字符
  version.volumes.[N].type
    string    卷的类型，支持configMap,secret,emptyDir,hostPath
  version.volumes.[N].source
    string    卷来源，type为hostPath时输入路径，要求以/开头，后面可包含中划线，反斜杠，下划线，点号，字母，数字； secret时输入secret名称，configMap时输入configMap名称，emptyDir时输入disk或memory
  version.volumes.[N].destination
    string    卷挂载路径，必须是合法的路径
  version.volumes.[N].read_only
    boolean    读写权限，configMap和secret类型只支持读权限
  version.volumes.[N].default_mode
    integer    挂载的文件权限，仅configMap和secret类型生效，填写值为十进制表示的linux文件权限，默认为420（对应权限644）
  version.configs.privileged
    boolean    默认为false，表示是否开启特权模式
  version.configs.run_as_user
    integer    容器运行用户ID，输入范围为0~65534的整数
  version.configs.host_network
    boolean    默认为true，其中true表示主机网络，而false表示端口映射
  version.configs.restart_policy
    string    应用实例重启模式：
    - Always：当容器终止退出后，总是重启容器
    - Onfailure：容器异常退出（退出码非0）时才重启容器
    - Never：容器终止退出后，不重启容器
  version.configs.ports.[N].container_port
    integer    构成一堆映射的容器端口
  version.configs.ports.[N].host_port
    integer    构成一对映射的物理机对应网卡端口
  version.configs.ports.[N].host_ip
    string    对应网卡地址
  version.configs.host_pid
    boolean    应用实例是否与主机共PID命名空间，默认值false
  version.configs.dns_policy
    string    应用实例DNS策略，可选值Default、ClusterFirst、ClusterFirstWithHostNet，默认为Default。应用实例启用主机网络时只能选填Default、ClusterFirstWithHostNet，不启用主机网络时只能选填Default、ClusterFirst
  version.resources.limits.cpu
    number    cpu核数，大于等于0.01，最大1000；请求不需要带单位
  version.resources.limits.memory
    number    内存大小，单位兆，大于等于0.01，最大1024000。注意：内存的limits值最小为4；请求不需要带单位
  version.resources.limits.gpu
    number    Gpu显存大小，单位兆，大于等于0.01，最大1024000；请求不需要带单位
  version.resources.limits.npu
    integer    Npu个数，大于0，最大1000；请求不需要带单位
  version.resources.requests.cpu
    number    cpu核数，大于等于0.01，最大1000；请求不需要带单位
  version.resources.requests.memory
    number    内存大小，单位兆，大于等于0.01，最大1024000。注意：内存的limits值最小为4；请求不需要带单位
  version.resources.requests.gpu
    number    Gpu显存大小，单位兆，大于等于0.01，最大1024000；请求不需要带单位
  version.resources.requests.npu
    integer    Npu个数，大于0，最大1000；请求不需要带单位
  version.arch
    string    架构
  version.command.[N]
    array<string>    启动命令
  version.args.[N]
    array<string>    参数
  version.liveness_probe.exec_command
    string    执行探测的命令行命令，长度1-10240内的字符串
  version.liveness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  version.liveness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  version.liveness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  version.liveness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  version.liveness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  version.liveness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  version.readiness_probe.exec_command
    string    执行探测的命令行命令，长度1-10240内的字符串
  version.readiness_probe.http_get.path
    string    必须要以/开头，构造结果为：协议类型://主机地址:端口路径
  version.readiness_probe.http_get.port
    integer    探测的http端口，1到65535之间的整数
  version.readiness_probe.http_get.host
    string    请求的主机地址，默认为容器IP
  version.readiness_probe.http_get.scheme
    string    协议类型，HTTP或HTTPS，默认HTTP
  version.readiness_probe.initial_delay_seconds
    integer    表示从工作负载启动后从多久开始探测，大于0且不大于3600的整数，默认为10
  version.readiness_probe.timeout_seconds
    integer    表示探测超时时间，大于0且不大于3600的整数，默认为1
  version.npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 不填表示为D310类型。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "version": {
    "configs": {
      "host_network": true,
      "privileged": true,
      "restart_policy": "Always"
    },
    "created_at": "2018-07-16T14:16:28",
    "envs": [
      {
        "name": "key",
        "value": "name"
      }
    ],
    "id": "9537b861-f4e0-40e5-8b79-da842e0d3ea2",
    "image_url": "edge-demo-app:latest",
    "npu_type": "",
    "project_id": "{project_id}",
    "resources": {
      "limits": {
        "cpu": 0.1,
        "gpu": 3.9,
        "memory": 1024
      },
      "requests": {
        "cpu": 0.1,
        "gpu": 3.9,
        "memory": 1024
      }
    },
    "updated_at": null,
    "version": "v2",
    "volumes": [
      {
        "destination": "/tmp0",
        "name": "test",
        "read_only": true,
        "source": "/tmp",
        "type": "hostPath"
      }
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
