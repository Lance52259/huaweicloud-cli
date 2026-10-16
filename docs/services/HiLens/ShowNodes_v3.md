# ShowNodes

专业版HiLens控制台设备管理，根据用户请求条件筛选，查询用户注册的设备信息，以列表形式返回。

- 云服务：HiLens（HiLens）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/ai-mgr/nodes`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --active_status
    optional    string    query    设备激活状态，分别是未激活（INACTIVE）、已激活（ACTIVATED）、已到期（EXPIRED）
  --app_name
    optional    string    query    应用名称，模糊匹配，只允许英文小写字母、数字、中划线，最大长度32, 英文小写字母或数字开头和结尾
  --cluster_id
    optional    string    query    集群ID，若值为0会过滤出不隶属任何集群的设备
  --limit
    optional    integer    query    每页显示的条目数量，取值范围1~100，默认为100
  --name
    optional    string    query    设备名称，模糊匹配，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  --offset
    optional    integer    query    查询的起始位置，取值范围为非负整数，默认为0
  --provider
    optional    string    query    服务提供者：ief或hilens。不传会查询全部服务类型的设备列表
  --status
    optional    string    query    状态
  --tags
    optional    string    query    标签的key和value通过点连接，多个标签通过逗号连接，如：tags=key1.value1,key2.value2
  --workspace_id
    optional    string    query    工作空间ID，默认为注册账号/子账号的default工作空间，可通过专业版HiLens控制台展开工作空间列表获取到工作空间ID
```

## 请求示例

1. 执行 `hcloud HiLens ShowNodes/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud HiLens ShowNodes/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "active_status": "value",
    "app_name": "value",
    "cluster_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "provider": "value",
    "status": "value",
    "tags": "value",
    "workspace_id": "value"
  }
}
```

```bash
hcloud HiLens ShowNodes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  count
    integer    满足条件的设备总数
  nodes.[N].id
    string    设备ID
  nodes.[N].name
    string    设备名称，只允许中文字符、英文字母、数字、下划线、中划线，最大长度64
  nodes.[N].description
    string    设备描述，最大长度255，不允许^, ~, ＃, $, %, &, *, <, >, (, ), [, ], {, }, ', ", \
  nodes.[N].created_at
    string    产生时间，如2021-10-15 14:45:22 GMT+08:00
  nodes.[N].cluster_id
    string    当该设备处于集群时，显示设备所属的集群ID
  nodes.[N].cluster_node_state
    string    设备所处集群状态，集群创建（cluster_create）、集群删除（cluster_delete）、添加集群工作节点设备（cluster_add_nodes）、删除集群工作节点设备（cluster_delete_node）、集群节点设备状态更新（cluster_node_state_update）
  nodes.[N].cluster_node_type
    string    当该设备处于集群时，显示所属的集群设备类型。
    - cluster_controller 控制设备
    - cluster_worker 工作设备
  nodes.[N].firmware_name
    string    固件名称。可包含大小写字母、数字、下划线、中划线,长度不超过60字符。必须以字母开头,字母或数字结尾
  nodes.[N].upgrade_firmware_version
    string    固件正在升级的版本
  nodes.[N].firmware_status
    integer    固件升级状态，1、2、3分别代表升级中，升级失败，升级成功
  nodes.[N].firmware_upgrade_record.[N].firmware_name
    string    固件名称
  nodes.[N].firmware_upgrade_record.[N].firmware_version
    string    固件版本
  nodes.[N].firmware_upgrade_record.[N].firmware_size
    integer    固件大小
  nodes.[N].firmware_upgrade_record.[N].firmware_upgrade_time
    string    固件升级时间
  nodes.[N].firmware_upgrade_record.[N].status
    integer    固件升级状态
  nodes.[N].state
    string    设备状态：UNCONNECTED(未注册)、RUNNING(运行中)、FAIL(故障)、STOPPED(停用)、UPGRADING(升级中)、FREEZE(冻结)
  nodes.[N].type
    string    设备类型
  nodes.[N].active_status
    string    设备激活状态，未激活（INACTIVE）和已激活（ACTIVATED）
  nodes.[N].cpu
    integer    设备CPU个数
  nodes.[N].gpu_num
    integer    设备GPU个数
  nodes.[N].npu_num
    integer    设备NPU个数
  nodes.[N].host_ips.[N]
    array<string>    主机IP列表
  nodes.[N].tags
        设备标签对列表
  nodes.[N].deployment_num
    integer    节点中部署的数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 26,
  "nodes": [
    {
      "active_status": "ACTIVATED",
      "arch": "aarch64",
      "cluster_id": "hilens-cf7d36a328334a7599f4004fe917adcb",
      "cluster_name": "hilens-209",
      "cluster_node_cause": null,
      "cluster_node_state": "RUNNING",
      "cluster_node_type": "cluster_controller",
      "cpu": 16,
      "created_at": "2022-02-16 11:01:23 GMT+08:00",
      "firmware_name": "HiLens_Device_Agent",
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": "2.0.0",
      "gpu_num": 0,
      "host_ips": [
        "10.90.47.209"
      ],
      "id": "hilens-989c34eeaeda4a5380b7d9f2b101f7f1",
      "name": "hilens-209",
      "npu_num": 1,
      "state": "RUNNING",
      "tags": {},
      "type": "General ARM Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "INACTIVE",
      "arch": null,
      "cluster_id": null,
      "cluster_node_cause": null,
      "cluster_node_state": null,
      "cluster_node_type": null,
      "cpu": 0,
      "created_at": "2022-02-16 10:33:05 GMT+08:00",
      "firmware_name": null,
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": null,
      "gpu_num": 0,
      "host_ips": [],
      "id": "hilens-1027a354fd1c4f2b81fba6d6081ce19f",
      "name": "ddp-test111",
      "npu_num": 0,
      "state": "UNCONNECTED",
      "tags": {},
      "type": "General ARM Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "INACTIVE",
      "arch": null,
      "cluster_id": null,
      "cluster_node_cause": null,
      "cluster_node_state": null,
      "cluster_node_type": null,
      "cpu": 0,
      "created_at": "2022-02-13 21:25:32 GMT+08:00",
      "firmware_name": null,
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": null,
      "gpu_num": 0,
      "host_ips": [],
      "id": "hilens-3f665c35ea3b471880c1499e05a3c630",
      "name": "my-test-device",
      "npu_num": 0,
      "state": "UNCONNECTED",
      "tags": {},
      "type": "General x86 Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "ACTIVATED",
      "arch": "aarch64",
      "cluster_id": "hilens-cf7d36a328334a7599f4004fe917adcb",
      "cluster_name": "hilens-209",
      "cluster_node_cause": "exit status 255",
      "cluster_node_state": "FAIL",
      "cluster_node_type": "cluster_controller",
      "cpu": 16,
      "created_at": "2022-02-11 17:07:32 GMT+08:00",
      "firmware_name": "HiLens_Device_Agent",
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": "2.0.0",
      "gpu_num": 0,
      "host_ips": [
        "10.90.47.208"
      ],
      "id": "hilens-4f7ff1e5da1c4051861e50b336efde0b",
      "name": "hilens-208",
      "npu_num": 1,
      "state": "RUNNING",
      "tags": {},
      "type": "General ARM Device",
      "upgrade_firmware_version": null
    },
    {
      "active_status": "ACTIVATED",
      "arch": "x86_64",
      "cluster_id": null,
      "cluster_node_cause": null,
      "cluster_node_state": null,
      "cluster_node_type": null,
      "cpu": 48,
      "created_at": "2022-02-10 20:44:43 GMT+08:00",
      "firmware_name": "HiLens_Device_Agent_x86",
      "firmware_status": null,
      "firmware_upgrade_record": null,
      "firmware_version": "2.0.0",
      "gpu_num": 3,
      "host_ips": [
        "10.216.139.114"
      ],
      "id": "hilens-e2423376a61e4265a2ffd253a3493b35",
      "name": "egypt-x86-test-114",
      "npu_num": 0,
      "state": "FAIL",
      "tags": {},
      "type": "General x86 Device",
      "upgrade_firmware_version": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
