# UpdateEdgeNode

修改边缘节点

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/edge-nodes/{{edge_node_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --edge_node_id
    required    string    path    节点id
  --automatic_upgrade
    optional    string    body    自动升级系统应用的节点开关，默认为关闭：OFF，IMMEDIATE表示节点开关打开
  --device_data_record.age
    optional    integer    body    老化时间，日志压缩文件名时间戳老于这个时间就会发生老化删除
  --device_data_record.disk_quota
    optional    integer    body    磁盘配额，单位MB，参考值，只能保证在这个值左右
  --device_data_record.state
    optional    string    body    配置开关，on启用数据打印，off不启用数据打印
  --ha_config.active_standby_config.master_interface_name
    optional    string    body    主节点网卡名称
  --ha_config.active_standby_config.slave_interface_name
    optional    string    body    备节点网卡名称
  --ha_config.active_standby_config.virtual_ip_address
    optional    string    body    网卡ip
  --ha_config.active_standby_config.virtual_ipv6_address
    optional    string    body    网卡ipv6地址
  --ha_config.active_standby_config.work_node
    optional    string    body    当前的工作节点，主节点还是备节点在工作，初始创建时工作节点为DEFAULT节点，(DEFAULT|MASTER|SLAVE)
  --ha_config.ha_type
    optional    string    body    节点高可用类型双活或者主备
  --hardware_model
    optional    string    body    网关型号
  --log_configs.[N].component
    optional    string    body    app:部署到边缘设备上的应用的日志, system 边缘设备上系统的日志
  --log_configs.[N].level
    optional    string    body    应用日志级别，可选项：on/off/trace/debug/info/warn/error/fatal，当type为LTS时有效。当选择非on/off的选项时，将只采集大于等于指定级别的日志。
  --log_configs.[N].rotate_num
    optional    integer    body    应用日志rotate个数，默认5，取值范围1-10
  --log_configs.[N].rotate_period
    optional    string    body    应用日志rotate周期，可选项： daily/monthly/weekly/yearly
  --log_configs.[N].size
    optional    integer    body    应用日志文件大小限制，单位MB，默认50，取值范围10-1000
  --log_configs.[N].type
    optional    string    body    LTS:将日志发送到LTS, local 本地日志
  --metric_report
    optional    string    body    omagent监控运维工具是否上报指标
  --name
    optional    string    body    边缘节点名称，只允许中、数字、英文大小写、中划线、下划线
  --npu_library_path
    optional    string    body    npu驱动动态库路径
  --offline_cache_configs.capacity
    optional    integer    body    节点离线缓存容量，单位MB，默认2048，取值范围500-1048576
  --offline_cache_configs.period
    optional    integer    body    节点离线缓存数据的储存天数，默认7，取值范围-1~14，-1表示存储天数没有限制
  --offline_cache_configs.publish_order
    optional    string    body    数据上报优先级，可选项：realtime_first实时数据优先sequential按时序上报，默认realtime_first
  --storage_period
    optional    integer    body    节点的存储周期，默认0天，取值范围0~7天，0天则不存储。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge UpdateEdgeNode/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge UpdateEdgeNode/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "automatic_upgrade": "string",
    "device_data_record": {
      "age": 0,
      "disk_quota": 0,
      "state": "off"
    },
    "ha_config": {
      "active_standby_config": {
        "master_interface_name": "eth0",
        "slave_interface_name": "eth0",
        "virtual_ip_address": "127.0.0.1",
        "virtual_ipv6_address": "ABCD:EF01:2345:6789:ABCD:EF01:2345:6789",
        "work_node": "DEFAULT"
      },
      "ha_type": "ACTIVE_STANDBY"
    },
    "hardware_model": "string",
    "log_configs": [
      {
        "component": "string",
        "level": "string",
        "rotate_num": 0,
        "rotate_period": "string",
        "size": 0,
        "type": "string"
      }
    ],
    "metric_report": "string",
    "name": "test-node",
    "npu_library_path": "/usr/local/Ascend/driver/lib64/",
    "offline_cache_configs": {
      "capacity": 0,
      "period": 0,
      "publish_order": "string"
    },
    "storage_period": 0
  },
  "path": {
    "edge_node_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge UpdateEdgeNode/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  log_configs.[N].size
    integer    应用日志文件大小限制，单位MB，默认50，取值范围10-1000
  log_configs.[N].level
    string    应用日志级别，可选项：on/off/trace/debug/info/warn/error/fatal，当type为LTS时有效。当选择非on/off的选项时，将只采集大于等于指定级别的日志。
  log_configs.[N].rotate_num
    integer    应用日志rotate个数，默认5，取值范围1-10
  log_configs.[N].rotate_period
    string    应用日志rotate周期，可选项： daily/monthly/weekly/yearly
  log_configs.[N].type
    string    LTS:将日志发送到LTS, local 本地日志
  log_configs.[N].component
    string    app:部署到边缘设备上的应用的日志, system 边缘设备上系统的日志
  ha_config.ha_type
    string    节点高可用类型双活或者主备
  ha_config.active_standby_config.work_node
    string    当前的工作节点，主节点还是备节点在工作，初始创建时工作节点为DEFAULT节点，(DEFAULT|MASTER|SLAVE)
  ha_config.active_standby_config.master_interface_name
    string    主节点网卡名称
  ha_config.active_standby_config.slave_interface_name
    string    备节点网卡名称
  ha_config.active_standby_config.virtual_ip_address
    string    网卡ip
  ha_config.active_standby_config.virtual_ipv6_address
    string    网卡ipv6地址
  edge_node_id
    string    边缘节点Id
  instance_id
    string    实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  product_id
    string    边缘节点关联的产品ID，用于唯一标识一个产品模型。
  product_name
    string    边缘节点关联的产品名称。
  space_id
    string    资源空间id，对应IOTDA云服务接口参数中的app_id。
  resource_spec_types.[N]
    array<string>    节点所购买的资源类型的列表
  resource_ids.[N]
    array<string>    资源id列表，创建节点时需绑定已购买的资源包，可以叠加节点功能。
  ips.[N]
    array<string>    边缘节点主机ip
  name
    string    边缘节点名称
  state
    string    边缘节点状态
  software_version
    string    边缘应用id，只允许数字、英文小写、中划线，且必须以字母或数字结尾
  create_time
    string    边缘节点创建时间
  update_time
    string    边缘节点更新时间
  os_name
    string    边缘节点操作系统。例如：Ubuntu 20.04；CentOS 7.9。不同于os_type边缘节点系统类型。
  arch
    string    边缘节点系统架构。包括：arm64，arm32，x86_64。
  host_name
    string    边缘节点主机名
  nics.[N].eth
    string    网卡信息，如eth0,eth1
  nics.[N].ip
    string    网卡ip
  nics.[N].mask_len
    integer    子网掩码的位数
  specification
    string    网络规格，如4 cores | 3867 MB
  ai_card_type
    string    AI加速卡类型，如昇腾AI加速卡NPU、图像处理加速卡GPU。
  npu_library_path
    string    npu驱动动态库路径
  container_version
    string    容器运行时版本
  type
    string    边缘节点类型：lite|advanced|standard。lite表示基础版边缘节点，advanced或standard表示专业版边缘节点。
  security_level
    string    节点的安全等级，MEDIUM边缘节数据上报不进行加密，HIGH对数据上报进行加密。
  reliability_level
    string    节点的可靠性等级，LOW表示中级别，MEDIUM表示高级别。详细功能请参考“用户指南>管理边缘节点>注册节点”。
  storage_period
    integer    节点的存储周期，默认0天，取值范围0~7天，0天则不存储。
  base_path.log_base_path
    string    节点日志根目录
  base_path.config_base_path
    string    节点配置根目录
  base_path.db_base_path
    string    节点数据存储根目录
  hardware_model
    string    注册节点网关配置
  offline_cache_configs.publish_order
    string    数据上报优先级，可选项：realtime_first实时数据优先 sequential按时序上报，默认realtime_first
  offline_cache_configs.period
    integer    节点离线缓存数据的储存天数，默认7，取值范围-1~14，-1表示存储天数没有限制
  offline_cache_configs.capacity
    integer    节点离线缓存容量，单位MB，默认2048，取值范围500-1048576
  offline_cache_configs.channel_cache_state
    string    路由转发开启离线缓存
  device_auth_info.auth_type
    string    边缘节点认证方式。
  device_auth_info.local_path.cert_path
    string    节点数字证书的本地存储路径。
  device_auth_info.local_path.key_path
    string    证书私钥的本地存储路径。
  device_data_format
    string    节点使用的数据格式，默认为iotda物模型1.0格式，可以选择属性平铺数据格式flat_json
  automatic_upgrade
    string    自动升级系统应用的节点开关，默认为关闭：OFF，IMMEDIATE表示节点开关打开
  device_data_record.disk_quota
    integer    磁盘配额，单位MB，参考值，只能保证在这个值左右
  device_data_record.age
    integer    老化时间，日志压缩文件名时间戳老于这个时间就会发生老化删除
  device_data_record.state
    string    配置开关，on启用数据打印，off不启用数据打印
  metric_report
    string    omagent监控运维工具是否上报指标
  iotda_south_access
    string    iotda南向接入地址
  tpm_info.manufacture_id
    string    厂商信息
  tpm_info.spec_version
    string    协议版本
  runtime_info.enable_tpm
    boolean    是否启用TPM
  os_type
    string    边缘节点系统类型。包括：generalLinux通用系统，openHarmony鸿蒙系统。
  node_group_id
    string    节点组ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "ai_card_type": "string",
  "arch": "string",
  "automatic_upgrade": "string",
  "base_path": {
    "config_base_path": "string",
    "db_base_path": "string",
    "log_base_path": "string"
  },
  "container_version": "17.0.1",
  "create_time": "string",
  "device_auth_info": {
    "auth_type": "CERTIFICATES",
    "local_path": {
      "cert_path": "/opt/device-cert/cert.pem",
      "key_path": "/opt/device-cert/key.pem"
    }
  },
  "device_data_format": "string",
  "device_data_record": {
    "age": 1,
    "disk_quota": 512,
    "state": "off"
  },
  "edge_node_id": "string",
  "ha_config": {
    "active_standby_config": {
      "master_interface_name": "eth0",
      "slave_interface_name": "eth0",
      "virtual_ip_address": "127.0.0.1",
      "virtual_ipv6_address": "ABCD:EF01:2345:6789:ABCD:EF01:2345:6789",
      "work_node": "DEFAULT"
    },
    "ha_type": "ACTIVE_STANDBY"
  },
  "hardware_model": "string",
  "host_name": "string",
  "instance_id": "string",
  "iotda_south_access": "100.94.18.123:8883",
  "ips": [
    "string"
  ],
  "log_configs": [
    {
      "component": "app",
      "level": "on",
      "rotate_num": 5,
      "rotate_period": "daily",
      "size": 50,
      "type": "LTS"
    }
  ],
  "metric_report": "string",
  "name": "string",
  "nics": [
    {
      "eth": "string",
      "ip": "string",
      "mask_len": 24
    }
  ],
  "node_group_id": "test_node_group_id",
  "npu_library_path": "/usr/local/Ascend/driver/lib64/",
  "offline_cache_configs": {
    "capacity": 2048,
    "channel_cache_state": "str",
    "period": 7,
    "publish_order": "realtime_first"
  },
  "os_name": "string",
  "os_type": "generalLinux",
  "product_id": "string",
  "product_name": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "reliability_level": "LOW",
  "resource_ids": [
    "jeQDJQZltU8iKgFFoW060F5SGZka"
  ],
  "resource_spec_types": [
    "iotedge.campus.1000tps.10000device"
  ],
  "runtime_info": {
    "enable_tpm": false
  },
  "security_level": "HIGH",
  "software_version": "1.0.0",
  "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "specification": "string",
  "state": "string",
  "storage_period": 7,
  "tpm_info": {
    "manufacture_id": "string",
    "spec_version": "string"
  },
  "type": "string",
  "update_time": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
