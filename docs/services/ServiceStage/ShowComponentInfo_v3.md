# ShowComponentInfo

通过组件ID获取组件信息。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
  --component_id
    required    string    path    组件id
  --expect_fields
    optional    string    query    特殊字段
```

## 请求示例

```bash
hcloud ServiceStage ShowComponentInfo/v3 --cli-profile=profileName --project_id=value --application_id=value --component_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  affinity
    string    -
  affinity.az
    array    -
  affinity.component
    array    -
  affinity.component.displayName
    string    -
  affinity.component.name
    string    -
  affinity.node
    array    -
  anti_affinity
    string    -
  anti_affinity.az
    array    -
  anti_affinity.component
    array    -
  anti_affinity.component.displayName
    string    -
  anti_affinity.component.name
    string    -
  anti_affinity.node
    array    -
  application_id
    string    -
  build
    string    -
  build.parameters
    object    -
  build.parameters.artifact_namespace
    string    -
  build.parameters.build_cmd
    string    -
  build.parameters.cluster_id
    string    -
  build.parameters.dockerfile_path
    string    -
  build.parameters.environment_id
    string    构建环境，选择其中的k8s集群进行构建
  build.parameters.node_label_selector
    object    -
  build.parameters.node_label_selector.{*}
    string    -
  command
    string    -
  command.args
    array    -
  command.command
    array    -
  custom_metric
    object    -
  custom_metric.dimensions
    string    监控维度，例如"cpu_usage,mem_usage"
  custom_metric.path
    string    采集路径，例如/metrics
  custom_metric.port
    integer    采集端口，例如9090
  deploy_strategy
    string    -
  deploy_strategy.gray_release
    object    -
  deploy_strategy.gray_release.deployment_mode
    integer    类型1（使用应用网关、微服务引擎）、类型3（注册到微服务中心）、类型4（对接ELB独享型）、类型6（对接ELB共享型）
  deploy_strategy.gray_release.first_batch_replica
    integer    首批灰度实例数量(replica_surge_mode为金丝雀类型时需要配置)
  deploy_strategy.gray_release.first_batch_weight
    integer    灰度流量比例(type为WEIGHT时配置)
  deploy_strategy.gray_release.remaining_batch
    integer    剩余实例部署批次(replica_surge_mode为金丝雀类型时需要配置)
  deploy_strategy.gray_release.replica_surge_mode
    string    灰度实例新增模式:MIRROR为蓝绿，EXTRA为金丝雀（先增后减），NOSURGE为金丝雀（先减后增）
  deploy_strategy.gray_release.rule_match_mode
    string    all满足所有条件，any满足任意条件(type为CONTENT时配置)
  deploy_strategy.gray_release.rules
    array    灰度匹配规则(type为CONTENT时配置)
  deploy_strategy.gray_release.rules.condition
    string    equal相等，match匹配，in枚举
  deploy_strategy.gray_release.rules.key
    string    参数名称
  deploy_strategy.gray_release.rules.type
    string    匹配类型
  deploy_strategy.gray_release.rules.value
    string    条件值
  deploy_strategy.gray_release.type
    string    灰度策略:WEIGHT为基于流量比例，CONTENT为基于内容
  deploy_strategy.rolling_release
    object    -
  deploy_strategy.rolling_release.batches
    integer    -
  deploy_strategy.type
    string    -
  description
    string    -
  environment_id
    string    -
  envs
    array    -
  envs.name
    string    -
  envs.value
    string    -
  envs.value_from
    object    -
  envs.value_from.key
    string    configmap或者secret的key
  envs.value_from.name
    string    configmap或者secret的名字
  envs.value_from.optional
    boolean    configmap或者secret或者他们的key是否必须存在
  envs.value_from.reference_type
    string    -
  jvm_opts
    string    jvm参数
  labels
    array    -
  labels.key
    string    -
  labels.value
    string    -
  limit_cpu
    number    单位为Core
  limit_memory
    number    单位为GiB
  liveness_probe
    string    -
  liveness_probe.command
    array    type为command类型时生效。命令列表
  liveness_probe.delay
    integer    表示启动后多久开始探测
  liveness_probe.host
    string    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  liveness_probe.path
    string    type为http类型时生效。请求路径。
  liveness_probe.port
    integer    type为http和tcp类型时生效。
  liveness_probe.scheme
    string    type为http类型时生效
  liveness_probe.timeout
    integer    表示探测超时时间
  liveness_probe.type
    string    -
  logs
    array    -
  logs.host_extend_path
    string    主机扩展路径
  logs.host_path
    string    挂载的主机路径
  logs.log_path
    string    容器中日志路径
  logs.rotate
    string    日志转储周期
  mesher
    string    -
  mesher.port
    integer    -
  name
    string    -
  post_start
    string    -
  post_start.command
    array    type为command类型时生效。命令列表
  post_start.host
    string    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  post_start.path
    string    type为http类型时生效。请求路径。
  post_start.port
    integer    type为http类型时生效。
  post_start.scheme
    string    type为http类型时生效
  post_start.type
    string    -
  pre_stop
    string    -
  pre_stop.command
    array    type为command类型时生效。命令列表
  pre_stop.host
    string    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  pre_stop.path
    string    type为http类型时生效。请求路径。
  pre_stop.port
    integer    type为http类型时生效。
  pre_stop.scheme
    string    type为http类型时生效
  pre_stop.type
    string    -
  readiness_probe
    string    -
  readiness_probe.command
    array    type为command类型时生效。命令列表
  readiness_probe.delay
    integer    表示启动后多久开始探测
  readiness_probe.host
    string    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  readiness_probe.path
    string    type为http类型时生效。请求路径。
  readiness_probe.port
    integer    type为http和tcp类型时生效。
  readiness_probe.scheme
    string    type为http类型时生效
  readiness_probe.timeout
    integer    表示探测超时时间
  readiness_probe.type
    string    -
  refer_resources
    array    -
  refer_resources.id
    string    empty id means resource need to be created
  refer_resources.parameters
    object    -
  refer_resources.parameters.namespace
    string    for cce resource type. default namespace is default.
  refer_resources.type
    string    -
  replica
    integer    -
  request_cpu
    number    单位为Core
  request_memory
    number    单位为GiB
  runtime_stack
    string    -
  runtime_stack.deploy_mode
    string    -
  runtime_stack.name
    string    -
  runtime_stack.type
    string    -
  runtime_stack.version
    string    -
  source
    string    -
  source.auth
    string    -
  source.kind
    string    -
  source.repo_auth
    string    -
  source.repo_namespace
    string    -
  source.repo_ref
    string    -
  source.repo_type
    string    -
  source.repo_url
    string    -
  source.storage
    string    -
  source.url
    string    -
  source.version
    string    软件包版本
  source.web_url
    string    -
  status
    string    -
  status.artifact
    string    -
  status.artifact.type
    string    虚机类型的均为package，其他一律为iamge
  status.artifact.url
    string    软件包/镜像地址。
  status.available_replica
    integer    -
  status.component_status
    string    -
  status.create_time
    integer    创建时间。
  status.creator
    string    -
  status.fail_detail
    string    -
  status.last_job_id
    string    -
  status.replica
    integer    -
  status.update_time
    integer    修改时间。
  storages
    array    -
  storages.mounts
    array    -
  storages.mounts.path
    string    挂载路径
  storages.mounts.read_only
    boolean    是否只读
  storages.mounts.sub_path
    string    挂载路径的子路径
  storages.name
    string    存储盘的名字
  storages.parameters
    object    -
  storages.parameters.default_mode
    integer    挂载的权限，十进制格式，如384
  storages.parameters.medium
    string    适用于EmptyDir类型的存储。不传参数为默认的磁盘介质，传参为memory则开启内存存储。
  storages.parameters.name
    string    配置项、密钥或者PVC的名字， 适用于ConfigMap、Secret和PersistentVolumeClaim的存储类型
  storages.parameters.path
    string    主机路径， 适用于HostPath的存储类型
  storages.type
    string    -
  swimlane_id
    string    泳道id
  timezone
    string    指定组件运行的时区，比如Asia/Shanghai
  tomcat_opts
    object    -
  tomcat_opts.server_xml
    string    -
  version
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "affinity": {
    "condition": "required",
    "kind": "node",
    "match_expressions": [
      {
        "key": "string",
        "operation": "string",
        "value": "string"
      }
    ],
    "weight": 0
  },
  "anti_affinity": {
    "condition": "required",
    "kind": "node",
    "match_expressions": [
      {
        "key": "string",
        "operation": "string",
        "value": "string"
      }
    ],
    "weight": 0
  },
  "application_id": "string",
  "build": {
    "parameters": {
      "artifact_namespace": "string",
      "build_cmd": "string",
      "cluster_id": "string",
      "dockerfile_path": "string",
      "environment_id": "string",
      "node_label_selector": {
        "additionalProp1": "string",
        "additionalProp2": "string",
        "additionalProp3": "string"
      }
    }
  },
  "command": {
    "args": [
      "string"
    ],
    "command": [
      "string"
    ]
  },
  "custom_metric": {
    "dimensions": "string",
    "path": "string",
    "port": 0
  },
  "deploy_strategy": {
    "gray_release": {
      "deployment_mode": 0,
      "first_batch_replica": 0,
      "first_batch_weight": 0,
      "remaining_batch": 0,
      "type": "weight"
    },
    "rolling_release": {
      "batches": 0
    },
    "type": "OneBatchRelease"
  },
  "description": "string",
  "environment_id": "string",
  "envs": [
    {
      "name": "string",
      "value": "string",
      "value_from": {
        "key": "string",
        "name": "string",
        "optional": true,
        "reference_type": "configMapKey"
      }
    }
  ],
  "jvm_opts": "string",
  "labels": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "limit_cpu": 0,
  "limit_memory": 0,
  "liveness_probe": {
    "command": [
      "string"
    ],
    "delay": 0,
    "host": "string",
    "path": "string",
    "port": 0,
    "scheme": "HTTP",
    "timeout": 0,
    "type": "http"
  },
  "logs": [
    {
      "host_extend_path": "None",
      "host_path": "string",
      "log_path": "string",
      "rotate": "string"
    }
  ],
  "mesher": {
    "port": 0
  },
  "name": "string",
  "pod_labels": [
    {
      "key": "string",
      "value": "string"
    }
  ],
  "post_start": {
    "command": [
      "string"
    ],
    "host": "string",
    "path": "string",
    "port": 0,
    "scheme": "HTTP",
    "type": "http"
  },
  "pre_stop": {
    "command": [
      "string"
    ],
    "host": "string",
    "path": "string",
    "port": 0,
    "scheme": "HTTP",
    "type": "http"
  },
  "readiness_probe": {
    "command": [
      "string"
    ],
    "delay": 0,
    "host": "string",
    "path": "string",
    "port": 0,
    "scheme": "HTTP",
    "timeout": 0,
    "type": "http"
  },
  "refer_resources": [
    {
      "id": "string",
      "parameters": {
        "namespace": "string"
      },
      "type": "vpc"
    }
  ],
  "replica": 0,
  "request_cpu": 0,
  "request_memory": 0,
  "runtime_stack": {
    "deploy_mode": "container",
    "name": "string",
    "type": "string",
    "version": "string"
  },
  "source": {
    "auth": "string",
    "kind": "code",
    "repo_auth": "string",
    "repo_namespace": "string",
    "repo_ref": "string",
    "repo_type": "string",
    "repo_url": "string",
    "storage": "obs",
    "url": "string",
    "version": "string",
    "web_url": "string"
  },
  "status": {
    "available_replica": 1,
    "component_status": "RUNNING",
    "create_time": 12334324534,
    "creator": "user",
    "fail_detail": "cluster_deleted",
    "last_job_id": "xxx",
    "replica": 1,
    "update_time": 22335345345
  },
  "storages": [
    {
      "mounts": [
        {
          "path": "string",
          "read_only": true,
          "sub_path": "string"
        }
      ],
      "name": "string",
      "parameters": {
        "default_mode": 0,
        "medium": "string",
        "name": "string",
        "path": "string"
      },
      "type": "HostPath"
    }
  ],
  "timezone": "string",
  "tomcat_opts": {
    "server_xml": "string"
  },
  "version": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
