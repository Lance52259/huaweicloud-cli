# UpdateEdgeNode

该API用于更新边缘节点。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`PUT /v2/{{project_id}}/edgemgr/nodes/{{node_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --node_id
    required    string    path    边缘节点ID
  --node.attributes.[N].key
    optional    string    body    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  --node.attributes.[N].value
    optional    string    body    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  --node.description
    optional    string    body    边缘节点描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  --node.log_configs.[N].component
    optional    string    body    - app：部署到边缘节点上的应用的日志
    - system：边缘节点上系统的日志
  --node.log_configs.[N].id
    optional    string    body    数据库保存的主键，不需要关注此字段。
  --node.log_configs.[N].level
    optional    string    body    - 当type为LTS时，应用级日志可配置为On或Off；系统级日志可配置为Off/Error/Warning/Info/Debug；
    - 当type为local时，无需配置level。
  --node.log_configs.[N].rotate_num
    optional    integer    body    应用日志rotate个数，默认5，取值范围1-10。
  --node.log_configs.[N].rotate_period
    optional    string    body    应用日志rotate周期，可选项：
    - daily
    - monthly
    - weekly
    - yearly
  --node.log_configs.[N].size
    optional    integer    body    应用日志文件大小限制，单位MB，默认50，取值范围10-1000。
  --node.log_configs.[N].type
    optional    string    body    - LTS：将日志发送到AOM
    - local：本地日志
  --node.ntp_servers.[N]
    optional    array<string>    body    NTP服务器地址，每个节点最多仅能配置两个。
```

## 请求示例

1. 执行 `hcloud IEF UpdateEdgeNode --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF UpdateEdgeNode --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "node": {
      "attributes": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "description": "value",
      "log_configs": [
        {
          "component": "value",
          "id": "value",
          "level": "value",
          "rotate_num": 1,
          "rotate_period": "value",
          "size": 1,
          "type": "value"
        }
      ],
      "ntp_servers": [
        {}
      ]
    }
  },
  "path": {
    "node_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud IEF UpdateEdgeNode --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  node.id
    string    边缘节点ID
  node.name
    string    边缘节点名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
    Name为必填字段，且本账号中唯一。
  node.description
    string    边缘节点描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  node.created_at
    string    创建时间
  node.updated_at
    string    更新时间
  node.project_id
    string    项目ID
  node.private_key
    string    私钥
  node.certificate
    string    证书
  node.ca
    string    根证书
  node.state
    string    边缘节点状态
    - UNCONNECTED（未注册）
    - RUNNING（运行中）
    - FAIL（故障）
    - STOPPED（停用）
    - UPGRADING（升级中）
    - FREEZE（冻结）
  node.package
    string    将证书文件certificate/ca/private_key打成.tar.gz包后用base64编码的字符串。
    使用时请使用base64解码成.tar.gz包。
  node.master_addr
    string    云端服务URL
  node.cpu
    integer    边缘节点CPU核心数
  node.memory
    integer    边缘节点内存大小，单位M
  node.os_name
    string    边缘节点操作系统名称
  node.os_version
    string    边缘节点操作系统版本
  node.pause_docker_image
    string    pause容器镜像URL
  node.arch
    string    边缘节点架构
  node.os_type
    string    边缘节点操作系统类型
  node.deployment_num
    integer    部署在该边缘节点上的应用实例个数
  node.enable_gpu
    boolean    边缘节点是否开启GPU，默认为false
  node.log_configs.[N].id
    string    数据库保存的主键，不需要关注此字段。
  node.log_configs.[N].size
    integer    应用日志文件大小限制，单位MB，默认50，取值范围10-1000。
  node.log_configs.[N].level
    string    - 当type为LTS时，应用级日志可配置为On或Off；系统级日志可配置为Off/Error/Warning/Info/Debug；
    - 当type为local时，无需配置level。
  node.log_configs.[N].rotate_num
    integer    应用日志rotate个数，默认5，取值范围1-10。
  node.log_configs.[N].rotate_period
    string    应用日志rotate周期，可选项：
    - daily
    - monthly
    - weekly
    - yearly
  node.log_configs.[N].type
    string    - LTS：将日志发送到AOM
    - local：本地日志
  node.log_configs.[N].component
    string    - app：部署到边缘节点上的应用的日志
    - system：边缘节点上系统的日志
  node.device_infos.[N].relation
    string    设备和节点关系的名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  node.device_infos.[N].comment
    string    设备和节点关系的描述，最大长度64，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  node.device_infos.[N].device_ids.[N]
    array<string>    设备ID列表
  node.edged_version
    string    edged版本
  node.gpu_num
    integer    gpu个数
  node.host_ips.[N]
    array<string>    主机IP，默认返回eth0网卡的IP。
  node.relation
    string    与device绑定关系名称（通过device id查询node时有值）
  node.comment
    string    与device绑定关系描述（通过device id查询node时有值）
  node.gpu_info.[N].name
    string    GPU名称
  node.gpu_info.[N].type
    string    GPU类型
  node.gpu_info.[N].capacity
    string    GPU memory大小，单位MB
  node.device_num
    integer    关联设备数量
  node.enable_npu
    boolean    边缘节点是否开启NPU，true表示开启，false表示不开启，默认为false
  node.npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  node.nics.[N].interface
    string    边缘节点网卡名称
  node.nics.[N].ip
    string    上述网卡对应的IPv4地址
  node.host_name
    string    边缘节点主机名
  node.ief_node_version
    string    边缘节点版本
  node.upgrade_flag
    boolean    是否能升级的标志
    - true：需要升级
    - false：不需要升级
  node.product_id
    string    产品ID（通过产品证书方式纳管）
  node.group_ids.[N]
    array<string>    节点组ID（一个节点属于多个节点组）
  node.upgrade_history.[N].id
    integer    节点升级或安装历史版本id
  node.upgrade_history.[N].from_version
    string    节点升级前节点上edgecore版本号，形式如2.1.0，其中每一位都是整数
  node.upgrade_history.[N].to_version
    string    节点升级或安装后节点行edgecore版本号，形式如2.1.0，其中每一位都是整数
  node.upgrade_history.[N].upgrade_time
    integer    节点升级或安装的十位时间戳
  node.upgrade_history.[N].result
    string    节点升级或安装状态，包含
    - install_success：边缘节点安装成功
    - upgrade_success：边缘节点升级成功
    - install_failed：边缘节点安装失败
    - upgrade_failed：边缘节点升级失败
    - upgrade_failed_rollback_success：边缘节点升级失败回滚成功
    - upgrade_failed_rollback_failed：边缘节点升级失败回滚失败
  node.upgrade_history.[N].dur_time
    integer    节点升级所消耗的时间
  node.attributes.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  node.attributes.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  node.docker_enable
    boolean    节点是否开启Docker
  node.mqtt_mode
    string    mqtt集成模式
    - internal：edgecore内置mqtt
    - external：外置开源mqtt
  node.mqtt_external
    string    外置开源mqtt地址
  node.mqtt_internal
    string    edgecore内置的mqtt地址
  node.node_type
    string    节点类型，默认为空，非空时为小站节点
  node.ntp_configs.ntp_enabled
    boolean    ntp服务是否开启
  node.ntp_configs.ntp_servers.[N]
    array<string>    ntp server地址
  node.error_reason
    string    节点故障原因
  node.tags.[N].key
    string    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  node.tags.[N].value
    string    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  node.npu_num
    integer    NPU数量
  node.npu_info.[N].name
    string    NPU名称
  node.npu_info.[N].type
    string    NPU类型
  node.npu_info.[N].capacity
    string    NPU memory大小
  node.npu_info.[N].driver_version
    string    NPU驱动版本
  node.container_runtime_version
    string    容器运行时版本
  node.identifier
    string    边缘节点使用token注册时的凭证
  node.purchase_id
    string    IEC/IES节点id
  node.state_details.register_stat
    string    IEC/IES节点注册状态
  node.state_details.purchase_stat
    string    IEC/IES节点状态
  node.state_details.purchase_error
    string    IEC/IES节点错误信息
  node.cert_remaining_valid_time
    integer    证书有效期持续时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node": {
    "arch": null,
    "ca": null,
    "certificate": null,
    "container_runtime_version": null,
    "cpu": null,
    "created_at": "2018-11-08T04:03:43.215561+08:00",
    "deployment_num": 0,
    "description": "This is a new test node.",
    "device_infos": [],
    "device_num": 1,
    "edged_version": null,
    "enable_gpu": false,
    "gpu_info": [],
    "gpu_num": null,
    "host_ips": [],
    "host_name": null,
    "id": "59710cd5-2ade-4b87-b2f8-5752f308a25b",
    "ief_node_version": null,
    "log_configs": [
      {
        "component": "app",
        "id": "79a1d6fb-4411-4e7e-8d15-b3d5c1b8612b",
        "level": "off",
        "rotate_num": null,
        "rotate_period": null,
        "size": null,
        "type": "LTS"
      },
      {
        "component": "system",
        "id": "7e6419ac-05e8-4264-a082-f0824cbcd3bb",
        "level": null,
        "rotate_num": 5,
        "rotate_period": "daily",
        "size": 50,
        "type": "local"
      },
      {
        "component": "system",
        "id": "b5150a39-325a-4872-8b1c-d4585424875e",
        "level": "off",
        "rotate_num": null,
        "rotate_period": null,
        "size": null,
        "type": "LTS"
      },
      {
        "component": "app",
        "id": "4a19d570-05b6-49e5-9851-cc25f33eb1c3",
        "level": "on",
        "rotate_num": 5,
        "rotate_period": "daily",
        "size": 100,
        "type": "local"
      }
    ],
    "memory": null,
    "name": "node_test7",
    "os_name": null,
    "os_type": null,
    "os_version": null,
    "package": null,
    "pause_docker_image": null,
    "private_key": null,
    "project_id": "{project_id}",
    "state": "UNCONNECTED",
    "updated_at": "2018-11-08T04:11:02.138839+08:00",
    "upgrade_history": []
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
