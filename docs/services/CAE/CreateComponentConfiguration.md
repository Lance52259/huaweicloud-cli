# CreateComponentConfiguration

创建组件配置。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/configurations`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --component_id
    required    string    path    组件ID。
  --api_version
    required    string    body    API版本，固定值“v1”，该值不可修改。
  --items.[N].type
    required    string    body    组件配置类型。
  --kind
    required    string    body    API类型，固定值“ComponentConfiguration”，该值不可修改。
  --items.[N].data.metadata.annotations.{*}
    optional    string    body    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  --items.[N].data.spec.advanced.disable_scaledown
    optional    boolean    body    是否禁用自动缩容。
  --items.[N].data.spec.advanced.scaledown_rate
    optional    integer    body    缩容步长。
  --items.[N].data.spec.advanced.scaledown_stabilization_seconds
    optional    integer    body    缩容冷却时间窗。
  --items.[N].data.spec.advanced.scaleup_rate
    optional    integer    body    扩容步长。
  --items.[N].data.spec.advanced.scaleup_stabilization_seconds
    optional    integer    body    扩容冷却时间窗。
  --items.[N].data.spec.cloud_storage_log_paths.[N].dir_path
    optional    string    body    容器挂载路径。
  --items.[N].data.spec.cloud_storage_log_paths.[N].file_name_pattern
    optional    string    body    日志文件名匹配模式。
  --items.[N].data.spec.config_center_addr
    optional    string    body    CSE配置中心地址。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  --items.[N].data.spec.cse_id
    optional    string    body    CSE引擎ID。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  --items.[N].data.spec.envs.{*}
    optional    string    body    环境变量配置。
    常用环境变量如下：
    - TZ: 时区设置，东八区可设置为Asia/Shanghai。
    - LANG: 语言字符集设置，中文UTF8可设置为zh_CN.UTF-8。
  --items.[N].data.spec.instrumentation
    optional    string    body    探针注入方式。
    
    ConfigurationItem.type为"apm2"时，配置此参数。
  --items.[N].data.spec.ip
    optional    string    body    弹性公网IP，响应体参数，未配置域名时返回此参数。
  --items.[N].data.spec.items.[N].access_control.black.[N]
    optional    array<string>    body    黑名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  --items.[N].data.spec.items.[N].access_control.white.[N]
    optional    array<string>    body    白名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  --items.[N].data.spec.items.[N].domain_names.[N]
    optional    array<string>    body    内网访问方式域名。
  --items.[N].data.spec.items.[N].elb_id
    optional    string    body    用户选择的elb的ID。
  --items.[N].data.spec.items.[N].metadata.annotations.{*}
    optional    string    body    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  --items.[N].data.spec.items.[N].operator
    optional    string    body    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  --items.[N].data.spec.items.[N].ports.[N].certificate
    optional    string    body    证书。
  --items.[N].data.spec.items.[N].ports.[N].default_certificate
    optional    string    body    默认证书，访问方式配置为转发策略且协议为HTTPS时配置，未配置域名证书对时使用默认证书。
  --items.[N].data.spec.items.[N].ports.[N].elb_id
    optional    string    body    用户选择的elb的ID。
  --items.[N].data.spec.items.[N].ports.[N].operator
    optional    string    body    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  --items.[N].data.spec.items.[N].ports.[N].paths.[N].hostname
    optional    string    body    域名/不填，不填时表示使用IP。
  --items.[N].data.spec.items.[N].ports.[N].paths.[N].path
    optional    string    body    URL路径。
  --items.[N].data.spec.items.[N].ports.[N].paths.[N].url_match_mode
    optional    string    body    URL路径匹配模式，支持前缀匹配、正则匹配、精准匹配。
  --items.[N].data.spec.items.[N].ports.[N].policy
    optional    string    body    安全策略。
  --items.[N].data.spec.items.[N].ports.[N].port
    optional    integer    body    访问端口。
  --items.[N].data.spec.items.[N].ports.[N].protocol
    optional    string    body    协议，负载均衡支持TCP，负载均衡与路由配置支持HTTP、HTTPS。
  --items.[N].data.spec.items.[N].ports.[N].target_port
    optional    integer    body    监听端口。
  --items.[N].data.spec.items.[N].ports.[N].uid
    optional    string    body    端口配置的uid。
  --items.[N].data.spec.items.[N].private_ip
    optional    string    body    响应体参数，用户选择的elb的私网ip。
  --items.[N].data.spec.items.[N].public_ip
    optional    string    body    响应体参数，用户选择的elb的公网ip。
  --items.[N].data.spec.items.[N].type
    optional    string    body    访问方式类型。
  --items.[N].data.spec.items.[N].uid
    optional    string    body    访问方式的uid。
  --items.[N].data.spec.livenessProbe.exec.command.[N]
    optional    array<string>    body    shell语句。
  --items.[N].data.spec.livenessProbe.failureThreshold
    optional    integer    body    最大失败次数。
  --items.[N].data.spec.livenessProbe.httpGet.path
    optional    string    body    URL路径。
  --items.[N].data.spec.livenessProbe.httpGet.port
    optional    integer    body    端口。
  --items.[N].data.spec.livenessProbe.httpGet.scheme
    optional    string    body    协议。
  --items.[N].data.spec.livenessProbe.initialDelaySeconds
    optional    integer    body    延迟时间，单位为s。
  --items.[N].data.spec.livenessProbe.periodSeconds
    optional    integer    body    检测周期，单位为s。
  --items.[N].data.spec.livenessProbe.successThreshold
    optional    integer    body    成功阈值。
  --items.[N].data.spec.livenessProbe.tcpSocket.port
    optional    integer    body    端口。
  --items.[N].data.spec.livenessProbe.timeoutSeconds
    optional    integer    body    超时时间，单位为s。
  --items.[N].data.spec.log_paths.[N]
    optional    array<string>    body    自定义本地磁盘日志路径数组。
    
    ConfigurationItem.type为"log"时，配置此参数。
  --items.[N].data.spec.max_replica_count
    optional    integer    body    伸缩策略配置最大伸缩个数。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  --items.[N].data.spec.metrics.[N]
    optional    array<string>    body    自定义监控指标配置指标名称。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  --items.[N].data.spec.min_replica_count
    optional    integer    body    伸缩策略配置最小伸缩个数。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  --items.[N].data.spec.path
    optional    string    body    自定义监控指标配置采集路径。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  --items.[N].data.spec.port
    optional    integer    body    自定义监控指标配置采集端口。
    
    ConfigurationItem.type为"customMetric"时，配置此参数。
  --items.[N].data.spec.postStart.exec.command.[N]
    optional    array<string>    body    shell语句。
  --items.[N].data.spec.preStop.exec.command.[N]
    optional    array<string>    body    shell语句。
  --items.[N].data.spec.rds_address
    optional    string    body    RDS数据库地址。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --items.[N].data.spec.rds_db_name
    optional    string    body    RDS数据库名称。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --items.[N].data.spec.rds_id
    optional    string    body    RDS数据库实例ID。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --items.[N].data.spec.rds_password
    optional    string    body    RDS数据库密码。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --items.[N].data.spec.rds_port
    optional    string    body    RDS数据库端口。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --items.[N].data.spec.rds_username
    optional    string    body    RDS数据库用户名称。
    
    ConfigurationItem.type为"rds"时，配置此参数。
  --items.[N].data.spec.readinessProbe.exec.command.[N]
    optional    array<string>    body    shell语句。
  --items.[N].data.spec.readinessProbe.failureThreshold
    optional    integer    body    最大失败次数。
  --items.[N].data.spec.readinessProbe.httpGet.path
    optional    string    body    URL路径。
  --items.[N].data.spec.readinessProbe.httpGet.port
    optional    integer    body    端口。
  --items.[N].data.spec.readinessProbe.httpGet.scheme
    optional    string    body    协议。
  --items.[N].data.spec.readinessProbe.initialDelaySeconds
    optional    integer    body    延迟时间，单位为s。
  --items.[N].data.spec.readinessProbe.periodSeconds
    optional    integer    body    检测周期，单位为s。
  --items.[N].data.spec.readinessProbe.successThreshold
    optional    integer    body    成功阈值。
  --items.[N].data.spec.readinessProbe.tcpSocket.port
    optional    integer    body    端口。
  --items.[N].data.spec.readinessProbe.timeoutSeconds
    optional    integer    body    超时时间，单位为s。
  --items.[N].data.spec.scale_strategy
    optional    string    body    伸缩策略配置策略类型。
    
    ConfigurationItem.type为"scaling"时，配置此参数。
  --items.[N].data.spec.service_center_addr
    optional    string    body    CSE服务注册发现地址。
    
    ConfigurationItem.type为"cse"时，配置此参数。
  --items.[N].data.spec.startupProbe.exec.command.[N]
    optional    array<string>    body    shell语句。
  --items.[N].data.spec.startupProbe.failureThreshold
    optional    integer    body    最大失败次数。
  --items.[N].data.spec.startupProbe.httpGet.path
    optional    string    body    URL路径。
  --items.[N].data.spec.startupProbe.httpGet.port
    optional    integer    body    端口。
  --items.[N].data.spec.startupProbe.httpGet.scheme
    optional    string    body    协议。
  --items.[N].data.spec.startupProbe.initialDelaySeconds
    optional    integer    body    延迟时间，单位为s。
  --items.[N].data.spec.startupProbe.periodSeconds
    optional    integer    body    检测周期，单位为s。
  --items.[N].data.spec.startupProbe.successThreshold
    optional    integer    body    成功阈值。
  --items.[N].data.spec.startupProbe.tcpSocket.port
    optional    integer    body    端口。
  --items.[N].data.spec.startupProbe.timeoutSeconds
    optional    integer    body    超时时间，单位为s。
  --items.[N].data.spec.triggers.[N].metadata.period_type
    optional    string    body    生效周期。
    
    ScaleConfigurationDataTrigger.type为"cron"时，配置此参数。
  --items.[N].data.spec.triggers.[N].metadata.schedulers.[N].cron
    optional    string    body    触发时间点，以五位cron表达式表示。
  --items.[N].data.spec.triggers.[N].metadata.schedulers.[N].target_replica
    optional    integer    body    要求达到的实例数。
  --items.[N].data.spec.triggers.[N].metadata.type
    optional    string    body    数据类型，当前只支持利用率，默认值为Utilization。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  --items.[N].data.spec.triggers.[N].metadata.value
    optional    string    body    触发指标的阈值。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  --items.[N].data.spec.triggers.[N].type
    optional    string    body    指标类型。
  --items.[N].data.spec.volumes.[N].mount_info.[N].access_mode
    optional    string    body    读写权限。
  --items.[N].data.spec.volumes.[N].mount_info.[N].path
    optional    string    body    容器挂载路径。
  --items.[N].data.spec.volumes.[N].mount_info.[N].sub_path
    optional    string    body    子路径。
  --items.[N].data.spec.volumes.[N].resource_name
    optional    string    body    云存储名称。
  --items.[N].data.spec.volumes.[N].resource_sub_type
    optional    string    body    云存储子类型。
  --items.[N].data.spec.volumes.[N].resource_type
    optional    string    body    云存储类型。
  --items.[N].data.spec.volumes.[N].umask
    optional    string    body    设置目录或文件缺省权限，默认值0027，sfs3.0类型的云存储不支持配置此参数。
  --items.[N].data.spec.volumes.[N].volume_id
    optional    string    body    云存储ID。
```

## 请求示例

1. 执行 `hcloud CAE CreateComponentConfiguration --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE CreateComponentConfiguration --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_version": "value",
    "items": [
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
              "scaledown_rate": 1,
              "scaledown_stabilization_seconds": 1,
              "scaleup_rate": 1,
              "scaleup_stabilization_seconds": 1
            },
            "cloud_storage_log_paths": [
              {
                "dir_path": "value",
                "file_name_pattern": "value"
              }
            ],
            "config_center_addr": "value",
            "cse_id": "value",
            "envs": {
              "{*}": "value"
            },
            "instrumentation": "value",
            "ip": "value",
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
                "elb_id": "value",
                "metadata": {
                  "annotations": {
                    "{*}": "value"
                  }
                },
                "operator": "value",
                "ports": [
                  {
                    "certificate": "value",
                    "default_certificate": "value",
                    "elb_id": "value",
                    "operator": "value",
                    "paths": [
                      {
                        "hostname": "value",
                        "path": "value",
                        "url_match_mode": "value"
                      }
                    ],
                    "policy": "value",
                    "port": 1,
                    "protocol": "value",
                    "target_port": 1,
                    "uid": "value"
                  }
                ],
                "private_ip": "value",
                "public_ip": "value",
                "type": "value",
                "uid": "value"
              }
            ],
            "livenessProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 1,
              "httpGet": {
                "path": "value",
                "port": 1,
                "scheme": "value"
              },
              "initialDelaySeconds": 1,
              "periodSeconds": 1,
              "successThreshold": 1,
              "tcpSocket": {
                "port": 1
              },
              "timeoutSeconds": 1
            },
            "log_paths": [
              {}
            ],
            "max_replica_count": 1,
            "metrics": [
              {}
            ],
            "min_replica_count": 1,
            "path": "value",
            "port": 1,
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
            "rds_address": "value",
            "rds_db_name": "value",
            "rds_id": "value",
            "rds_password": "value",
            "rds_port": "value",
            "rds_username": "value",
            "readinessProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 1,
              "httpGet": {
                "path": "value",
                "port": 1,
                "scheme": "value"
              },
              "initialDelaySeconds": 1,
              "periodSeconds": 1,
              "successThreshold": 1,
              "tcpSocket": {
                "port": 1
              },
              "timeoutSeconds": 1
            },
            "scale_strategy": "value",
            "service_center_addr": "value",
            "startupProbe": {
              "exec": {
                "command": [
                  {}
                ]
              },
              "failureThreshold": 1,
              "httpGet": {
                "path": "value",
                "port": 1,
                "scheme": "value"
              },
              "initialDelaySeconds": 1,
              "periodSeconds": 1,
              "successThreshold": 1,
              "tcpSocket": {
                "port": 1
              },
              "timeoutSeconds": 1
            },
            "triggers": [
              {
                "metadata": {
                  "period_type": "value",
                  "schedulers": [
                    {
                      "cron": "value",
                      "target_replica": 1
                    }
                  ],
                  "type": "value",
                  "value": "value"
                },
                "type": "value"
              }
            ],
            "volumes": [
              {
                "mount_info": [
                  {
                    "access_mode": "value",
                    "path": "value",
                    "sub_path": "value"
                  }
                ],
                "resource_name": "value",
                "resource_sub_type": "value",
                "resource_type": "value",
                "umask": "value",
                "volume_id": "value"
              }
            ]
          }
        },
        "type": "value"
      }
    ],
    "kind": "value"
  },
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CAE CreateComponentConfiguration --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

spec 中缺少 Response 信息，请补充后重新生成。

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
