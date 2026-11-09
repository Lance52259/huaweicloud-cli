# ChangeInstance

通过此API修改应用组件实例。

- 云服务：ServiceStage（ServiceStage）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/cas/applications/{{application_id}}/components/{{component_id}}/instances/{{instance_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --application_id
    required    string    path    应用ID。
  --component_id
    required    string    path    组件ID。
  --instance_id
    required    string    path    组件实例ID。
  --version
    required    string    body    应用组件版本号，满足版本语义，如1.0.1。
  --artifacts.{*}.auth
    optional    string    body    认证方式，支持iam和none，默认为iam。
  --artifacts.{*}.properties.{*}
    optional    string    body    属性。
  --artifacts.{*}.storage
    optional    string    body    存储方式，支持swr、obs。
  --artifacts.{*}.type
    optional    string    body    类别，虚机部署为package，容器部署为image。
  --artifacts.{*}.url
    optional    string    body    软件包/镜像地址。对于需要使用组件的源码或者软件包自动生成的镜像，格式为“组件名:v${index}”
  --artifacts.{*}.version
    optional    string    body    版本号。
  --configuration.container_spec.containers.[N].env.[N].name
    optional    string    body    环境变量名称。
  --configuration.container_spec.containers.[N].env.[N].value
    optional    string    body    环境变量取值。
  --configuration.container_spec.containers.[N].lifecycle.entrypoint.args.[N]
    optional    array<string>    body    运行参数
  --configuration.container_spec.containers.[N].lifecycle.entrypoint.command.[N]
    optional    array<string>    body    执行命令行
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.command.[N]
    optional    array<string>    body    命令参数，适用于command类型
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.host
    optional    string    body    默认为POD实例的IP地址。也可以自己指定。适用于http类型。
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.path
    optional    string    body    请求url，适用于http类型。
  --configuration.container_spec.containers.[N].lifecycle.post-start.parameters.port
    optional    integer    body    端口号，适用于http类型。
  --configuration.container_spec.containers.[N].lifecycle.post-start.type
    optional    string    body    取值为command或者http。command为执行命令行，http为发送http请求。
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.command.[N]
    optional    array<string>    body    命令参数，适用于command类型
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.host
    optional    string    body    默认为POD实例的IP地址。也可以自己指定。适用于http类型。
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.path
    optional    string    body    请求url，适用于http类型。
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.parameters.port
    optional    integer    body    端口号，适用于http类型。
  --configuration.container_spec.containers.[N].lifecycle.pre-stop.type
    optional    string    body    取值为command或者http。command为执行命令行，http为发送http请求。
  --configuration.container_spec.containers.[N].name
    optional    string    body    容器名称
  --configuration.container_spec.containers.[N].probes.livenessProbe.delay
    optional    integer    body    表示启动后多久开始探测
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.path
    optional    string    body    type为http类型时生效。请求路径。
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.port
    optional    integer    body    type为http和tcp类型时生效。
  --configuration.container_spec.containers.[N].probes.livenessProbe.parameters.scheme
    optional    string    body    type为http类型时生效
  --configuration.container_spec.containers.[N].probes.livenessProbe.timeout
    optional    integer    body    表示探测超时时间
  --configuration.container_spec.containers.[N].probes.livenessProbe.type
    optional    string    body    -
  --configuration.container_spec.containers.[N].probes.readinessProbe.delay
    optional    integer    body    表示启动后多久开始探测
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.path
    optional    string    body    type为http类型时生效。请求路径。
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.port
    optional    integer    body    type为http和tcp类型时生效。
  --configuration.container_spec.containers.[N].probes.readinessProbe.parameters.scheme
    optional    string    body    type为http类型时生效
  --configuration.container_spec.containers.[N].probes.readinessProbe.timeout
    optional    integer    body    表示探测超时时间
  --configuration.container_spec.containers.[N].probes.readinessProbe.type
    optional    string    body    -
  --configuration.container_spec.containers.[N].size.id
    optional    string    body    资源规格，可查询获取所有支持的应用资源规格接口获取系统预定义好的资源规格。
  --configuration.container_spec.containers.[N].storage.[N].mounts.[N].path
    optional    string    body    挂载路径
  --configuration.container_spec.containers.[N].storage.[N].mounts.[N].readOnly
    optional    boolean    body    是否只读
  --configuration.container_spec.containers.[N].storage.[N].mounts.[N].subPath
    optional    string    body    挂载路径的子路径
  --configuration.container_spec.containers.[N].storage.[N].parameters.defaultMode
    optional    integer    body    挂载的权限，十进制格式，如384
  --configuration.container_spec.containers.[N].storage.[N].parameters.medium
    optional    string    body    适用于EmptyDir类型的存储。不传参数为默认的磁盘介质，传参为memory则开启内存存储。
  --configuration.container_spec.containers.[N].storage.[N].parameters.name
    optional    string    body    配置项、密钥或者PVC的名字， 适用于ConfigMap、Secret和PersistentVolumeClaim的存储类型
  --configuration.container_spec.containers.[N].storage.[N].parameters.path
    optional    string    body    主机路径， 适用于HostPath的存储类型
  --configuration.container_spec.containers.[N].storage.[N].type
    optional    string    body    -
  --configuration.container_spec.type
    optional    string    body    工作负载类型。
  --configuration.env.[N].name
    optional    string    body    环境变量名称。
  --configuration.env.[N].value
    optional    string    body    环境变量取值。
  --configuration.lifecycle.entrypoint.args.[N]
    optional    array<string>    body    运行参数
  --configuration.lifecycle.entrypoint.command.[N]
    optional    array<string>    body    执行命令行
  --configuration.lifecycle.post-start.parameters.command.[N]
    optional    array<string>    body    命令参数，适用于command类型
  --configuration.lifecycle.post-start.parameters.host
    optional    string    body    默认为POD实例的IP地址。也可以自己指定。适用于http类型。
  --configuration.lifecycle.post-start.parameters.path
    optional    string    body    请求url，适用于http类型。
  --configuration.lifecycle.post-start.parameters.port
    optional    integer    body    端口号，适用于http类型。
  --configuration.lifecycle.post-start.type
    optional    string    body    取值为command或者http。command为执行命令行，http为发送http请求。
  --configuration.lifecycle.pre-stop.parameters.command.[N]
    optional    array<string>    body    命令参数，适用于command类型
  --configuration.lifecycle.pre-stop.parameters.host
    optional    string    body    默认为POD实例的IP地址。也可以自己指定。适用于http类型。
  --configuration.lifecycle.pre-stop.parameters.path
    optional    string    body    请求url，适用于http类型。
  --configuration.lifecycle.pre-stop.parameters.port
    optional    integer    body    端口号，适用于http类型。
  --configuration.lifecycle.pre-stop.type
    optional    string    body    取值为command或者http。command为执行命令行，http为发送http请求。
  --configuration.probes.livenessProbe.delay
    optional    integer    body    表示启动后多久开始探测
  --configuration.probes.livenessProbe.parameters.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --configuration.probes.livenessProbe.parameters.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --configuration.probes.livenessProbe.parameters.path
    optional    string    body    type为http类型时生效。请求路径。
  --configuration.probes.livenessProbe.parameters.port
    optional    integer    body    type为http和tcp类型时生效。
  --configuration.probes.livenessProbe.parameters.scheme
    optional    string    body    type为http类型时生效
  --configuration.probes.livenessProbe.timeout
    optional    integer    body    表示探测超时时间
  --configuration.probes.livenessProbe.type
    optional    string    body    -
  --configuration.probes.readinessProbe.delay
    optional    integer    body    表示启动后多久开始探测
  --configuration.probes.readinessProbe.parameters.command.[N]
    optional    array<string>    body    type为command类型时生效。命令列表
  --configuration.probes.readinessProbe.parameters.host
    optional    string    body    type为http类型时生效。默认为POD的IP, 可以指定自定义的IP
  --configuration.probes.readinessProbe.parameters.path
    optional    string    body    type为http类型时生效。请求路径。
  --configuration.probes.readinessProbe.parameters.port
    optional    integer    body    type为http和tcp类型时生效。
  --configuration.probes.readinessProbe.parameters.scheme
    optional    string    body    type为http类型时生效
  --configuration.probes.readinessProbe.timeout
    optional    integer    body    表示探测超时时间
  --configuration.probes.readinessProbe.type
    optional    string    body    -
  --configuration.scheduler.affinity.application
    optional    string    body    -
  --configuration.scheduler.affinity.az
    optional    string    body    -
  --configuration.scheduler.affinity.node
    optional    string    body    -
  --configuration.scheduler.anti-affinity.application
    optional    string    body    -
  --configuration.scheduler.anti-affinity.az
    optional    string    body    -
  --configuration.scheduler.anti-affinity.node
    optional    string    body    -
  --configuration.storage.[N].mounts.[N].path
    optional    string    body    挂载路径
  --configuration.storage.[N].mounts.[N].readOnly
    optional    boolean    body    是否只读
  --configuration.storage.[N].mounts.[N].subPath
    optional    string    body    挂载路径的子路径
  --configuration.storage.[N].parameters.defaultMode
    optional    integer    body    挂载的权限，十进制格式，如384
  --configuration.storage.[N].parameters.medium
    optional    string    body    适用于EmptyDir类型的存储。不传参数为默认的磁盘介质，传参为memory则开启内存存储。
  --configuration.storage.[N].parameters.name
    optional    string    body    配置项、密钥或者PVC的名字， 适用于ConfigMap、Secret和PersistentVolumeClaim的存储类型
  --configuration.storage.[N].parameters.path
    optional    string    body    主机路径， 适用于HostPath的存储类型
  --configuration.storage.[N].type
    optional    string    body    -
  --configuration.strategy.upgrade
    optional    string    body    部署策略
  --description
    optional    string    body    描述。
  --external_accesses.[N].address
    optional    string    body    访问地址。
  --external_accesses.[N].create_time
    optional    integer    body    创建时间。
  --external_accesses.[N].forward_port
    optional    integer    body    应用组件进程监听端口
  --external_accesses.[N].id
    optional    string    body    ID。
  --external_accesses.[N].protocol
    optional    string    body    协议。
  --external_accesses.[N].status
    optional    string    body    状态。
  --external_accesses.[N].type
    optional    string    body    类型。
  --external_accesses.[N].update_time
    optional    integer    body    修改时间。
  --flavor_id
    optional    string    body    资源规格。
  --refer_resources.[N].id
    optional    string    body    资源ID。
  --refer_resources.[N].parameters
    optional    object    body    引用资源参数。
  --refer_resources.[N].refer_alias
    optional    string    body    应用别名，dcs时才提供，支持“distributed_session”、“distributed_cache”、“distributed_session, distributed_cache”，
    
    默认值是“distributed_session, distributed_cache”。
  --refer_resources.[N].type
    optional    string    body    资源类型。
    
    基础资源：cce、ecs、as。
    
    可选资源：rds、dcs、elb、cse等其他类型。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ServiceStage ChangeInstance/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ServiceStage ChangeInstance/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "artifacts": {
      "{*}": {
        "auth": "string",
        "properties": {
          "{*}": "value"
        },
        "storage": "swr",
        "type": "image",
        "url": "string",
        "version": "string"
      }
    },
    "configuration": {
      "container_spec": {
        "containers": [
          {
            "env": [
              {
                "name": "string",
                "value": "string"
              }
            ],
            "lifecycle": {
              "entrypoint": {
                "args": [
                  {}
                ],
                "command": [
                  {}
                ]
              },
              "post-start": {
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0
                },
                "type": "string"
              },
              "pre-stop": {
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0
                },
                "type": "string"
              }
            },
            "name": "string",
            "probes": {
              "livenessProbe": {
                "delay": 0,
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0,
                  "scheme": "HTTP"
                },
                "timeout": 0,
                "type": "http"
              },
              "readinessProbe": {
                "delay": 0,
                "parameters": {
                  "command": [
                    {}
                  ],
                  "host": "string",
                  "path": "string",
                  "port": 0,
                  "scheme": "HTTP"
                },
                "timeout": 0,
                "type": "http"
              }
            },
            "size": {
              "id": "string"
            },
            "storage": [
              {
                "mounts": [
                  {
                    "path": "string",
                    "readOnly": true,
                    "subPath": "string"
                  }
                ],
                "parameters": {
                  "defaultMode": 0,
                  "medium": "string",
                  "name": "string",
                  "path": "string"
                },
                "type": "HostPath"
              }
            ]
          }
        ],
        "type": "string"
      },
      "env": [
        {
          "name": "string",
          "value": "string"
        }
      ],
      "lifecycle": {
        "entrypoint": {
          "args": [
            {}
          ],
          "command": [
            {}
          ]
        },
        "post-start": {
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0
          },
          "type": "string"
        },
        "pre-stop": {
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0
          },
          "type": "string"
        }
      },
      "probes": {
        "livenessProbe": {
          "delay": 0,
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0,
            "scheme": "HTTP"
          },
          "timeout": 0,
          "type": "http"
        },
        "readinessProbe": {
          "delay": 0,
          "parameters": {
            "command": [
              {}
            ],
            "host": "string",
            "path": "string",
            "port": 0,
            "scheme": "HTTP"
          },
          "timeout": 0,
          "type": "http"
        }
      },
      "scheduler": {
        "affinity": {
          "application": "string",
          "az": "string",
          "node": "string"
        },
        "anti-affinity": {
          "application": "string",
          "az": "string",
          "node": "string"
        }
      },
      "storage": [
        {
          "mounts": [
            {
              "path": "string",
              "readOnly": true,
              "subPath": "string"
            }
          ],
          "parameters": {
            "defaultMode": 0,
            "medium": "string",
            "name": "string",
            "path": "string"
          },
          "type": "HostPath"
        }
      ],
      "strategy": {
        "upgrade": "string"
      }
    },
    "description": "string",
    "external_accesses": [
      {
        "address": "string",
        "create_time": 0,
        "forward_port": 0,
        "id": "string",
        "protocol": "HTTP",
        "status": "NORMAL",
        "type": "AUTO_GENERATED",
        "update_time": 0
      }
    ],
    "flavor_id": "MICRO-5G:0.5C:1G",
    "refer_resources": [
      {
        "id": "string",
        "parameters": {},
        "refer_alias": "string",
        "type": "security_group"
      }
    ],
    "version": "string"
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ServiceStage ChangeInstance/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    Job ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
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
