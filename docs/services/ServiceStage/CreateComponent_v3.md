# CreateComponent

此API用来在应用中创建组件。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/cas/applications/{{application_id}}/components`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用id
  --name
    required    string    body    -
  --refer_resources.[N].id
    required    string    body    empty id means resource need to be created
  --refer_resources.[N].type
    required    string    body    -
  --replica
    required    integer    body    -
  --runtime_stack.deploy_mode
    required    string    body    -
  --runtime_stack.name
    required    string    body    -
  --runtime_stack.type
    required    string    body    -
  --runtime_stack.version
    required    string    body    -
  --source.kind
    required    string    body    -
  --version
    required    string    body    -
  --affinity.az.[N]
    optional    array<string>    body    -
  --affinity.component.[N].displayName
    optional    string    body    -
  --affinity.component.[N].name
    optional    string    body    -
  --affinity.node.[N]
    optional    array<string>    body    -
  --anti_affinity.az.[N]
    optional    array<string>    body    -
  --anti_affinity.component.[N].displayName
    optional    string    body    -
  --anti_affinity.component.[N].name
    optional    string    body    -
  --anti_affinity.node.[N]
    optional    array<string>    body    -
  --build.parameters.artifact_namespace
    optional    string    body    -
  --build.parameters.build_cmd
    optional    string    body    -
  --build.parameters.cluster_id
    optional    string    body    -
  --build.parameters.dockerfile_path
    optional    string    body    -
  --build.parameters.environment_id
    optional    string    body    构建环境，选择其中的k8s集群进行构建
  --build.parameters.node_label_selector.{*}
    optional    string    body    -
  --command.args.[N]
    optional    array<string>    body    -
  --command.command.[N]
    optional    array<string>    body    -
  --custom_metric.dimensions
    optional    string    body    监控维度，例如"cpu_usage,mem_usage"
  --custom_metric.path
    optional    string    body    采集路径，例如/metrics
  --custom_metric.port
    optional    integer    body    采集端口，例如9090
  --deploy_strategy.gray_release.deployment_mode
    optional    integer    body    类型1（使用应用网关、微服务引擎）、类型3（注册到微服务中心）、类型4（对接ELB独享型）、类型6（对接ELB共享型）
  --deploy_strategy.gray_release.first_batch_replica
    optional    integer    body    首批灰度实例数量(replica_surge_mode为金丝雀类型时需要配置)
  --deploy_strategy.gray_release.first_batch_weight
    optional    integer    body    灰度流量比例(type为WEIGHT时配置)
  --deploy_strategy.gray_release.remaining_batch
    optional    integer    body    剩余实例部署批次(replica_surge_mode为金丝雀类型时需要配置)
  --deploy_strategy.gray_release.replica_surge_mode
    optional    string    body    灰度实例新增模式:MIRROR为蓝绿，EXTRA为金丝雀（先增后减），NOSURGE为金丝雀（先减后增）
  --deploy_strategy.gray_release.rule_match_mode
    optional    string    body    all满足所有条件，any满足任意条件(type为CONTENT时配置)
  --deploy_strategy.gray_release.rules.[N].condition
    optional    string    body    equal相等，match匹配，in枚举
  --deploy_strategy.gray_release.rules.[N].key
    optional    string    body    参数名称
  --deploy_strategy.gray_release.rules.[N].type
    optional    string    body    匹配类型
  --deploy_strategy.gray_release.rules.[N].value
    optional    string    body    条件值
  --deploy_strategy.gray_release.type
    optional    string    body    灰度策略:WEIGHT为基于流量比例，CONTENT为基于内容
  --deploy_strategy.rolling_release.batches
    optional    integer    body    -
  --deploy_strategy.type
    optional    string    body    -
  --description
    optional    string    body    -
  --environment_id
    optional    string    body    -
  --envs.[N].name
    optional    string    body    -
  --envs.[N].value
    optional    string    body    -
  --envs.[N].value_from.key
    optional    string    body    configmap或者secret的key
  --envs.[N].value_from.name
    optional    string    body    configmap或者secret的名字
  --envs.[N].value_from.optional
    optional    boolean    body    configmap或者secret或者他们的key是否必须存在
  --envs.[N].value_from.reference_type
    optional    string    body    -
  --external_accesses.[N].address
    optional    string    body    -
  --external_accesses.[N].forward_port
    optional    integer    body    -
  --external_accesses.[N].protocol
    optional    string    body    -
  --jvm_opts
    optional    string    body    jvm参数
  --labels.[N].key
    optional    string    body    -
  --labels.[N].value
    optional    string    body    -
  --limit_cpu
    optional    number    body    单位为Core
  --limit_memory
    optional    number    body    单位为GiB
  --liveness_probe.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --liveness_probe.delay
    optional    integer    body    表示启动后多久开始探测
  --liveness_probe.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --liveness_probe.path
    optional    string    body    type为http类型时生效。请求路径。
  --liveness_probe.port
    optional    integer    body    type为http和tcp类型时生效。
  --liveness_probe.scheme
    optional    string    body    type为http类型时生效
  --liveness_probe.timeout
    optional    integer    body    表示探测超时时间
  --liveness_probe.type
    optional    string    body    -
  --logs.[N].host_extend_path
    optional    string    body    主机扩展路径
  --logs.[N].host_path
    optional    string    body    挂载的主机路径
  --logs.[N].log_path
    optional    string    body    容器中日志路径
  --logs.[N].rotate
    optional    string    body    日志转储周期
  --mesher.port
    optional    integer    body    -
  --post_start.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --post_start.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --post_start.path
    optional    string    body    type为http类型时生效。请求路径。
  --post_start.port
    optional    integer    body    type为http类型时生效。
  --post_start.scheme
    optional    string    body    type为http类型时生效
  --post_start.type
    optional    string    body    -
  --pre_stop.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --pre_stop.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --pre_stop.path
    optional    string    body    type为http类型时生效。请求路径。
  --pre_stop.port
    optional    integer    body    type为http类型时生效。
  --pre_stop.scheme
    optional    string    body    type为http类型时生效
  --pre_stop.type
    optional    string    body    -
  --readiness_probe.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --readiness_probe.delay
    optional    integer    body    表示启动后多久开始探测
  --readiness_probe.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --readiness_probe.path
    optional    string    body    type为http类型时生效。请求路径。
  --readiness_probe.port
    optional    integer    body    type为http和tcp类型时生效。
  --readiness_probe.scheme
    optional    string    body    type为http类型时生效
  --readiness_probe.timeout
    optional    integer    body    表示探测超时时间
  --readiness_probe.type
    optional    string    body    -
  --refer_resources.[N].parameters.namespace
    optional    string    body    for cce resource type. default namespace is default.
  --request_cpu
    optional    number    body    单位为Core
  --request_memory
    optional    number    body    单位为GiB
  --source.auth
    optional    string    body    -
  --source.repo_auth
    optional    string    body    -
  --source.repo_namespace
    optional    string    body    -
  --source.repo_ref
    optional    string    body    -
  --source.repo_type
    optional    string    body    -
  --source.repo_url
    optional    string    body    -
  --source.storage
    optional    string    body    -
  --source.url
    optional    string    body    -
  --source.version
    optional    string    body    软件包版本
  --source.web_url
    optional    string    body    -
  --storages.[N].mounts.[N].path
    optional    string    body    挂载路径
  --storages.[N].mounts.[N].read_only
    optional    boolean    body    是否只读
  --storages.[N].mounts.[N].sub_path
    optional    string    body    挂载路径的子路径
  --storages.[N].name
    optional    string    body    存储盘的名字
  --storages.[N].parameters.default_mode
    optional    integer    body    挂载的权限，十进制格式，如384
  --storages.[N].parameters.medium
    optional    string    body    适用于EmptyDir类型的存储。不传参数为默认的磁盘介质，传参为memory则开启内存存储。
  --storages.[N].parameters.name
    optional    string    body    配置项、密钥或者PVC的名字， 适用于ConfigMap、Secret和PersistentVolumeClaim的存储类型
  --storages.[N].parameters.path
    optional    string    body    主机路径， 适用于HostPath的存储类型
  --storages.[N].type
    optional    string    body    -
  --swimlane_id
    optional    string    body    泳道id
  --timezone
    optional    string    body    指定组件运行的时区，比如Asia/Shanghai
  --tomcat_opts.server_xml
    optional    string    body    -
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage CreateComponent/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage CreateComponent/v3 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "affinity": {
      "az": [
        {}
      ],
      "component": [
        {
          "displayName": "string",
          "name": "string"
        }
      ],
      "node": [
        {}
      ]
    },
    "anti_affinity": {
      "az": [
        {}
      ],
      "component": [
        {
          "displayName": "string",
          "name": "string"
        }
      ],
      "node": [
        {}
      ]
    },
    "build": {
      "parameters": {
        "artifact_namespace": "string",
        "build_cmd": "string",
        "cluster_id": "string",
        "dockerfile_path": "string",
        "environment_id": "string",
        "node_label_selector": {
          "{*}": "value"
        }
      }
    },
    "command": {
      "args": [
        {}
      ],
      "command": [
        {}
      ]
    },
    "custom_metric": {
      "dimensions": "string",
      "path": "string",
      "port": 0
    },
    "deploy_strategy": {
      "gray_release": {
        "deployment_mode": 1,
        "first_batch_replica": 0,
        "first_batch_weight": 0,
        "remaining_batch": 0,
        "replica_surge_mode": "MIRROR",
        "rule_match_mode": "all",
        "rules": [
          {
            "condition": "equal",
            "key": "string",
            "type": "header",
            "value": "string"
          }
        ],
        "type": "WEIGHT"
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
    "external_accesses": [
      {
        "address": "string",
        "forward_port": 0,
        "protocol": "http"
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
        {}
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
    "post_start": {
      "command": [
        {}
      ],
      "host": "string",
      "path": "string",
      "port": 0,
      "scheme": "HTTP",
      "type": "http"
    },
    "pre_stop": {
      "command": [
        {}
      ],
      "host": "string",
      "path": "string",
      "port": 0,
      "scheme": "HTTP",
      "type": "http"
    },
    "readiness_probe": {
      "command": [
        {}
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
    "swimlane_id": "string",
    "timezone": "string",
    "tomcat_opts": {
      "server_xml": "string"
    },
    "version": "string"
  },
  "path": {
    "application_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage CreateComponent/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  component_id
    string    组件id
  job_id
    string    任务id
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "component_id": "string",
  "job_id": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_detail": "string",
  "error_message": "error message",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
