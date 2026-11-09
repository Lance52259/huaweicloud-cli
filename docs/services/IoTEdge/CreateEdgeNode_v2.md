# CreateEdgeNode

创建边缘节点

- 云服务：IoTEdge（IoTEdge）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/edge-nodes`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --name
    required    string    body    边缘节点名称，只允许中、数字、英文大小写、中划线、下划线
  --type
    required    string    body    边缘节点类型：lite|advanced|standard。lite表示基础版边缘节点，advanced或standard表示专业版边缘节点。
  --ai_card_type
    optional    string    body    AI加速卡类型，如昇腾AI加速卡NPU、图像处理加速卡GPU。
  --apps.[N].app_version
    optional    string    body    边缘应用版本，只允许数字、英文小写、中划线，且必须以字母或数字结尾
  --apps.[N].edge_app_id
    optional    string    body    边缘应用id，只允许数字、英文小写、中划线，且必须以字母或数字结尾
  --arch
    optional    string    body    边缘节点系统架构。包括：arm64，arm32，x86_64。
  --automatic_upgrade
    optional    string    body    自动升级系统应用的节点开关，默认为关闭：OFF，IMMEDIATE表示节点开关打开
  --base_path.config_base_path
    optional    string    body    节点配置根目录
  --base_path.db_base_path
    optional    string    body    节点数据存储根目录
  --base_path.log_base_path
    optional    string    body    节点日志根目录
  --device_auth_info.auth_type
    optional    string    body    边缘节点认证方式。
  --device_auth_info.fingerprint
    optional    string    body    证书指纹，认证类型使用证书认证接入(CERTIFICATES)需填写该字段。
  --device_auth_info.local_path.cert_path
    optional    string    body    节点数字证书的本地存储路径。
  --device_auth_info.local_path.key_path
    optional    string    body    证书私钥的本地存储路径。
  --device_data_format
    optional    string    body    节点使用的数据格式，默认为iotda物模型1.0格式，可以选择属性平铺数据格式flat_json
  --device_data_record.age
    optional    integer    body    老化时间，日志压缩文件名时间戳老于这个时间就会发生老化删除
  --device_data_record.disk_quota
    optional    integer    body    磁盘配额，单位MB，参考值，只能保证在这个值左右
  --device_data_record.state
    optional    string    body    配置开关，on启用数据打印，off不启用数据打印
  --edge_node_id
    optional    string    body    边缘节点ID
  --hardware_model
    optional    string    body    网关型号
  --instance_id
    optional    string    body    实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  --iotda_south_access
    optional    string    body    iotda的南向接入地址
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
  --network_access_point
    optional    string    body    网络接入方式类型
  --npu_library_path
    optional    string    body    npu驱动动态库路径
  --offline_cache_configs.capacity
    optional    integer    body    节点离线缓存容量，单位MB，默认2048，取值范围500-1048576
  --offline_cache_configs.channel_cache_state
    optional    string    body    路由转发开启离线缓存
  --offline_cache_configs.period
    optional    integer    body    节点离线缓存数据的储存天数，默认7，取值范围-1~14，-1表示存储天数没有限制
  --offline_cache_configs.publish_order
    optional    string    body    数据上报优先级，可选项：realtime_first实时数据优先 sequential按时序上报，默认realtime_first
  --os_type
    optional    string    body    边缘节点系统类型。包括：generalLinux通用系统，openHarmony鸿蒙系统。
  --reliability_level
    optional    string    body    节点的可靠性等级，LOW表示中级别，MEDIUM表示高级别。详细功能请参考“用户指南>管理边缘节点>注册节点”。
  --resource_ids.[N]
    optional    array<string>    body    资源id列表，创建节点时需绑定已购买的资源包，资源可叠加。
  --security_level
    optional    string    body    节点的安全等级，MEDIUM表示本地明文存储，HIGH表示本地加密存储。
  --space_id
    optional    string    body    资源空间id，对应IOTDA云服务接口参数中的app_id。
  --storage_period
    optional    integer    body    节点的存储周期，默认0天，取值范围0~7天，0天则不存储。
  --time_out
    optional    integer    body    验证码的有效时间单位秒，默认1800秒，范围为1~864000，过期后平台会随机生成。
  --verify_code
    optional    string    body    边缘节点注册使用的验证码，如果不输入则平台随机生成。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IoTEdge CreateEdgeNode/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IoTEdge CreateEdgeNode/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ai_card_type": "string",
    "apps": [
      {
        "app_version": "string",
        "edge_app_id": "string"
      }
    ],
    "arch": "string",
    "automatic_upgrade": "string",
    "base_path": {
      "config_base_path": "string",
      "db_base_path": "string",
      "log_base_path": "string"
    },
    "device_auth_info": {
      "auth_type": "CERTIFICATES",
      "fingerprint": "8D903AC66E0ECA7843B6EEFB50F770537C051EC3C976FD3ED3AFBECC1CC92A29",
      "local_path": {
        "cert_path": "/opt/device-cert/cert.pem",
        "key_path": "/opt/device-cert/key.pem"
      }
    },
    "device_data_format": "string",
    "device_data_record": {
      "age": 0,
      "disk_quota": 0,
      "state": "off"
    },
    "edge_node_id": "string",
    "hardware_model": "string",
    "instance_id": "string",
    "iotda_south_access": "100.94.18.123:8883",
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
    "network_access_point": "string",
    "npu_library_path": "/usr/local/Ascend/driver/lib64/",
    "offline_cache_configs": {
      "capacity": 0,
      "channel_cache_state": "string",
      "period": 0,
      "publish_order": "string"
    },
    "os_type": "string",
    "reliability_level": "LOW",
    "resource_ids": [
      {}
    ],
    "security_level": "HIGH",
    "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
    "storage_period": 0,
    "time_out": 0,
    "type": "string",
    "verify_code": "string"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IoTEdge CreateEdgeNode/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  edge_node_id
    string    边缘节点ID
  name
    string    边缘节点名称
  instance_id
    string    实例ID。物理多租下各实例的唯一标识，一般华为云租户无需携带该参数，仅在物理多租场景下从管理面访问API时需要携带该参数。
  space_id
    string    资源空间id，对应IOTDA云服务接口参数中的app_id。
  product_id
    string    边缘节点关联的产品ID，用于唯一标识一个产品模型。
  product_name
    string    边缘节点关联的产品名称。
  state
    string    边缘节点状态UNINSTALLED|INSTALLED|OFFLINE|ONLINE|DELETING|FROZEN
  type
    string    边缘节点类型：lite|advanced|standard。lite表示基础版边缘节点，advanced或standard表示专业版边缘节点。
  installer_version
    string    安装文件版本
  base_path.log_base_path
    string    节点日志根目录
  base_path.config_base_path
    string    节点配置根目录
  base_path.db_base_path
    string    节点数据存储根目录
  resource_ids.[N]
    array<string>    资源id列表，创建节点时需绑定已购买的资源包，可以叠加节点功能。
  ips.[N]
    array<string>    边缘节点ip列表
  create_time
    string    边缘节点创建时间
  hardware_model
    string    注册节点网关配置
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
  os_type
    string    边缘节点系统类型。包括：generalLinux通用系统，openHarmony鸿蒙系统。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "automatic_upgrade": "OFF",
  "base_path": {
    "config_base_path": "string",
    "db_base_path": "string",
    "log_base_path": "string"
  },
  "create_time": "2020-05-28T11:31:29.740Z",
  "device_data_format": "iotda_1.0",
  "edge_node_id": "string",
  "hardware_model": "string",
  "installer_version": "string",
  "instance_id": "string",
  "iotda_south_access": "100.94.18.123:8883",
  "ips": [
    "string"
  ],
  "name": "string",
  "os_type": "generalLinux",
  "product_id": "string",
  "product_name": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "resource_ids": [
    "jeQDJQZltU8iKgFFoW060F5SGZka"
  ],
  "space_id": "jeQDJQZltU8iKgFFoW060F5SGZka",
  "state": "string",
  "type": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
