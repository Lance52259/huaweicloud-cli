# ShowNode

支持查询HiLens专业版控制台上的设备详情。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/nodes/{{node_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --node_id
    required    string    path    设备ID，从专业版HiLens控制台设备管理[查询设备列表](ListNodeUsingGeT.xml)获取
```

## 请求示例

```bash
hcloud HiLens ShowNode/v3 --cli-profile=profileName --project_id=value --node_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    设备ID
  arch
    string    设备架构
  memory
    integer    设备内存
  name
    string    设备名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  description
    string    设备描述，最大长度255，不允许^, ~, ＃, $, %, &, *, <, >, (, ), [, ], {, }, ', ", \
  created_at
    string    产生时间，如2021-10-15 14:45:22 GMT+08:00
  updated_at
    string    更新时间，如2021-10-15 14:45:22 GMT+08:00
  user_name
    string    IAM用户名
  cluster_id
    string    当该设备处于集群时，显示设备所属的集群ID
  cluster_node_state
    string    设备所处集群状态，集群创建（cluster_create）、集群删除（cluster_delete）、添加集群工作节点设备（cluster_add_nodes）、删除集群工作节点设备（cluster_delete_node）、集群节点设备状态更新（cluster_node_state_update）
  cluster_node_type
    string    当该设备处于集群时，显示所属的集群设备类型。
    - cluster_controller 控制设备
    - cluster_worker 工作设备
  firmware_name
    string    固件名称。可包含大小写字母、数字、下划线、中划线,长度不超过60字符。必须以字母开头,字母或数字结尾
  firmware_version
    string    固件版本。支持X.Y.Z格式。每一个子版本号不超过三位且为非负整数,禁止在数字前补0
  upgrade_firmware_version
    string    固件正在升级的版本
  firmware_status
    string    固件升级状态，1、2、3分别代表升级中，升级失败，升级成
  firmware_upgrade_record.[N].firmware_name
    string    固件名称
  firmware_upgrade_record.[N].firmware_version
    string    固件版本
  firmware_upgrade_record.[N].firmware_size
    integer    固件大小
  firmware_upgrade_record.[N].firmware_upgrade_time
    string    固件升级时间
  firmware_upgrade_record.[N].status
    integer    固件升级状态
  state
    string    设备状态：UNCONNECTED(未注册)、RUNNING(运行中)、FAIL(故障)、STOPPED(停用)、UPGRADING(升级中)、FREEZE(冻结)
  type
    string    设备类型
  active_status
    string    设备激活状态，未激活（INACTIVE）和已激活（ACTIVATED）
  cpu
    integer    设备CPU个数
  gpu_num
    integer    设备GPU个数
  npu_num
    integer    设备NPU个数
  npu_type
    string    设备NPU类型
  os_name
    string    设备操作系统名称
  os_type
    string    设备操作系统类型
  os_version
    string    设备操作系统版本
  enable_container
    boolean    是否启用容器
  enable_gpu
    boolean    是否启用GPU
  enable_npu
    boolean    是否启用NPU
  host_ips.[N]
    array<string>    主机IP列表
  tags.key
    string    标签键，最大长度36个字符。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  tags.value
    string    标签值，每个值最大长度43个字符，删除时如果value有值按照key/value删除，如果value没值，则按照key删除。不能为空，只能包含大小写字母，数字，中划线“-”，下划线“_”
  npu_info
    object    NPU信息
  active_content.[N]
    array<string>    激活订单号列表
  log_configs.[N].component
    string    app：应用日志。 system：系统的日志
  log_configs.[N].level
    string    系统级日志可配置为/error/warning/info/debug ; 不传会默认为info。
  log_configs.[N].rotate_num
    integer    日志rotate个数，默认5，hilens取值范围1-30，ief取值范围1-10
  log_configs.[N].rotate_period
    string    日志rotate周期，可选项，只支持ief：daily monthly weekly yearly.
  log_configs.[N].size
    integer    应用日志文件大小限制，单位MB，默认50，取值范围10-1000。
  log_configs.[N].type
    string    - LTS 将日志发送到云日志服务（Log Tank Service，简称LTS）
    - local 本地日志
  event_validity_period
    integer    事件有效时间(单位：分钟)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "node": {
    "active_content": [
      "fed6966c29e94bd18cd65debf25e9992",
      "466b3f957a8448f99a390531d615ee5c"
    ],
    "active_status": "ACTIVATED",
    "arch": "aarch64",
    "cluster_id": null,
    "cluster_node_type": null,
    "container_runtime_version": null,
    "cpu": 16,
    "created_at": "2022-02-16 11:01:23 GMT+08:00",
    "description": null,
    "enable_container": true,
    "enable_gpu": false,
    "enable_npu": false,
    "firmware_name": "HiLens_Device_Agent",
    "firmware_status": null,
    "firmware_upgrade_record": null,
    "firmware_version": "2.0.0",
    "gpu_num": 0,
    "host_ips": [
      "10.90.47.209"
    ],
    "id": "hilens-989c34eeaeda4a5380b7d9f2b101f7f1",
    "log_configs": [
      {
        "component": "app",
        "level": null,
        "log_group_id": null,
        "rotate_num": 5,
        "rotate_period": null,
        "size": 50,
        "type": "LTS"
      }
    ],
    "memory": 15880352,
    "name": "hilens-209",
    "npu_info": {},
    "npu_num": 1,
    "npu_type": null,
    "os_name": "linux",
    "os_type": "Linux",
    "os_version": "#1 SMP Mon Mar 16 00:02:15 UTC 2020",
    "state": "FAIL",
    "tags": {},
    "type": "General ARM Device",
    "updated_at": "2022-02-17 15:55:50 GMT+08:00",
    "upgrade_firmware_version": null,
    "user_name": "EI_HiLens_w00384359_01"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
