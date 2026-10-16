# UpdateVirtualInterface

更新虚拟接口的详细信息

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/dcaas/virtual-interfaces/{{virtual_interface_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virtual_interface_id
    required    string    path    虚拟接口ID。
  --virtual_interface.bandwidth
    optional    integer    body    虚拟接口带宽配置
  --virtual_interface.description
    optional    string    body    虚拟接口描述信息
  --virtual_interface.enable_bfd
    optional    boolean    body    是否使能bfd功能：true或false。[（预留字段，暂不支持）](tag:dt)
  --virtual_interface.enable_nqa
    optional    boolean    body    是否使能nqa功能：true或false。[（预留字段，暂不支持）](tag:dt)
  --virtual_interface.name
    optional    string    body    虚拟接口名字
  --virtual_interface.priority
    optional    string    body    虚拟接口的优先级，支持两种优先级状态normal和low。 接口优先级相同时表示负载关系，接口优先级不同时表示主备关系，出云流量优先转到优先级更高的normal接口。 目前仅BGP模式接口支持。
  --virtual_interface.remote_ep_group.[N]
    optional    array<string>    body    远端子网列表，记录租户侧的cidrs
  --virtual_interface.service_ep_group.[N]
    optional    array<string>    body    用于公网专线,用户访问公网服务地址列表。[（预留字段，暂不支持）](tag:dt)
  --virtual_interface.status
    optional    string    body    对其他租户创建的虚拟接口进行确认,可以是ACCEPTED和REJECTED
```

## 请求示例

1. 执行 `hcloud DC UpdateVirtualInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC UpdateVirtualInterface --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "virtual_interface": {
      "bandwidth": 1,
      "description": "value",
      "enable_bfd": true,
      "enable_nqa": true,
      "name": "value",
      "priority": "value",
      "remote_ep_group": [
        {}
      ],
      "service_ep_group": [
        {}
      ],
      "status": "value"
    }
  },
  "path": {
    "project_id": "value",
    "virtual_interface_id": "value"
  }
}
```

```bash
hcloud DC UpdateVirtualInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "5633df7af874576d819a481c76673236",
  "virtual_interface": {
    "address_family": "ipv4",
    "admin_state_up": true,
    "bandwidth": 2,
    "bgp_route_limit": 100,
    "create_time": "2022-08-19T11:28:06.000Z",
    "description": "mytest",
    "direct_connect_id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
    "enable_bfd": false,
    "enable_nqa": false,
    "enterprise_project_id": "0",
    "gateway_id": null,
    "id": "0d0fdf63-f2c4-491c-8866-d504796189be",
    "ies_id": null,
    "lag_id": null,
    "lgw_id": null,
    "local_gateway_v4_ip": "1.1.1.1/30",
    "local_gateway_v6_ip": null,
    "name": "vif-0819",
    "priority": "normal",
    "rate_limit": false,
    "reason": null,
    "remote_ep_group": [
      "1.1.2.0/30"
    ],
    "remote_gateway_v4_ip": "1.1.1.2/30",
    "remote_gateway_v6_ip": null,
    "route_limit": 50,
    "service_ep_group": [],
    "service_type": "VGW",
    "status": "ACTIVE",
    "tenant_id": "0605768a3300d5762f82c01180692873",
    "type": "private",
    "update_time": "2022-08-19T11:28:06.000Z",
    "vgw_id": "8a47064a-f34c-4f94-b7fe-cac456c9b37b",
    "vif_peers": [
      {
        "address_family": "ipv4",
        "bgp_asn": null,
        "bgp_md5": null,
        "bgp_route_limit": 100,
        "bgp_status": null,
        "description": "",
        "device_id": "18.9.215.131",
        "enable_bfd": false,
        "enable_nqa": false,
        "id": "c768eb52-12a8-4859-9b43-81194643040c",
        "local_gateway_ip": "1.1.1.1/30",
        "name": "vif-0819",
        "receive_route_num": -1,
        "remote_ep_group": [
          "1.1.2.0/30"
        ],
        "remote_gateway_ip": "1.1.1.2/30",
        "route_mode": "static",
        "service_ep_group": null,
        "status": "ACTIVE",
        "tenant_id": "0605768a3300d5762f82c01180692873",
        "vif_id": "0d0fdf63-f2c4-491c-8866-d504796189be"
      }
    ],
    "vlan": 332
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
