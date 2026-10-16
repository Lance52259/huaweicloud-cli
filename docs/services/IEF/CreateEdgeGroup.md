# CreateEdgeGroup

创建边缘节点组。该API只能在铂金版实例中使用

- 云服务：IEF（IEF）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/edgemgr/groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --ief-instance-id
    optional    string    header    铂金版实例ID，专业版实例为空值
  --name
    required    string    body    节点组名称。只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  --description
    optional    string    body    节点组描述。最大长度255个字符
  --device_ids.[N]
    optional    array<string>    body    节点组绑定的终端设备ID列表
  --node_ids.[N]
    optional    array<string>    body    节点组绑定的节点ID列表
  --tags.[N].key
    optional    string    body    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  --tags.[N].value
    optional    string    body    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
```

## 请求示例

1. 执行 `hcloud IEF CreateEdgeGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEF CreateEdgeGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "device_ids": [
      {}
    ],
    "name": "value",
    "node_ids": [
      {}
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud IEF CreateEdgeGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  id
    string    边缘节点组ID
  name
    string    边缘节点组名称，小写英文字母、数字、中划线，以小写字母或数字开头，最大长度为32个字符，不能为空
  description
    string    描述
  created_at
    string    创建时间
  updated_at
    string    更新时间
  project_id
    string    边缘节点组所属的项目ID
  iam_role
    string    边缘节点组所属账号的IAM权限，没有铂金版权限的账号无法使用节点组功能
  cpu
    integer    边缘节点组CPU总数，为边缘节点组所绑定的边缘节点的CPU数目之和
  memory
    integer    边缘节点组内存总数，为边缘节点组所绑定的边缘节点的内存之和
  gpu_num
    integer    边缘节点组GPU总数，为边缘节点组所绑定的边缘节点的GPU数目之和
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
  deployments.[N].id
    string    应用部署uuid
  deployments.[N].name
    string    应用部署名称，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾
  deployments.[N].description
    string    应用部署描述，最大长度255，不允许^ ~ # $ % & * < > ( ) [ ] { } ' " \
  deployments.[N].project_id
    string    项目ID
  deployments.[N].created_at
    string    应用部署创建时间
  deployments.[N].updated_at
    string    应用部署更新时间
  attributes.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  attributes.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  tags.[N].key
    string    节点属性的key值，长度取值范围为1~128， 仅允许大小写英文字母、数字、下划线、中划线
  tags.[N].value
    string    节点属性的value值，长度取值范围为1~256， 仅允许大小写英文字母、数字、下划线、中划线
  success_node_add.[N]
    array<string>    绑定操作成功的节点ID列表
  success_node_del.[N]
    array<string>    解绑操作成功的节点ID列表
  failed_node_add.[N]
    array<string>    绑定操作失败的节点ID列表
  failed_node_del.[N]
    array<string>    解绑操作失败的节点ID列表
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "attributes": [],
  "cpu": 5,
  "created_at": "2022-06-07 08:21:05.794205 +0000 UTC",
  "deployments": [],
  "description": "",
  "failed_node_add": null,
  "failed_node_del": null,
  "gpu_num": 0,
  "iam_role": "",
  "id": "e4f9c0d6-e1d7-41d5-a108-f38aa8372ffd",
  "memory": 8595,
  "name": "test1",
  "nodes": [
    {
      "arch": "x86_64",
      "attributes": null,
      "ca": "",
      "cert_remaining_valid_time": 0,
      "certificate": "",
      "comment": "",
      "container_runtime_version": "",
      "cpu": 1,
      "created_at": "2022-08-05 02:14:52.351802 +0000 UTC",
      "deployment_num": 1,
      "description": "",
      "device_infos": null,
      "device_num": 2,
      "docker_enable": null,
      "edged_version": "2.1.0",
      "enable_gpu": false,
      "enable_npu": false,
      "error_reason": "",
      "gpu_info": [],
      "gpu_num": 0,
      "host_ips": [
        "192.168.0.x"
      ],
      "host_name": "test1",
      "id": "024e05a8-89bf-46d8-b298-700a2af69605",
      "ief_node_version": "2.3.0",
      "log_configs": [
        {
          "component": "app",
          "id": "",
          "level": "on",
          "rotate_num": 5,
          "rotate_period": "yearly",
          "size": 50,
          "type": "LTS"
        },
        {
          "component": "system",
          "id": "",
          "level": "info",
          "rotate_num": 5,
          "rotate_period": "yearly",
          "size": 50,
          "type": "LTS"
        },
        {
          "component": "app",
          "id": "",
          "level": "",
          "rotate_num": 5,
          "rotate_period": "daily",
          "size": 50,
          "type": "local"
        },
        {
          "component": "system",
          "id": "",
          "level": "info",
          "rotate_num": 5,
          "rotate_period": "daily",
          "size": 50,
          "type": "local"
        }
      ],
      "master_addr": "xxx/xxx",
      "memory": 990,
      "mqtt_external": "",
      "mqtt_internal": "",
      "mqtt_mode": "internal",
      "name": "test1",
      "nics": null,
      "node_type": "",
      "npu_info": [],
      "npu_num": 0,
      "npu_type": "",
      "ntp_configs": null,
      "os_name": "CentOS Linux 7 (Core)",
      "os_type": "linux",
      "os_version": "3.10.0-1062.12.1.el7.x86_64",
      "package": "",
      "pause_docker_image": "",
      "private_key": "",
      "product_id": "",
      "project_id": "xxx",
      "purchase_id": "",
      "relation": "",
      "state": "RUNNING",
      "state_details": {
        "purchase_error": "",
        "purchase_stat": "",
        "register_stat": ""
      },
      "tags": null,
      "updated_at": "2022-10-31 19:19:37.104359 +0000 UTC",
      "upgrade_flag": false,
      "upgrade_history": [
        {
          "dur_time": 0,
          "from_version": "",
          "id": 0,
          "result": "install_success",
          "to_version": "2.55.8",
          "upgrade_time": 1659694662
        },
        {
          "dur_time": 30,
          "from_version": "2.55.8",
          "id": 1,
          "result": "upgrade_success",
          "to_version": "2.55.9",
          "upgrade_time": 1660642318
        },
        {
          "dur_time": 29,
          "from_version": "2.55.9",
          "id": 2,
          "result": "upgrade_success",
          "to_version": "2.56.0",
          "upgrade_time": 1662019732
        },
        {
          "dur_time": 3,
          "from_version": "2.56.0",
          "id": 3,
          "result": "upgrade_failed_rollback_success",
          "to_version": "2.56.0",
          "upgrade_time": 1663125401
        }
      ]
    },
    {
      "arch": "x86_64",
      "attributes": null,
      "ca": "",
      "cert_remaining_valid_time": 0,
      "certificate": "",
      "comment": "",
      "container_runtime_version": "",
      "cpu": 4,
      "created_at": "2022-10-07 23:19:18.147956 +0000 UTC",
      "deployment_num": 1,
      "description": "",
      "device_infos": null,
      "device_num": 0,
      "docker_enable": null,
      "edged_version": "2.1.0",
      "enable_gpu": false,
      "enable_npu": false,
      "error_reason": "",
      "gpu_info": [],
      "gpu_num": 0,
      "host_ips": [
        "192.168.0.161"
      ],
      "host_name": "ecs-81ba",
      "id": "de5d81fe-a58e-4ec4-be9d-f3906d7fe356",
      "ief_node_version": "2.56.6",
      "log_configs": null,
      "master_addr": "xxx",
      "memory": 7805,
      "mqtt_external": "",
      "mqtt_internal": "",
      "mqtt_mode": "internal",
      "name": "cjq-test-1008",
      "nics": null,
      "node_type": "",
      "npu_info": [],
      "npu_num": 0,
      "npu_type": "",
      "ntp_configs": null,
      "os_name": "EulerOS 2.0 (SP5)",
      "os_type": "linux",
      "os_version": "3.10.0-862.14.1.5.h408.eulerosv2r7.x86_64",
      "package": "",
      "pause_docker_image": "",
      "private_key": "",
      "product_id": "",
      "project_id": "xxx",
      "purchase_id": "",
      "relation": "",
      "state": "RUNNING",
      "state_details": {
        "purchase_error": "",
        "purchase_stat": "",
        "register_stat": ""
      },
      "tags": null,
      "updated_at": "2022-10-27 23:20:09.631153 +0000 UTC",
      "upgrade_flag": false,
      "upgrade_history": [
        {
          "dur_time": 0,
          "from_version": "",
          "id": 0,
          "result": "install_success",
          "to_version": "2.53.4",
          "upgrade_time": 1665215216
        },
        {
          "dur_time": 22,
          "from_version": "2.56.4",
          "id": 1,
          "result": "upgrade_success",
          "to_version": "2.56.5",
          "upgrade_time": 1666839798
        },
        {
          "dur_time": 23,
          "from_version": "2.56.5",
          "id": 2,
          "result": "upgrade_success",
          "to_version": "2.56.6",
          "upgrade_time": 1666872187
        }
      ]
    }
  ],
  "project_id": "xxx",
  "success_node_add": null,
  "success_node_del": null,
  "updated_at": "2022-06-07 08:21:05.794217 +0000 UTC"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
