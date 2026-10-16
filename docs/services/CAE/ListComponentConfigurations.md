# ListComponentConfigurations

获取组件配置列表。

- 云服务：CAE（CAE）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/cae/applications/{{application_id}}/components/{{component_id}}/configurations`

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
  --displayMode
    optional    string    query    显示模式，当前只支持“latestEffective”，即只显示最后一次生效配置。
```

## 请求示例

1. 执行 `hcloud CAE ListComponentConfigurations --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CAE ListComponentConfigurations --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "application_id": "value",
    "component_id": "value",
    "project_id": "value"
  },
  "query": {
    "displayMode": "value"
  }
}
```

```bash
hcloud CAE ListComponentConfigurations --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  api_version
    string    API版本，固定值“v1”，该值不可修改。
  kind
    string    API类型，固定值“ComponentConfiguration”，该值不可修改。
  items.[N].data.spec.rds_id
    string    RDS数据库实例ID。
    
    Configuration.type为"rds"时，返回此参数。
  items.[N].data.spec.rds_db_name
    string    RDS数据库名称。
    
    Configuration.type为"rds"时，返回此参数。
  items.[N].data.spec.rds_address
    string    RDS数据库地址。
    
    Configuration.type为"rds"时，返回此参数。
  items.[N].data.spec.rds_username
    string    RDS数据库用户名称。
    
    Configuration.type为"rds"时，返回此参数。
  items.[N].data.spec.rds_password
    string    RDS数据库密码。
    
    Configuration.type为"rds"时，返回此参数。
  items.[N].data.spec.rds_port
    string    RDS数据库端口。
    
    Configuration.type为"rds"时，返回此参数。
  items.[N].data.spec.config_center_addr
    string    CSE配置中心地址。
    
    Configuration.type为"cse"时，返回此参数。
  items.[N].data.spec.service_center_addr
    string    CSE服务注册发现地址。
    
    Configuration.type为"cse"时，返回此参数。
  items.[N].data.spec.cse_id
    string    CSE引擎ID。
    
    Configuration.type为"cse"时，返回此参数。
  items.[N].data.spec.envs.{*}
    string    环境变量配置。
    常用环境变量如下：
    - TZ: 时区设置，东八区可设置为Asia/Shanghai。
    - LANG: 语言字符集设置，中文UTF8可设置为zh_CN.UTF-8。
  items.[N].data.spec.ip
    string    弹性公网IP，响应体参数，未配置域名时返回此参数。
  items.[N].data.spec.items.[N].operator
    string    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  items.[N].data.spec.items.[N].uid
    string    访问方式的uid。
  items.[N].data.spec.items.[N].metadata.annotations.{*}
    string    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  items.[N].data.spec.items.[N].type
    string    访问方式类型。
  items.[N].data.spec.items.[N].domain_names.[N]
    array<string>    内网访问方式域名。
  items.[N].data.spec.items.[N].access_control.black.[N]
    array<string>    黑名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  items.[N].data.spec.items.[N].access_control.white.[N]
    array<string>    白名单数组。
    - 每行一个IP地址或网段，以回车结束。
    - 每个IP地址组最多可添加300个IP地址或网段。
  items.[N].data.spec.items.[N].ports.[N].operator
    string    配置模式。
    - 如果operator值为空，则表示使用全量覆盖模式进行配置，否则表示使用增删改模式进行配置。且此级列表的所有元素的operator值必须同时全为空或者非空。
    - 当使用增删改模式时，operator取值支持"add","copy","modify","delete"，分别表示新增，复制指定uid的元素修改后新增，修改指定uid的元素，删除指定uid的元素。
    - 当operator取值为"copy","modify","delete"时，uid的值必须为非空，且存在于最后一次生效的配置中。
    - 当operator取值为"copy","modify"时，与operator同级别的字段中除uid外的所有字段如不写，置空或者为空列表，则表示保留在最后一次生效配置中指定uid的元素的同一字段的值。
  items.[N].data.spec.items.[N].ports.[N].uid
    string    端口配置的uid。
  items.[N].data.spec.items.[N].ports.[N].target_port
    integer    监听端口。
  items.[N].data.spec.items.[N].ports.[N].port
    integer    访问端口。
  items.[N].data.spec.items.[N].ports.[N].protocol
    string    协议，负载均衡支持TCP，负载均衡与路由配置支持HTTP、HTTPS。
  items.[N].data.spec.items.[N].ports.[N].default_certificate
    string    默认证书，访问方式配置为转发策略且协议为HTTPS时配置，未配置域名证书对时使用默认证书。
  items.[N].data.spec.items.[N].ports.[N].certificate
    string    证书。
  items.[N].data.spec.items.[N].ports.[N].policy
    string    安全策略。
  items.[N].data.spec.items.[N].ports.[N].paths.[N].hostname
    string    域名/不填，不填时表示使用IP。
  items.[N].data.spec.items.[N].ports.[N].paths.[N].path
    string    URL路径。
  items.[N].data.spec.items.[N].ports.[N].paths.[N].url_match_mode
    string    URL路径匹配模式，支持前缀匹配、正则匹配、精准匹配。
  items.[N].data.spec.items.[N].ports.[N].elb_id
    string    用户选择的elb的ID。
  items.[N].data.spec.items.[N].elb_id
    string    用户选择的elb的ID。
  items.[N].data.spec.items.[N].public_ip
    string    响应体参数，用户选择的elb的公网ip。
  items.[N].data.spec.items.[N].private_ip
    string    响应体参数，用户选择的elb的私网ip。
  items.[N].data.spec.scale_strategy
    string    伸缩策略配置策略类型。
    
    Configuration.type为"scaling"时，返回此参数。
  items.[N].data.spec.max_replica_count
    integer    伸缩策略配置最大伸缩个数。
    
    Configuration.type为"scaling"时，返回此参数。
  items.[N].data.spec.min_replica_count
    integer    伸缩策略配置最小伸缩个数。
    
    Configuration.type为"scaling"时，返回此参数。
  items.[N].data.spec.advanced.scaledown_stabilization_seconds
    integer    缩容冷却时间窗。
  items.[N].data.spec.advanced.scaledown_rate
    integer    缩容步长。
  items.[N].data.spec.advanced.scaleup_stabilization_seconds
    integer    扩容冷却时间窗。
  items.[N].data.spec.advanced.scaleup_rate
    integer    扩容步长。
  items.[N].data.spec.advanced.disable_scaledown
    boolean    是否禁用自动缩容。
  items.[N].data.spec.triggers.[N].type
    string    指标类型。
  items.[N].data.spec.triggers.[N].metadata.type
    string    数据类型，当前只支持利用率，默认值为Utilization。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  items.[N].data.spec.triggers.[N].metadata.value
    string    触发指标的阈值。
    
    ScaleConfigurationDataTrigger.type为"cpu、memory"时，配置此参数。
  items.[N].data.spec.triggers.[N].metadata.period_type
    string    生效周期。
    
    ScaleConfigurationDataTrigger.type为"cron"时，配置此参数。
  items.[N].data.spec.triggers.[N].metadata.schedulers.[N].cron
    string    触发时间点，以五位cron表达式表示。
  items.[N].data.spec.triggers.[N].metadata.schedulers.[N].target_replica
    integer    要求达到的实例数。
  items.[N].data.spec.volumes.[N].volume_id
    string    云存储ID。
  items.[N].data.spec.volumes.[N].resource_name
    string    云存储名称。
  items.[N].data.spec.volumes.[N].resource_type
    string    云存储类型。
  items.[N].data.spec.volumes.[N].resource_sub_type
    string    云存储子类型。
  items.[N].data.spec.volumes.[N].umask
    string    设置目录或文件缺省权限，默认值0027，sfs3.0类型的云存储不支持配置此参数。
  items.[N].data.spec.volumes.[N].mount_info.[N].path
    string    容器挂载路径。
  items.[N].data.spec.volumes.[N].mount_info.[N].sub_path
    string    子路径。
  items.[N].data.spec.volumes.[N].mount_info.[N].access_mode
    string    读写权限。
  items.[N].data.spec.livenessProbe.periodSeconds
    integer    检测周期，单位为s。
  items.[N].data.spec.livenessProbe.initialDelaySeconds
    integer    延迟时间，单位为s。
  items.[N].data.spec.livenessProbe.timeoutSeconds
    integer    超时时间，单位为s。
  items.[N].data.spec.livenessProbe.successThreshold
    integer    成功阈值。
  items.[N].data.spec.livenessProbe.failureThreshold
    integer    最大失败次数。
  items.[N].data.spec.livenessProbe.httpGet.path
    string    URL路径。
  items.[N].data.spec.livenessProbe.httpGet.port
    integer    端口。
  items.[N].data.spec.livenessProbe.httpGet.scheme
    string    协议。
  items.[N].data.spec.livenessProbe.tcpSocket.port
    integer    端口。
  items.[N].data.spec.livenessProbe.exec.command.[N]
    array<string>    shell语句。
  items.[N].data.spec.startupProbe.periodSeconds
    integer    检测周期，单位为s。
  items.[N].data.spec.startupProbe.initialDelaySeconds
    integer    延迟时间，单位为s。
  items.[N].data.spec.startupProbe.timeoutSeconds
    integer    超时时间，单位为s。
  items.[N].data.spec.startupProbe.successThreshold
    integer    成功阈值。
  items.[N].data.spec.startupProbe.failureThreshold
    integer    最大失败次数。
  items.[N].data.spec.startupProbe.httpGet.path
    string    URL路径。
  items.[N].data.spec.startupProbe.httpGet.port
    integer    端口。
  items.[N].data.spec.startupProbe.httpGet.scheme
    string    协议。
  items.[N].data.spec.startupProbe.tcpSocket.port
    integer    端口。
  items.[N].data.spec.startupProbe.exec.command.[N]
    array<string>    shell语句。
  items.[N].data.spec.readinessProbe.periodSeconds
    integer    检测周期，单位为s。
  items.[N].data.spec.readinessProbe.initialDelaySeconds
    integer    延迟时间，单位为s。
  items.[N].data.spec.readinessProbe.timeoutSeconds
    integer    超时时间，单位为s。
  items.[N].data.spec.readinessProbe.successThreshold
    integer    成功阈值。
  items.[N].data.spec.readinessProbe.failureThreshold
    integer    最大失败次数。
  items.[N].data.spec.readinessProbe.httpGet.path
    string    URL路径。
  items.[N].data.spec.readinessProbe.httpGet.port
    integer    端口。
  items.[N].data.spec.readinessProbe.httpGet.scheme
    string    协议。
  items.[N].data.spec.readinessProbe.tcpSocket.port
    integer    端口。
  items.[N].data.spec.readinessProbe.exec.command.[N]
    array<string>    shell语句。
  items.[N].data.spec.postStart.exec.command.[N]
    array<string>    shell语句。
  items.[N].data.spec.preStop.exec.command.[N]
    array<string>    shell语句。
  items.[N].data.spec.log_paths.[N]
    array<string>    自定义本地磁盘日志路径数组。
    
    Configuration.type为"log"时，返回此参数。
  items.[N].data.spec.cloud_storage_log_paths.[N].dir_path
    string    容器挂载路径。
  items.[N].data.spec.cloud_storage_log_paths.[N].file_name_pattern
    string    日志文件名匹配模式。
  items.[N].data.spec.instrumentation
    string    探针注入方式。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.apm_application
    string    apm2应用。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.type
    string    监控系统类别，包括apm2和opentelemetry。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.app_name
    string    apm2组件。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.instance_name
    string    apm2实例。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.env_name
    string    apm2环境。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.image_pull_policy
    string    探针镜像更新策略，已废弃，迁移到监控系统。
    
    - Always，重启自动升级：每次都尝试重新下载镜像。
    - IfNotPresent，手动升级: 如果本地有该镜像，则继续使用本地镜像，不下载镜像。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.version
    string    增强型探针/opentelemetry探针版本，已废弃，迁移到监控系统。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.access_key
    string    apm2访问密钥Key，已废弃，迁移到监控系统。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.access_value
    string    apm2访问密钥value，已废弃，迁移到监控系统。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.business
    string    apm2应用，同apm_application，已废弃。
    
    Configuration.type为"apm2"时，返回此参数。
  items.[N].data.spec.path
    string    自定义监控指标配置采集路径。
    
    Configuration.type为"customMetric"时，返回此参数。
  items.[N].data.spec.port
    integer    自定义监控指标配置采集端口。
    
    Configuration.type为"customMetric"时，返回此参数。
  items.[N].data.spec.metrics.[N]
    array<string>    自定义监控指标配置指标名称。
    
    Configuration.type为"customMetric"时，返回此参数。
  items.[N].data.metadata.annotations.{*}
    string    附加参数。
    
    举例：负载均衡分配策略使用加权轮询算法，不启用健康检查。配置如下：
    - "kubernetes.io/elb.health-check-flag": "off"
    - "kubernetes.io/elb.lb-algorithm": "ROUND_ROBIN"
  items.[N].operated_at
    string    操作时间。
  items.[N].operation_id
    string    操作ID。
  items.[N].type
    string    组件配置类型。
  items.[N].is_activated
    boolean    配置是否生效过。
  items.[N].is_using
    boolean    配置是否正在使用。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"{\n  \"api_version\": \"v1\",\n  \"kind\": \"ComponentConfiguration\",\n  \"items\": [\n    {\n      \"type\": \"env\",\n      \"data\": {\n        \"spec\": {\n          \"envs\": {\n            \"TZ\": \"Asia/Shanghai\"\n          },\n          \"env_references\": [\n            {\n              \"env_name\": \"test\",\n              \"value_from\": {\n              \"name\": \"test\",\n              \"reference_type\": \"dewSecret\"\n              }\n            }\n          ]\n        }\n      },\n      \"operation_id\": \"68e82e30-190d-40b2-9680-98a66ccb2f8f\",\n      \"operated_at\": \"2023-02-16T06:35:46.23126Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"volume\",\n      \"data\": {\n        \"spec\": {\n          \"volumes\": [\n            {\n              \"volume_id\": \"bef119d0-c7d1-4b58-9794-8b74faf80a59\",\n              \"resource_name\": \"test-nacos\",\n              \"resource_type\": \"\",\n              \"resource_sub_type\": \"object_bucket\",\n              \"mount_info\": [\n                {\n                  \"path\": \"/tmp\",\n                  \"access_mode\": \"ReadWriteMany\",\n                  \"create_time\": \"2023-02-16T03:22:59.599Z\"\n                }\n              ]\n            },\n            {\n              \"volume_id\": \"a061934d-52e3-4b36-aea7-6c51879f84c9\",\n              \"resource_name\": \"test\",\n              \"resource_type\": \"\",\n              \"resource_sub_type\": \"parallel_file_system\",\n              \"mount_info\": [\n                {\n                  \"path\": \"/temp\",\n                  \"access_mode\": \"ReadWriteMany\",\n                  \"create_time\": \"2023-02-16T03:25:08.841Z\"\n                }\n              ]\n            }\n          ]\n        }\n      },\n      \"operation_id\": \"68e82e30-190d-40b2-9680-98a66ccb2f8f\",\n      \"operated_at\": \"2023-02-16T06:35:46.23126Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"rds\",\n      \"data\": {\n        \"spec\": {\n          \"rds_id\": \"a5fdee4cf88c4277a68688a014f444bdin01\",\n          \"rds_port\": \"\",\n          \"rds_address\": \"100.xx.xx.xxx\",\n          \"rds_db_name\": \"cae\",\n          \"rds_password\": \"xxx\",\n          \"rds_username\": \"cae\"\n        }\n      },\n      \"operation_id\": \"b4ce410c-3ac3-40ae-9f11-0c8b98c2df19\",\n      \"operated_at\": \"2023-02-16T02:14:03.416282Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"scaling\",\n      \"data\": {\n        \"spec\": {\n          \"scale_strategy\": \"mix\",\n          \"max_replica_count\": 2,\n          \"min_replica_count\": 1,\n          \"advanced\": {\n            \"scaledown_stabilization_seconds\": 300,\n            \"scaledown_rate\": 99,\n            \"scaleup_stabilization_seconds\": 0,\n            \"scaleup_rate\": 4,\n            \"disable_scaledown\": false\n          },\n          \"triggers\": [\n            {\n              \"metadata\": {\n                \"period_type\": \"day\",\n                \"schedulers\": [\n                  {\n                    \"cron\": \"00 01 * * *\",\n                    \"target_replica\": 2\n                  },\n                  {\n                    \"cron\": \"00 02 * * *\",\n                    \"target_replica\": 1\n                  }\n                ]\n              },\n              \"type\": \"cron\"\n            },\n            {\n              \"metadata\": {\n                \"type\": \"Utilization\",\n                \"value\": \"10\"\n              },\n              \"type\": \"cpu\"\n            },\n            {\n              \"metadata\": {\n                \"type\": \"Utilization\",\n                \"value\": \"20\"\n              },\n              \"type\": \"memory\"\n            }\n          ]\n        }\n      },\n      \"operation_id\": \"02c81e5a-251b-4921-878e-a8f78efbadd1\",\n      \"operated_at\": \"2023-02-16T07:03:07.711734Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"access\",\n      \"data\": {\n        \"metadata\": {\n          \"annotations\": {\n            \"deployBackend\": \"k8s\",\n            \"kubernetes.io/elb.health-check-flag\": \"off\",\n            \"kubernetes.io/elb.lb-algorithm\": \"ROUND_ROBIN\"\n          }\n        },\n        \"spec\": {\n          \"ip\": \"100.xx.xx.xxx\",\n          \"items\": [\n            {\n              \"type\": \"ClusterIP\",\n              \"domain_names\": [\n                \"test-test-config\"\n              ],\n              \"ports\": [\n                {\n                  \"ip\": \"\",\n                  \"name\": \"loadBalancer-5x095cix5deo\",\n                  \"target_port\": 80,\n                  \"port\": 8080,\n                  \"protocol\": \"TCP\"\n                }\n              ]\n            },\n            {\n              \"type\": \"LoadBalancer\",\n              \"access_control\": {\n                \"type\": \"white\",\n                \"ip_list\": [\n                  \"1.1.1.1\"\n                ]\n              },\n              \"elb_id\":\"f5de88cc-64be-4f70-ac17-db745eb12345\",\n              \"ports\": [\n                {\n                  \"ip\": \"\",\n                  \"name\": \"loadBalancer-0yzp5ud3w2pa\",\n                  \"target_port\": 80,\n                  \"port\": 8080,\n                  \"protocol\": \"TCP\"\n                }\n              ]\n            }\n          ]\n        },\n        \"ref\": {\n          \"id\": \"f5de88cc-64be-4f70-ac17-db745eb76e67\"\n        }\n      },\n      \"operation_id\": \"68e82e30-190d-40b2-9680-98a66ccb2f8f\",\n      \"operated_at\": \"2023-02-16T06:35:46.23126Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"lifecycle\",\n      \"data\": {\n        \"api_version\": \"v1\",\n        \"kind\": \"lifecycle\",\n        \"spec\": {\n          \"postStart\": {\n            \"exec\": {\n              \"command\": [\n                \"/bin/sh\",\n                \"-c\",\n                \"echo service start\"\n              ]\n            }\n          },\n          \"preStop\": {\n            \"exec\": {\n              \"command\": [\n                \"/bin/sh\",\n                \"-c\",\n                \"echo service end\"\n              ]\n            }\n          }\n        }\n      },\n      \"operation_id\": \"69bcf986-6f83-4f43-9ca1-595684ba0748\",\n      \"operated_at\": \"2023-02-16T07:05:05.610439Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"cse\",\n      \"data\": {\n        \"spec\": {\n          \"cse_id\": \"25779525-1aac-44be-abda-f9164f1b41b8\",\n          \"config_center_addr\": \"https://192.168.1.xxx:30103,https://192.168.1.xxx:30103\",\n          \"service_center_addr\": \"https://192.168.1.xxx:30100,https://192.168.1.xxx:30100\"\n        }\n      },\n      \"operation_id\": \"945305ee-8be5-4826-9215-45a0b545ed13\",\n      \"operated_at\": \"2023-02-16T07:10:38.937075Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"healthCheck\",\n      \"data\": {\n        \"spec\": {\n          \"livenessProbe\": {\n            \"httpGet\": {\n              \"path\": \"\",\n              \"port\": 80,\n              \"scheme\": \"HTTP\"\n            },\n            \"initialDelaySeconds\": 0,\n            \"timeoutSeconds\": 1,\n            \"periodSeconds\": 10,\n            \"successThreshold\": 1,\n            \"failureThreshold\": 3\n          },\n          \"readinessProbe\": {\n            \"httpGet\": {\n              \"path\": \"\",\n              \"port\": 80,\n              \"scheme\": \"HTTP\"\n            },\n            \"initialDelaySeconds\": 0,\n            \"timeoutSeconds\": 1,\n            \"periodSeconds\": 10,\n            \"successThreshold\": 1,\n            \"failureThreshold\": 3\n          },\n          \"startupProbe\": {\n            \"httpGet\": {\n              \"path\": \"\",\n              \"port\": 80,\n              \"scheme\": \"HTTP\",\n              \"httpHeaders\": [\n                {\n                  \"name\": \"x-auth-token\",\n                  \"value\": \"xxx\"\n                }\n              ]\n            },\n            \"initialDelaySeconds\": 0,\n            \"timeoutSeconds\": 1,\n            \"periodSeconds\": 10,\n            \"successThreshold\": 1,\n            \"failureThreshold\": 3\n          }\n        }\n      },\n      \"operation_id\": \"2361fba9-ee7e-405d-8b05-afc945a43e65\",\n      \"operated_at\": \"2023-02-16T07:07:23.193231Z\",\n      \"is_activated\": true,\n      \"is_using\": false\n    },\n    {\n      \"type\": \"customMetric\",\n      \"data\": {\n        \"metadata\": {\n          \"annotations\": {\n            \"deployBackend\": \"k8s\"\n          },\n          \"created_at\": \"0001-01-01T00:00:00Z\",\n          \"updated_at\": \"0001-01-01T00:00:00Z\"\n        },\n        \"spec\": {\n          \"port\": 2112,\n          \"path\": \"/metrics\",\n          \"metrics\": [\n            \"myapp_processed_ops_total\"\n          ]\n        },\n        \"ref\": {\n          \"id\": \"17b7f411-5a34-4319-abfc-34f6cf774a44\"\n        }\n      },\n      \"operation_id\": \"a79a7c8d-6d5e-41ec-892b-973d11f5e835\",\n      \"operated_at\": \"2023-08-30T11:21:22.222476Z\",\n      \"is_activated\": false,\n      \"is_using\": false\n    }\n  ]\n}"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
