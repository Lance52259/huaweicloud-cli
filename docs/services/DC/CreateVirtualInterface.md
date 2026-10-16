# CreateVirtualInterface

虚拟接口配置物理专线上与客户互联的IP和路由等相关信息

- 云服务：DC（DC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/dcaas/virtual-interfaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --virtual_interface.bandwidth
    required    integer    body    虚拟接口接入带宽
  --virtual_interface.route_mode
    required    string    body    路由模式：static/bgp
  --virtual_interface.type
    required    string    body    虚拟接口的类型,private
  --virtual_interface.vlan
    required    integer    body    对接客户侧vlan。当关联物理连接选择托管专线时，vlan需要和托管专线保持一致。
  --virtual_interface.address_family
    optional    string    body    接口的地址簇类型，ipv4，ipv6
  --virtual_interface.bgp_asn
    optional    integer    body    客户侧BGP邻居的AS号
  --virtual_interface.bgp_md5
    optional    string    body    BGP邻居的MD5密码
  --virtual_interface.description
    optional    string    body    虚拟接口描述信息
  --virtual_interface.direct_connect_id
    optional    string    body    虚拟接口关联的物理专线ID。在创建虚拟接口时，需要关联direct_connect_id或lag_id，当LAG功能在当前局点不支持时，该参数为必选。
  --virtual_interface.enable_bfd
    optional    boolean    body    是否使能bfd功能：true或false。[（预留字段暂不支持）](tag:dt)
  --virtual_interface.enable_nqa
    optional    boolean    body    是否使能nqa功能：true或false。[（预留字段暂不支持）](tag:dt)
  --virtual_interface.enterprise_project_id
    optional    string    body    实例所属企业项目ID
  --virtual_interface.gateway_id
    optional    string    body    虚拟接口关联的网关的ID。
    当虚拟接口接入网关类型为全域接入网关时该参数必填，gateway_id值为全域接入网关的id
  --virtual_interface.lag_id
    optional    string    body    虚拟接口关联的链路聚合组ID
  --virtual_interface.local_gateway_v4_ip
    optional    string    body    云侧网关IPv4接口地址,如果address_family是IPv4，是必选参数
  --virtual_interface.local_gateway_v6_ip
    optional    string    body    云侧网关IPv6接口地址,如果address_family是IPv6，是必选参数
  --virtual_interface.name
    optional    string    body    虚拟接口名字
  --virtual_interface.priority
    optional    string    body    虚拟接口的优先级，支持两种优先级状态normal和low。 接口优先级相同时表示负载关系，接口优先级不同时表示主备关系，出云流量优先转到优先级更高的normal接口。 目前仅BGP模式接口支持。
  --virtual_interface.remote_ep_group.[N]
    optional    array<string>    body    远端子网列表，记录租户侧的cidrs
  --virtual_interface.remote_gateway_v4_ip
    optional    string    body    客户侧网关IPv4接口地址,如果address_family是IPv4，是必选参数
  --virtual_interface.remote_gateway_v6_ip
    optional    string    body    客户侧网关IPv6接口地址,如果address_family是IPv6，是必选参数
  --virtual_interface.resource_tenant_id
    optional    string    body    目标的租户的ID,用于跨租户创建虚拟接口场景
  --virtual_interface.service_ep_group.[N]
    optional    array<string>    body    访问公网服务的子网列表
  --virtual_interface.service_type
    optional    string    body    接入网关类型：VGW/GDGW/LGW
  --virtual_interface.tags.[N].key
    optional    string    body    标签键，取值可以包含任意语种字母、数字、空格，以及_.:=+-@特殊字符，但首尾不能含有空格，不能以_sys_开头。
  --virtual_interface.tags.[N].value
    optional    string    body    标签值，格式为取值可以包含任意语种字母、数字、空格，以及_.:/=+-@特殊字符。
  --virtual_interface.vgw_id
    optional    string    body    虚拟接口连接的虚拟网关的ID
```

## 请求示例

1. 执行 `hcloud DC CreateVirtualInterface --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DC CreateVirtualInterface --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "virtual_interface": {
      "address_family": "value",
      "bandwidth": 1,
      "bgp_asn": 1,
      "bgp_md5": "value",
      "description": "value",
      "direct_connect_id": "value",
      "enable_bfd": true,
      "enable_nqa": true,
      "enterprise_project_id": "value",
      "gateway_id": "value",
      "lag_id": "value",
      "local_gateway_v4_ip": "value",
      "local_gateway_v6_ip": "value",
      "name": "value",
      "priority": "value",
      "remote_ep_group": [
        {}
      ],
      "remote_gateway_v4_ip": "value",
      "remote_gateway_v6_ip": "value",
      "resource_tenant_id": "value",
      "route_mode": "value",
      "service_ep_group": [
        {}
      ],
      "service_type": "value",
      "tags": [
        {
          "key": "value",
          "value": "value"
        }
      ],
      "type": "value",
      "vgw_id": "value",
      "vlan": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DC CreateVirtualInterface --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "5633df7af874576d819a481c76673236",
  "virtual_interface": {
    "admin_state_up": true,
    "bandwidth": 2,
    "create_time": "2022-08-19T11:28:06.000Z",
    "description": "mytest",
    "device_id": "18.9.215.131",
    "direct_connect_id": "4673e339-8412-4ee1-b73e-2ba9cdfa54c1",
    "enable_bfd": false,
    "enable_nqa": false,
    "enterprise_project_id": "0",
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
    "remote_gateway_v4_ip": "1.1.1.2/30",
    "remote_gateway_v6_ip": null,
    "route_limit": 50,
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
