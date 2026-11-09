# CreateComponentWithConfiguration

创建、生效配置并部署组件。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cae/applications/{{application_id}}/component-with-configurations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Environment-ID
    required    string    header    环境ID。     
    - 获取环境ID，通过《[云应用引擎API参考](https://support.huaweicloud.com/api-cae/ListEnvironments.html)》的“获取环境列表”章节获取环境信息。    
    - 请求响应成功后在响应体的items数组中的一个元素即为一个环境的信息，其中id字段即是环境ID。
  --X-Enterprise-Project-ID
    optional    string    header    企业项目ID。 
    - 创建环境时，环境会绑定企业项目ID。     
    - 最大长度36字节，带“-”连字符的UUID格式，或者是字符串“0”。    
    - 该字段不传（或传为字符串“0”）时，则查询默认企业项目下的资源。
    
    > 关于企业项目ID的获取及企业项目特性的详细信息，请参见《[企业管理服务用户指南](https://support.huaweicloud.com/usermanual-em/zh-cn_topic_0126101490.html)》。
  --application_id
    required    string    path    应用ID。
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --kind
    required    string    body    API类型，固定值“Component”，该值不可修改。
  --configurations.[N].data.metadata.annotations.{*}
    optional    string    body    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  --configurations.[N].data.spec.advanced.disable_scaledown
    optional    boolean    body    是否禁用自动缩容。
  --configurations.[N].data.spec.advanced.scaledown_rate
    optional    integer    body    缩容步长。
  --configurations.[N].data.spec.advanced.scaledown_stabilization_seconds
    optional    integer    body    缩容冷却时间窗。
  --configurations.[N].data.spec.advanced.scaleup_rate
    optional    integer    body    扩容步长。
  --configurations.[N].data.spec.advanced.scaleup_stabilization_seconds
    optional    integer    body    扩容冷却时间窗。
  --configurations.[N].data.spec.cloud_storage_log_paths.[N].dir_path
    optional    string    body    容器挂载路径。
  --configurations.[N].data.spec.cloud_storage_log_paths.[N].file_name_pattern
    optional    string    body    日志文件名匹配模式。
  --configurations.[N].data.spec.config_center_addr
    optional    string    body    CSE配置中心地址。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  --configurations.[N].data.spec.cse_id
    optional    string    body    CSE引擎ID。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  --configurations.[N].data.spec.envs.{*}
    optional    string    body    环境变量配置。
    常用环境变量如下：
    - TZ: 时区设置，东八区可设置为Asia/Shanghai。
    - LANG: 语言字符集设置，中文UTF8可设置为zh_CN.UTF-8。
  --configurations.[N].data.spec.instrumentation
    optional    string    body    探针注入方式。
    
    ConfigurationItem.type为"apm2"时，配置此参数。
  --configurations.[N].data.spec.ip
    optional    string    body    弹性公网IP，响应体参数，未配置域名时返回此参数。
  --configurations.[N].data.spec.items.[N].access_control.black.[N]
    optional    array<string>    body    黑名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  --configurations.[N].data.spec.items.[N].access_control.white.[N]
    optional    array<string>    body    白名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  --configurations.[N].data.spec.items.[N].domain_names.[N]
    optional    array<string>    body    内网访问方式域名。
  --configurations.[N].data.spec.items.[N].elb_id
    optional    string    body    用户选择的elb的ID。
  --configurations.[N].data.spec.items.[N].metadata.annotations.{*}
    optional    string    body    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  --configurations.[N].data.spec.items.[N].operator
    optional    string    body    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  --configurations.[N].data.spec.items.[N].ports.[N].certificate
    optional    string    body    证书。
  --configurations.[N].data.spec.items.[N].ports.[N].default_certificate
    optional    string    body    默认证书，访问方式配置为转发策略且协议为HTTPS时配置，未配置域名证书对时使用默认证书。
  --configurations.[N].data.spec.items.[N].ports.[N].elb_id
    optional    string    body    用户选择的elb的ID。
  --configurations.[N].data.spec.items.[N].ports.[N].operator
    optional    string    body    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  --configurations.[N].data.spec.items.[N].ports.[N].paths.[N].hostname
    optional    string    body    域名/不填，不填时表示使用IP。
  --configurations.[N].data.spec.items.[N].ports.[N].paths.[N].path
    optional    string    body    URL路径。
  --configurations.[N].data.spec.items.[N].ports.[N].paths.[N].url_match_mode
    optional    string    body    URL路径匹配模式，支持前缀匹配、正则匹配、精准匹配。
  --configurations.[N].data.spec.items.[N].ports.[N].policy
    optional    string    body    安全策略。
  --configurations.[N].data.spec.items.[N].ports.[N].port
    optional    integer    body    访问端口。
  --configurations.[N].data.spec.items.[N].ports.[N].protocol
    optional    string    body    协议，负载均衡支持TCP，负载均衡与路由配置支持HTTP、HTTPS。
  --configurations.[N].data.spec.items.[N].ports.[N].target_port
    optional    integer    body    监听端口。
  --configurations.[N].data.spec.items.[N].ports.[N].uid
    optional    string    body    端口配置的uid。
  --configurations.[N].data.spec.items.[N].private_ip
    optional    string    body    响应体参数，用户选择的elb的私网ip。
  --configurations.[N].data.spec.items.[N].public_ip
    optional    string    body    响应体参数，用户选择的elb的公网ip。
  --configurations.[N].data.spec.items.[N].type
    optional    string    body    访问方式类型。
  --configurations.[N].data.spec.items.[N].uid
    optional    string    body    访问方式的uid。
  --configurations.[N].data.spec.livenessProbe.exec.command.[N]
    optional    array<string>    body    shell语句。
  --configurations.[N].data.spec.livenessProbe.failureThreshold
    optional    integer    body    最大失败次数。
  --configurations.[N].data.spec.livenessProbe.httpGet.path
    optional    string    body    URL路径。
  --configurations.[N].data.spec.livenessProbe.httpGet.port
    optional    integer    body    端口。
  --configurations.[N].data.spec.livenessProbe.httpGet.scheme
    optional    string    body    协议。
  --configurations.[N].data.spec.livenessProbe.initialDelaySeconds
    optional    integer    body    延迟时间，单位为s。
  --configurations.[N].data.spec.livenessProbe.periodSeconds
    optional    integer    body    检测周期，单位为s。
  --configurations.[N].data.spec.livenessProbe.successThreshold
    optional    integer    body    成功阈值。
  --configurations.[N].data.spec.livenessProbe.tcpSocket.port
    optional    integer    body    端口。
  --configurations.[N].data.spec.livenessProbe.timeoutSeconds
    optional    integer    body    超时时间，单位为s。
  --configurations.[N].data.spec.log_paths.[N]
    optional    array<string>    body    自定义本地磁盘日志路径数组。
    
    ConfigurationItem.type为"log"时，配置此参数。
  --configurations.[N].data.spec.max_replica_count
    optional    integer    body    伸缩策略配置最大伸缩个数。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  --configurations.[N].data.spec.metrics.[N]
    optional    array<string>    body    自定义监控指标配置指标名称。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  --configurations.[N].data.spec.min_replica_count
    optional    integer    body    伸缩策略配置最小伸缩个数。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  --configurations.[N].data.spec.path
    optional    string    body    自定义监控指标配置采集路径。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  --configurations.[N].data.spec.port
    optional    integer    body    自定义监控指标配置采集端口。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  --configurations.[N].data.spec.postStart.exec.command.[N]
    optional    array<string>    body    shell语句。
  --configurations.[N].data.spec.preStop.exec.command.[N]
    optional    array<string>    body    shell语句。
  --configurations.[N].data.spec.rds_address
    optional    string    body    RDS数据库地址。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --configurations.[N].data.spec.rds_db_name
    optional    string    body    RDS数据库名称。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --configurations.[N].data.spec.rds_id
    optional    string    body    RDS数据库实例ID。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --configurations.[N].data.spec.rds_password
    optional    string    body    RDS数据库密码。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --configurations.[N].data.spec.rds_port
    optional    string    body    RDS数据库端口。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --configurations.[N].data.spec.rds_username
    optional    string    body    RDS数据库用户名称。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --configurations.[N].data.spec.readinessProbe.exec.command.[N]
    optional    array<string>    body    shell语句。
  --configurations.[N].data.spec.readinessProbe.failureThreshold
    optional    integer    body    最大失败次数。
  --configurations.[N].data.spec.readinessProbe.httpGet.path
    optional    string    body    URL路径。
  --configurations.[N].data.spec.readinessProbe.httpGet.port
    optional    integer    body    端口。
  --configurations.[N].data.spec.readinessProbe.httpGet.scheme
    optional    string    body    协议。
  --configurations.[N].data.spec.readinessProbe.initialDelaySeconds
    optional    integer    body    延迟时间，单位为s。
  --configurations.[N].data.spec.readinessProbe.periodSeconds
    optional    integer    body    检测周期，单位为s。
  --configurations.[N].data.spec.readinessProbe.successThreshold
    optional    integer    body    成功阈值。
  --configurations.[N].data.spec.readinessProbe.tcpSocket.port
    optional    integer    body    端口。
  --configurations.[N].data.spec.readinessProbe.timeoutSeconds
    optional    integer    body    超时时间，单位为s。
  --configurations.[N].data.spec.scale_strategy
    optional    string    body    伸缩策略配置策略类型。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  --configurations.[N].data.spec.service_center_addr
    optional    string    body    CSE服务注册发现地址。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  --configurations.[N].data.spec.startupProbe.exec.command.[N]
    optional    array<string>    body    shell语句。
  --configurations.[N].data.spec.startupProbe.failureThreshold
    optional    integer    body    最大失败次数。
  --configurations.[N].data.spec.startupProbe.httpGet.path
    optional    string    body    URL路径。
  --configurations.[N].data.spec.startupProbe.httpGet.port
    optional    integer    body    端口。
  --configurations.[N].data.spec.startupProbe.httpGet.scheme
    optional    string    body    协议。
  --configurations.[N].data.spec.startupProbe.initialDelaySeconds
    optional    integer    body    延迟时间，单位为s。
  --configurations.[N].data.spec.startupProbe.periodSeconds
    optional    integer    body    检测周期，单位为s。
  --configurations.[N].data.spec.startupProbe.successThreshold
    optional    integer    body    成功阈值。
  --configurations.[N].data.spec.startupProbe.tcpSocket.port
    optional    integer    body    端口。
  --configurations.[N].data.spec.startupProbe.timeoutSeconds
    optional    integer    body    超时时间，单位为s。
  --configurations.[N].data.spec.triggers.[N].metadata.period_type
    optional    string    body    生效周期。
    
    ScaleConfigurationDataTrigger.type为"cron"时，配置此参数。
  --configurations.[N].data.spec.triggers.[N].metadata.schedulers.[N].cron
    optional    string    body    触发时间点，以五位cron表达式表示。
  --configurations.[N].data.spec.triggers.[N].metadata.schedulers.[N].target_replica
    optional    integer    body    要求达到的实例数。
  --configurations.[N].data.spec.triggers.[N].metadata.type
    optional    string    body    数据类型，当前只支持利用率，默认值为Utilization。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  --configurations.[N].data.spec.triggers.[N].metadata.value
    optional    string    body    触发指标的阈值。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  --configurations.[N].data.spec.triggers.[N].type
    optional    string    body    指标类型。
  --configurations.[N].data.spec.volumes.[N].mount_info.[N].access_mode
    optional    string    body    读写权限。
  --configurations.[N].data.spec.volumes.[N].mount_info.[N].path
    optional    string    body    容器挂载路径。
  --configurations.[N].data.spec.volumes.[N].mount_info.[N].sub_path
    optional    string    body    子路径。
  --configurations.[N].data.spec.volumes.[N].resource_name
    optional    string    body    云存储名称。
  --configurations.[N].data.spec.volumes.[N].resource_sub_type
    optional    string    body    云存储子类型。
  --configurations.[N].data.spec.volumes.[N].resource_type
    optional    string    body    云存储类型。
  --configurations.[N].data.spec.volumes.[N].umask
    optional    string    body    设置目录或文件缺省权限，默认值0027，sfs3.0类型的云存储不支持配置此参数。
  --configurations.[N].data.spec.volumes.[N].volume_id
    optional    string    body    云存储ID。
  --configurations.[N].type
    optional    string    body    组件配置类型。
  --metadata.annotations.{*}
    optional    string    body    创建组件请求体附加参数，当前只支持version参数，此参数必填。
  --metadata.name
    optional    string    body    组件名称。
  --spec.build.archive.artifact_namespace
    optional    string    body    产物纳管SWR组织。
  --spec.build.parameters.{*}
    optional    string    body    构建附加参数。
    - base_image：基础镜像地址。
    - build_cmd：自定义构建命令。
    - dockerfile_path：自定义dockerfile文件路径
    - dockerfile_content：自定义dockerfile内容
    - artifact_name: 针对java多模块构建，指定构建后运行的产物，以".jar"结尾。
  --spec.image_url
    optional    string    body    镜像地址。
  --spec.replica
    optional    integer    body    实例个数。
  --spec.resource_limit.cpu_limit
    optional    string    body    cpu限额。
  --spec.resource_limit.memory_limit
    optional    string    body    内存限额。
  --spec.runtime
    optional    string    body    语言/运行时。
  --spec.source.code.auth_name
    optional    string    body    授权名称。
  --spec.source.code.branch
    optional    string    body    分支。
  --spec.source.code.namespace
    optional    string    body    命名空间，需填写命名空间的Base64编码。
  --spec.source.sub_type
    optional    string    body    源子类型。
    - 源类型为code时，子类型表示不同的代码仓库，如DevCloud（CodeArts）、GitLab、GitHub、Gitee、Bitbucket。
    - 源类型为softwarePackage时，子类型表示不同的软件包仓库，如BinObs、BinDevCloud（CodeArts软件发布库）。
  --spec.source.type
    optional    string    body    源类型。
  --spec.source.url
    optional    string    body    url地址。
    - 源类型为image时，url地址为镜像地址。
    - 源类型为code时，url地址为git地址。
    - 源类型为softwarePackage时，url地址为软件包地址。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CAE CreateComponentWithConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE CreateComponentWithConfiguration --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "api_version": "v1",
    "configurations": [
      {
        "data": {
          "metadata": {
            "annotations": {
              "{*}": "value"
            }
          },
          "spec": {
            "advanced": {
              "disable_scaledown": true,
              "scaledown_rate": 0,
              "scaledown_stabilization_seconds": 0,
              "scaleup_rate": 0,
              "scaleup_stabilization_seconds": 0
            },
            "cloud_storage_log_paths": [
              {
                "dir_path": "string",
                "file_name_pattern": "string"
              }
            ],
            "config_center_addr": "string",
            "cse_id": "string",
            "envs": {
              "{*}": "value"
            },
            "instrumentation": "string",
            "ip": "string",
            "items": [
              {
                "access_control": {
                  "black": [
                    {}
                  ],
                  "white": [
                    {}
                  ]
                },
                "domain_names": [
                  {}
                ],
                "elb_id": "string",
                "metadata": {
                  "annotations": {
                    "{*}": "value"
                  }
                },
                "operator": "string",
                "ports": [
                  {
                    "certificate": "string",
                    "default_certificate": "string",
                    "elb_id": "string",
                    "operator": "string",
                    "paths": [
                      {
                        "hostname": "string",
                        "path": "string",
                        "url_match_mode": "STARTS_WITH"
                      }
                    ],
                    "policy": "tls-1-2-strict",
                    "port": 0,
                    "protocol": "TCP",
                    "target_port": 0,
                    "uid": "string"
                  }
                ],
                "private_ip": "string",
                "public_ip": "string",
                "type": "ClusterIP",
                "uid": "string"
              }
            ],
            "livenessProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "path": "string",
                "port": 0,
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "port": 0
              },
              "timeoutSeconds": 0
            },
            "log_paths": [
              {}
            ],
            "max_replica_count": 0,
            "metrics": [
              {}
            ],
            "min_replica_count": 0,
            "path": "string",
            "port": 0,
            "postStart": {
              "exec": {
                "command": [
                  {}
                ]
              }
            },
            "preStop": {
              "exec": {
                "command": [
                  {}
                ]
              }
            },
            "rds_address": "string",
            "rds_db_name": "string",
            "rds_id": "string",
            "rds_password": "string",
            "rds_port": "string",
            "rds_username": "string",
            "readinessProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "path": "string",
                "port": 0,
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "port": 0
              },
              "timeoutSeconds": 0
            },
            "scale_strategy": "metric",
            "service_center_addr": "string",
            "startupProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 0,
              "httpGet": {
                "path": "string",
                "port": 0,
                "scheme": "HTTP"
              },
              "initialDelaySeconds": 0,
              "periodSeconds": 0,
              "successThreshold": 0,
              "tcpSocket": {
                "port": 0
              },
              "timeoutSeconds": 0
            },
            "triggers": [
              {
                "metadata": {
                  "period_type": "day",
                  "schedulers": [
                    {
                      "cron": "string",
                      "target_replica": 0
                    }
                  ],
                  "type": "string",
                  "value": "string"
                },
                "type": "cpu"
              }
            ],
            "volumes": [
              {
                "mount_info": [
                  {
                    "access_mode": "ReadWriteMany",
                    "path": "string",
                    "sub_path": "string"
                  }
                ],
                "resource_name": "string",
                "resource_sub_type": "object_bucket",
                "resource_type": "obs",
                "umask": "string",
                "volume_id": "string"
              }
            ]
          }
        },
        "type": "rds"
      }
    ],
    "kind": "Component",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "name": "string"
    },
    "spec": {
      "build": {
        "archive": {
          "artifact_namespace": "string"
        },
        "parameters": {
          "{*}": "value"
        }
      },
      "image_url": "string",
      "replica": 0,
      "resource_limit": {
        "cpu_limit": "500m",
        "memory_limit": "1Gi"
      },
      "runtime": "Docker",
      "source": {
        "code": {
          "auth_name": "string",
          "branch": "string",
          "namespace": "string"
        },
        "sub_type": "BinObs",
        "type": "image",
        "url": "string"
      }
    }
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
hcloud CAE CreateComponentWithConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“Component”，该值不可修改。
  metadata.id
    string    组件ID。
  metadata.name
    string    组件名称。
  metadata.annotations.{*}
    string    组件附加属性。
    - log_group_id：LTS日志组的ID。
    - log_stream_id：LTS日志流的ID。
    - version：组件版本。
  metadata.created_at
    string    创建时间。
  metadata.updated_at
    string    更新时间。
  spec.runtime
    string    语言/运行时。
  spec.env_id
    string    环境ID。
  spec.replica
    integer    实例个数。
  spec.source.code.auth_name
    string    授权名称。
  spec.source.code.branch
    string    分支。
  spec.source.code.namespace
    string    命名空间，需填写命名空间的Base64编码。
  spec.source.type
    string    源类型。
  spec.source.sub_type
    string    源子类型。
    - 源类型为code时，子类型表示不同的代码仓库，如DevCloud（CodeArts）、GitLab、GitHub、Gitee、Bitbucket。
    - 源类型为softwarePackage时，子类型表示不同的软件包仓库，如BinObs、BinDevCloud（CodeArts软件发布库）。
  spec.source.url
    string    url地址。
    - 源类型为image时，url地址为镜像地址。
    - 源类型为code时，url地址为git地址。
    - 源类型为softwarePackage时，url地址为软件包地址。
  spec.build.archive.artifact_namespace
    string    产物纳管SWR组织。
  spec.build.parameters.{*}
    string    构建附加参数。
    - base_image：基础镜像地址。
    - build_cmd：自定义构建命令。
    - dockerfile_path：自定义dockerfile文件路径
    - dockerfile_content：自定义dockerfile内容
    - artifact_name: 针对java多模块构建，指定构建后运行的产物，以".jar"结尾。
  spec.resource_limit.cpu_limit
    string    cpu限额。
  spec.resource_limit.memory_limit
    string    内存限额。
  spec.available_replica
    integer    可用实例个数。
  spec.status
    string    组件状态。
  configurations.[N].type
    string    组件配置类型。
  configurations.[N].data.spec.rds_id
    string    RDS数据库实例ID。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  configurations.[N].data.spec.rds_db_name
    string    RDS数据库名称。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  configurations.[N].data.spec.rds_address
    string    RDS数据库地址。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  configurations.[N].data.spec.rds_username
    string    RDS数据库用户名称。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  configurations.[N].data.spec.rds_password
    string    RDS数据库密码。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  configurations.[N].data.spec.rds_port
    string    RDS数据库端口。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  configurations.[N].data.spec.config_center_addr
    string    CSE配置中心地址。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  configurations.[N].data.spec.service_center_addr
    string    CSE服务注册发现地址。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  configurations.[N].data.spec.cse_id
    string    CSE引擎ID。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  configurations.[N].data.spec.envs.{*}
    string    环境变量配置。
    常用环境变量如下：
    - TZ: 时区设置，东八区可设置为Asia/Shanghai。
    - LANG: 语言字符集设置，中文UTF8可设置为zh_CN.UTF-8。
  configurations.[N].data.spec.ip
    string    弹性公网IP，响应体参数，未配置域名时返回此参数。
  configurations.[N].data.spec.items.[N].operator
    string    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  configurations.[N].data.spec.items.[N].uid
    string    访问方式的uid。
  configurations.[N].data.spec.items.[N].metadata.annotations.{*}
    string    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  configurations.[N].data.spec.items.[N].type
    string    访问方式类型。
  configurations.[N].data.spec.items.[N].domain_names.[N]
    array<string>    内网访问方式域名。
  configurations.[N].data.spec.items.[N].access_control.black.[N]
    array<string>    黑名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  configurations.[N].data.spec.items.[N].access_control.white.[N]
    array<string>    白名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  configurations.[N].data.spec.items.[N].ports.[N].operator
    string    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  configurations.[N].data.spec.items.[N].ports.[N].uid
    string    端口配置的uid。
  configurations.[N].data.spec.items.[N].ports.[N].target_port
    integer    监听端口。
  configurations.[N].data.spec.items.[N].ports.[N].port
    integer    访问端口。
  configurations.[N].data.spec.items.[N].ports.[N].protocol
    string    协议，负载均衡支持TCP，负载均衡与路由配置支持HTTP、HTTPS。
  configurations.[N].data.spec.items.[N].ports.[N].default_certificate
    string    默认证书，访问方式配置为转发策略且协议为HTTPS时配置，未配置域名证书对时使用默认证书。
  configurations.[N].data.spec.items.[N].ports.[N].certificate
    string    证书。
  configurations.[N].data.spec.items.[N].ports.[N].policy
    string    安全策略。
  configurations.[N].data.spec.items.[N].ports.[N].paths.[N].hostname
    string    域名/不填，不填时表示使用IP。
  configurations.[N].data.spec.items.[N].ports.[N].paths.[N].path
    string    URL路径。
  configurations.[N].data.spec.items.[N].ports.[N].paths.[N].url_match_mode
    string    URL路径匹配模式，支持前缀匹配、正则匹配、精准匹配。
  configurations.[N].data.spec.items.[N].ports.[N].elb_id
    string    用户选择的elb的ID。
  configurations.[N].data.spec.items.[N].elb_id
    string    用户选择的elb的ID。
  configurations.[N].data.spec.items.[N].public_ip
    string    响应体参数，用户选择的elb的公网ip。
  configurations.[N].data.spec.items.[N].private_ip
    string    响应体参数，用户选择的elb的私网ip。
  configurations.[N].data.spec.scale_strategy
    string    伸缩策略配置策略类型。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  configurations.[N].data.spec.max_replica_count
    integer    伸缩策略配置最大伸缩个数。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  configurations.[N].data.spec.min_replica_count
    integer    伸缩策略配置最小伸缩个数。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  configurations.[N].data.spec.advanced.scaledown_stabilization_seconds
    integer    缩容冷却时间窗。
  configurations.[N].data.spec.advanced.scaledown_rate
    integer    缩容步长。
  configurations.[N].data.spec.advanced.scaleup_stabilization_seconds
    integer    扩容冷却时间窗。
  configurations.[N].data.spec.advanced.scaleup_rate
    integer    扩容步长。
  configurations.[N].data.spec.advanced.disable_scaledown
    boolean    是否禁用自动缩容。
  configurations.[N].data.spec.triggers.[N].type
    string    指标类型。
  configurations.[N].data.spec.triggers.[N].metadata.type
    string    数据类型，当前只支持利用率，默认值为Utilization。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  configurations.[N].data.spec.triggers.[N].metadata.value
    string    触发指标的阈值。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  configurations.[N].data.spec.triggers.[N].metadata.period_type
    string    生效周期。
    
    ScaleConfigurationDataTrigger.type为"cron"时，配置此参数。
  configurations.[N].data.spec.triggers.[N].metadata.schedulers.[N].cron
    string    触发时间点，以五位cron表达式表示。
  configurations.[N].data.spec.triggers.[N].metadata.schedulers.[N].target_replica
    integer    要求达到的实例数。
  configurations.[N].data.spec.volumes.[N].volume_id
    string    云存储ID。
  configurations.[N].data.spec.volumes.[N].resource_name
    string    云存储名称。
  configurations.[N].data.spec.volumes.[N].resource_type
    string    云存储类型。
  configurations.[N].data.spec.volumes.[N].resource_sub_type
    string    云存储子类型。
  configurations.[N].data.spec.volumes.[N].umask
    string    设置目录或文件缺省权限，默认值0027，sfs3.0类型的云存储不支持配置此参数。
  configurations.[N].data.spec.volumes.[N].mount_info.[N].path
    string    容器挂载路径。
  configurations.[N].data.spec.volumes.[N].mount_info.[N].sub_path
    string    子路径。
  configurations.[N].data.spec.volumes.[N].mount_info.[N].access_mode
    string    读写权限。
  configurations.[N].data.spec.livenessProbe.periodSeconds
    integer    检测周期，单位为s。
  configurations.[N].data.spec.livenessProbe.initialDelaySeconds
    integer    延迟时间，单位为s。
  configurations.[N].data.spec.livenessProbe.timeoutSeconds
    integer    超时时间，单位为s。
  configurations.[N].data.spec.livenessProbe.successThreshold
    integer    成功阈值。
  configurations.[N].data.spec.livenessProbe.failureThreshold
    integer    最大失败次数。
  configurations.[N].data.spec.livenessProbe.httpGet.path
    string    URL路径。
  configurations.[N].data.spec.livenessProbe.httpGet.port
    integer    端口。
  configurations.[N].data.spec.livenessProbe.httpGet.scheme
    string    协议。
  configurations.[N].data.spec.livenessProbe.tcpSocket.port
    integer    端口。
  configurations.[N].data.spec.livenessProbe.exec.command.[N]
    array<string>    shell语句。
  configurations.[N].data.spec.startupProbe.periodSeconds
    integer    检测周期，单位为s。
  configurations.[N].data.spec.startupProbe.initialDelaySeconds
    integer    延迟时间，单位为s。
  configurations.[N].data.spec.startupProbe.timeoutSeconds
    integer    超时时间，单位为s。
  configurations.[N].data.spec.startupProbe.successThreshold
    integer    成功阈值。
  configurations.[N].data.spec.startupProbe.failureThreshold
    integer    最大失败次数。
  configurations.[N].data.spec.startupProbe.httpGet.path
    string    URL路径。
  configurations.[N].data.spec.startupProbe.httpGet.port
    integer    端口。
  configurations.[N].data.spec.startupProbe.httpGet.scheme
    string    协议。
  configurations.[N].data.spec.startupProbe.tcpSocket.port
    integer    端口。
  configurations.[N].data.spec.startupProbe.exec.command.[N]
    array<string>    shell语句。
  configurations.[N].data.spec.readinessProbe.periodSeconds
    integer    检测周期，单位为s。
  configurations.[N].data.spec.readinessProbe.initialDelaySeconds
    integer    延迟时间，单位为s。
  configurations.[N].data.spec.readinessProbe.timeoutSeconds
    integer    超时时间，单位为s。
  configurations.[N].data.spec.readinessProbe.successThreshold
    integer    成功阈值。
  configurations.[N].data.spec.readinessProbe.failureThreshold
    integer    最大失败次数。
  configurations.[N].data.spec.readinessProbe.httpGet.path
    string    URL路径。
  configurations.[N].data.spec.readinessProbe.httpGet.port
    integer    端口。
  configurations.[N].data.spec.readinessProbe.httpGet.scheme
    string    协议。
  configurations.[N].data.spec.readinessProbe.tcpSocket.port
    integer    端口。
  configurations.[N].data.spec.readinessProbe.exec.command.[N]
    array<string>    shell语句。
  configurations.[N].data.spec.postStart.exec.command.[N]
    array<string>    shell语句。
  configurations.[N].data.spec.preStop.exec.command.[N]
    array<string>    shell语句。
  configurations.[N].data.spec.log_paths.[N]
    array<string>    自定义本地磁盘日志路径数组。
    
    ConfigurationItem.type为"log"时，配置此参数。
  configurations.[N].data.spec.cloud_storage_log_paths.[N].dir_path
    string    容器挂载路径。
  configurations.[N].data.spec.cloud_storage_log_paths.[N].file_name_pattern
    string    日志文件名匹配模式。
  configurations.[N].data.spec.instrumentation
    string    探针注入方式。
    
    ConfigurationItem.type为"apm2"时，配置此参数。
  configurations.[N].data.spec.path
    string    自定义监控指标配置采集路径。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  configurations.[N].data.spec.port
    integer    自定义监控指标配置采集端口。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  configurations.[N].data.spec.metrics.[N]
    array<string>    自定义监控指标配置指标名称。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  configurations.[N].data.metadata.annotations.{*}
    string    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  status.job_id
    string    任务ID。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"Component\",\n  \"metadata\": {\n    \"id\": \"cac09548-047f-46c4-abbd-a6a652305565\",\n    \"name\": \"test-code\",\n    \"annotations\": {\n      \"log_group_id\": \"5b13213a-84f8-4b72-8ca5-530e15cc1402\",\n      \"log_stream_id\": \"6ddf6c71-4767-46db-98a2-fe5fb301b366\",\n      \"version\": \"1.0.0\"\n    },\n    \"created_at\": \"2023-02-13T02:38:22.689607114Z\",\n    \"updated_at\": \"2023-02-13T02:38:22.689607114Z\"\n  },\n  \"spec\": {\n    \"runtime\": \"Java8\",\n    \"env_id\": \"9819b3f5-dd08-44ff-ba88-eb38e435594c\",\n    \"replica\": 1,\n    \"source\": {\n      \"type\": \"code\",\n      \"sub_type\": \"GitLab\",\n      \"url\": \"http://xxx@cpe.gitlab.com:8090/xxx/cae-backend.git\",\n      \"code\": {\n        \"branch\": \"master\",\n        \"auth_name\": \"gitlab-xxx\",\n        \"namespace\": \"em1n\"\n      }\n    },\n    \"build\": {\n      \"archive\": {\n        \"artifact_namespace\": \"xxx\"\n      },\n      \"parameters\": {\n        \"base_image\": \"openjdk:8u181-jdk-alpine\"\n        \"dockerfile_path\": \"./Dockerfile\"\n      }\n    },\n    \"resource_limit\": {\n      \"cpu_limit\": \"500m\",\n      \"memory_limit\": \"1Gi\"\n    },\n    \"available_replica\": 0,\n    \"status\": \"created\"\n  },\n  \"configurations\": [\n    {\n      \"type\": \"volume\",\n      \"data\": {\n        \"spec\": {\n          \"volumes\": [\n            {\n              \"volume_id\": \"84f2e74c-c684-4933-bcf6-b6c230386049\",\n              \"resource_name\": \"test-cae\",\n              \"resource_type\": \"obs\",\n              \"resource_sub_type\": \"object_bucket\",\n              \"umask\": \"0027\",\n              \"mount_info\": [\n                {\n                  \"path\": \"/tmp/test\",\n                  \"sub_path\": \"\",\n                  \"access_mode\": \"ReadWriteMany\",\n                  \"create_time\": \"2024-06-07T03:06:46.094Z\"\n                }\n              ]\n            }\n          ]\n        }\n      },\n      \"operation_id\": \"c2120961-df90-4a77-8195-357ad21505b2\",\n      \"operated_at\": \"2024-06-11T07:44:22.856241Z\",\n      \"is_activated\": false\n    },\n    {\n      \"type\": \"access\",\n      \"data\": {\n        \"metadata\": {\n          \"annotations\": {\n            \"deployBackend\": \"k8s\"\n          },\n          \"created_at\": \"0001-01-01T00:00:00Z\",\n          \"updated_at\": \"0001-01-01T00:00:00Z\"\n        },\n        \"spec\": {\n          \"ip\": \"\",\n          \"elb_private_ip\": \"\",\n          \"items\": [\n            {\n              \"uid\": \"4ad7dba0-50d4-420a-9a91-be2de4eb41df\",\n              \"type\": \"LoadBalancer\",\n              \"metadata\": {\n                \"annotations\": {\n                  \"kubernetes.io/elb.health-check-flag\": \"on\",\n                  \"kubernetes.io/elb.health-check-option\": \"{\\\"protocol\\\":\\\"TCP\\\",\\\"delay\\\":\\\"5\\\",\\\"timeout\\\":\\\"10\\\",\\\"max_retries\\\":\\\"3\\\"}\"\n                },\n                \"created_at\": \"0001-01-01T00:00:00Z\",\n                \"updated_at\": \"0001-01-01T00:00:00Z\"\n              },\n              \"elb_id\": \"defaultElbID\",\n              \"access_control\": null,\n              \"public_ip\": \"100.93.14.168\",\n              \"private_ip\": \"\",\n              \"ports\": [\n                {\n                  \"ip\": \"\",\n                  \"name\": \"\",\n                  \"target_port\": 80,\n                  \"port\": 80,\n                  \"protocol\": \"TCP\",\n                  \"default_certificate\": \"\"\n                }\n              ],\n              \"default_certificate\": \"\"\n            }\n          ]\n        },\n        \"ref\": {\n          \"id\": \"ac24d721-f1e0-47da-ab9c-bad1d3b874ea\"\n        }\n      },\n      \"operation_id\": \"c2120961-df90-4a77-8195-357ad21505b2\",\n      \"operated_at\": \"2024-06-11T07:44:21.969021Z\",\n      \"is_activated\": false\n    }\n  ],\n  status:{\n    \"job_id\":\"xxx\"\n  }\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
