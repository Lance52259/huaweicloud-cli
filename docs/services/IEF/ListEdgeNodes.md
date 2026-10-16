# ListEdgeNodes

该API用于查询边缘节点。
- 如果不携带任何检索参数，将返回该租户的所有边缘节点信息。
- app_name和tags不支持复合查询，如果同时存在则返回tags查询结果，可以同时携带多个其他检索参数，可同时生效。

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/edgemgr/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --app_name
    optional    string    query    按应用名称查找
  --device_id
    optional    string    query    按终端设备ID查找
  --device_name
    optional    string    query    按绑定终端设备名称查找
  --group_id
    optional    string    query    按边缘节点组ID查找。仅支持在铂金版实例中使用
  --limit
    optional    string    query    每页显示的条目数量，取值范围1~1000，默认为500
  --name
    optional    string    query    边缘节点名称，模糊匹配
  --offset
    optional    string    query    查询的起始位置，取值范围为非负整数，默认为0
  --sort
    optional    string    query    显示的条目排列顺序，使用:分隔参考值和顺序，
    如sort=created_at%3Adesc表示根据创建时间逆序排列
  --state
    optional    string    query    按边缘节点状态查找，节点状态可选项：
    - RUNNING：运行中
    - FAIL：故障
    - UPGRADING：升级中
    - STOPPED：已停用
    - UNCONNECTED：未纳管
  --tags
    optional    string    query    标签的key和value通过点连接，
    多个标签通过逗号连接，如：tags=key1.value1,key2.value2
```

## 请求示例

1. 执行 `hcloud IEF ListEdgeNodes --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF ListEdgeNodes --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "app_name": "value",
    "device_id": "value",
    "device_name": "value",
    "group_id": "value",
    "limit": "value",
    "name": "value",
    "offset": "value",
    "sort": "value",
    "state": "value",
    "tags": "value"
  }
}
```

```bash
hcloud IEF ListEdgeNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodes.[N].id
    string    边缘节点ID
  nodes.[N].name
    string    边缘节点名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
    Name为必填字段，且本账号中唯一。
  nodes.[N].description
    string    边缘节点描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  nodes.[N].created_at
    string    创建时间
  nodes.[N].updated_at
    string    更新时间
  nodes.[N].project_id
    string    项目ID
  nodes.[N].private_key
    string    私钥
  nodes.[N].certificate
    string    证书
  nodes.[N].ca
    string    根证书
  nodes.[N].state
    string    边缘节点状态
    - UNCONNECTED（未注册）
    - RUNNING（运行中）
    - FAIL（故障）
    - STOPPED（停用）
    - UPGRADING（升级中）
    - FREEZE（冻结）
  nodes.[N].package
    string    将证书文件certificate/ca/private_key打成.tar.gz包后用base64编码的字符串。
    使用时请使用base64解码成.tar.gz包。
  nodes.[N].master_addr
    string    云端服务URL
  nodes.[N].cpu
    integer    边缘节点CPU核心数
  nodes.[N].memory
    integer    边缘节点内存大小，单位M
  nodes.[N].os_name
    string    边缘节点操作系统名称
  nodes.[N].os_version
    string    边缘节点操作系统版本
  nodes.[N].pause_docker_image
    string    pause容器镜像URL
  nodes.[N].arch
    string    边缘节点架构
  nodes.[N].os_type
    string    边缘节点操作系统类型
  nodes.[N].deployment_num
    integer    部署在该边缘节点上的应用实例个数
  nodes.[N].enable_gpu
    boolean    边缘节点是否开启GPU，默认为false
  nodes.[N].log_configs.[N].id
    string    数据库保存的主键，不需要关注此字段。
  nodes.[N].log_configs.[N].size
    integer    应用日志文件大小限制，单位MB，默认50，取值范围10-1000。
  nodes.[N].log_configs.[N].level
    string    - 当type为LTS时，应用级日志可配置为On或Off；系统级日志可配置为Off/Error/Warning/Info/Debug；
    - 当type为local时，无需配置level。
  nodes.[N].log_configs.[N].rotate_num
    integer    应用日志rotate个数，默认5，取值范围1-10。
  nodes.[N].log_configs.[N].rotate_period
    string    应用日志rotate周期，可选项：
    - daily
    - monthly
    - weekly
    - yearly
  nodes.[N].log_configs.[N].type
    string    - LTS：将日志发送到AOM
    - local：本地日志
  nodes.[N].log_configs.[N].component
    string    - app：部署到边缘节点上的应用的日志
    - system：边缘节点上系统的日志
  nodes.[N].device_infos.[N].relation
    string    设备和节点关系的名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  nodes.[N].device_infos.[N].comment
    string    设备和节点关系的描述，最大长度64，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  nodes.[N].device_infos.[N].device_ids.[N]
    array<string>    设备ID列表
  nodes.[N].edged_version
    string    edged版本
  nodes.[N].gpu_num
    integer    gpu个数
  nodes.[N].host_ips.[N]
    array<string>    主机IP，默认返回eth0网卡的IP。
  nodes.[N].relation
    string    与device绑定关系名称（通过device id查询node时有值）
  nodes.[N].comment
    string    与device绑定关系描述（通过device id查询node时有值）
  nodes.[N].gpu_info.[N].name
    string    GPU名称
  nodes.[N].gpu_info.[N].type
    string    GPU类型
  nodes.[N].gpu_info.[N].capacity
    string    GPU memory大小，单位MB
  nodes.[N].device_num
    integer    关联设备数量
  nodes.[N].enable_npu
    boolean    边缘节点是否开启NPU，true表示开启，false表示不开启，默认为false
  nodes.[N].npu_type
    string    NPU类型，支持D310、D310B，支持填写：
    - D310：D310类型
    - D310B：D310B类型
    - 空值：D310类型。
  nodes.[N].nics.[N].interface
    string    边缘节点网卡名称
  nodes.[N].nics.[N].ip
    string    上述网卡对应的IPv4地址
  nodes.[N].host_name
    string    边缘节点主机名
  nodes.[N].ief_node_version
    string    边缘节点版本
  nodes.[N].upgrade_flag
    boolean    是否能升级的标志
    - true：需要升级
    - false：不需要升级
  nodes.[N].product_id
    string    产品ID（通过产品证书方式纳管）
  nodes.[N].group_ids.[N]
    array<string>    节点组ID（一个节点属于多个节点组）
  nodes.[N].upgrade_history.[N].id
    integer    节点升级或安装历史版本id
  nodes.[N].upgrade_history.[N].from_version
    string    节点升级前节点上edgecore版本号，形式如2.1.0，其中每一位都是整数
  nodes.[N].upgrade_history.[N].to_version
    string    节点升级或安装后节点行edgecore版本号，形式如2.1.0，其中每一位都是整数
  nodes.[N].upgrade_history.[N].upgrade_time
    integer    节点升级或安装的十位时间戳
  nodes.[N].upgrade_history.[N].result
    string    节点升级或安装状态，包含
    - install_success：边缘节点安装成功
    - upgrade_success：边缘节点升级成功
    - install_failed：边缘节点安装失败
    - upgrade_failed：边缘节点升级失败
    - upgrade_failed_rollback_success：边缘节点升级失败回滚成功
    - upgrade_failed_rollback_failed：边缘节点升级失败回滚失败
  nodes.[N].upgrade_history.[N].dur_time
    integer    节点升级所消耗的时间
  nodes.[N].attributes.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  nodes.[N].attributes.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  nodes.[N].docker_enable
    boolean    节点是否开启Docker
  nodes.[N].mqtt_mode
    string    mqtt集成模式
    - internal：edgecore内置mqtt
    - external：外置开源mqtt
  nodes.[N].mqtt_external
    string    外置开源mqtt地址
  nodes.[N].mqtt_internal
    string    edgecore内置的mqtt地址
  nodes.[N].node_type
    string    节点类型，默认为空，非空时为小站节点
  nodes.[N].ntp_configs.ntp_enabled
    boolean    ntp服务是否开启
  nodes.[N].ntp_configs.ntp_servers.[N]
    array<string>    ntp server地址
  nodes.[N].error_reason
    string    节点故障原因
  nodes.[N].tags.[N].key
    string    键。最大长度36个unicode字符。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  nodes.[N].tags.[N].value
    string    值。每个值最大长度43个unicode字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。
    不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”。
  nodes.[N].npu_num
    integer    NPU数量
  nodes.[N].npu_info.[N].name
    string    NPU名称
  nodes.[N].npu_info.[N].type
    string    NPU类型
  nodes.[N].npu_info.[N].capacity
    string    NPU memory大小
  nodes.[N].npu_info.[N].driver_version
    string    NPU驱动版本
  nodes.[N].container_runtime_version
    string    容器运行时版本
  nodes.[N].identifier
    string    边缘节点使用token注册时的凭证
  nodes.[N].purchase_id
    string    IEC/IES节点id
  nodes.[N].state_details.register_stat
    string    IEC/IES节点注册状态
  nodes.[N].state_details.purchase_stat
    string    IEC/IES节点状态
  nodes.[N].state_details.purchase_error
    string    IEC/IES节点错误信息
  nodes.[N].cert_remaining_valid_time
    integer    证书有效期持续时间
  count
    integer    满足条件的边缘节点个数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "nodes": [
    {
      "arch": "x86_64",
      "attributes": [],
      "ca": null,
      "certificate": null,
      "comment": null,
      "container_runtime_version": "docker://19.03.0",
      "cpu": 1,
      "created_at": "2019-05-16T06:19:10.303502+08:00",
      "deployment_num": 0,
      "description": "",
      "device_infos": [],
      "device_num": 0,
      "docker_enable": true,
      "edged_version": "2.6.0",
      "enable_gpu": false,
      "enable_npu": false,
      "error_reason": null,
      "gpu_info": [],
      "gpu_num": 0,
      "host_ips": [
        "10.0.0.41"
      ],
      "host_name": "iefnode",
      "id": "699de693-8493-4912-89dc-882134c5bf13",
      "ief_node_version": "2.6.0",
      "log_configs": [],
      "memory": 990,
      "mqtt_external": null,
      "mqtt_internal": "tls://0.0.0.0:8883",
      "mqtt_mode": "internal",
      "name": "ief-node",
      "nics": [
        {
          "interface": "eth0",
          "ip": "10.0.0.41"
        }
      ],
      "node_type": null,
      "npu_type": "",
      "ntp_configs": {
        "ntp_enabled": true,
        "ntp_servers": [
          "10.127.1.0",
          "ntp.myhuaweicloud.com"
        ]
      },
      "os_name": "CentOS Linux 7 (Core)",
      "os_type": "linux",
      "os_version": "3.10.0-957.21.3.el7.x86_64",
      "package": null,
      "pause_docker_image": null,
      "private_key": null,
      "product_id": null,
      "project_id": "",
      "relation": null,
      "state": "RUNNING",
      "updated_at": "2019-07-24T03:52:53.545185+08:00",
      "upgrade_history": [
        {
          "id": 0,
          "result": "install_success",
          "to_version": "2.3.0",
          "upgrade_time": 1557987888
        },
        {
          "dur_time": 2248264,
          "from_version": "2.3.0",
          "id": 1,
          "result": "install_success",
          "to_version": "2.3.0",
          "upgrade_time": 1560236152
        },
        {
          "dur_time": 87129,
          "from_version": "2.3.0",
          "id": 2,
          "result": "install_success",
          "to_version": "2.3.0",
          "upgrade_time": 1560323281
        },
        {
          "dur_time": 158246,
          "from_version": "2.3.0",
          "id": 3,
          "result": "install_success",
          "to_version": "2.3.0",
          "upgrade_time": 1560481527
        },
        {
          "dur_time": 1466742,
          "from_version": "2.3.0",
          "id": 4,
          "result": "install_success",
          "to_version": "2.5.0",
          "upgrade_time": 1561948269
        },
        {
          "dur_time": 884941,
          "from_version": "2.5.0",
          "id": 5,
          "result": "install_success",
          "to_version": "2.5.0",
          "upgrade_time": 1562833210
        },
        {
          "dur_time": 1106868,
          "from_version": "2.5.0",
          "id": 6,
          "result": "install_success",
          "to_version": "2.6.0",
          "upgrade_time": 1563940078
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
