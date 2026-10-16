# ListProjectGeipBindings

查询GEIP与实例绑定关系的租户列表

- 云服务：EIP（EIP）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/geip/bindings`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fields
    optional    array<string>    query    形式为\"fields=geip_id&fields=geip_ip_address&...\"，支持字段：geip_id/geip_ip_address/instance_type/instance_id/vnic/vn_list/public_border_group/gcbandwidth/version/created_at/updated_at/instance_vpc_id
  --gcbandwidth.admin_status
    optional    string    query    骨干带宽的状态
  --gcbandwidth.dscp
    optional    integer    query    线路质量金银铜对应的DSCP值
  --gcbandwidth.id
    optional    string    query    骨干带宽的uuid
  --gcbandwidth.size
    optional    integer    query    骨干带宽的大小
  --gcbandwidth.sla_level
    optional    string    query    描述网络等级，从高到低分为铂金、金、银、铜
  --geip_id
    optional    string    query    GEIP的uuid
  --geip_ip_address
    optional    string    query    GEIP的ip地址
  --instance_id
    optional    string    query    绑定的实例id
  --instance_type
    optional    string    query    绑定的实例类型
  --instance_vpc_id
    optional    string    query    绑定的实例vpcid
  --limit
    optional    integer    query    每页返回的个数取值范围：0~[2000]，其中2000为局点差异项，具体取值由局点决定
  --marker
    optional    string    query    分页起始点
  --offset
    optional    integer    query    分页起始点
  --public_border_group
    optional    string    query    GEIP所处的出口位置
  --sort_dir
    optional    string    query    排序方向
     取值范围：asc、desc
  --sort_key
    optional    string    query    排序，形式为"sort_key=geip_id&sort_dir=asc"
     支持字段：geip_id/version/public_border_group/ geip_ip_address/created_at/updated_at
  --vnic.device_id
    optional    string    query    绑定实例port对应的实例id
  --vnic.device_owner
    optional    string    query    绑定实例port对应的实例所有者
  --vnic.device_owner_prefixlike
    optional    string    query    绑定实例port对应的实例所有者的前缀
  --vnic.instance_id
    optional    string    query    绑定实例port对应的实例id
  --vnic.instance_type
    optional    string    query    绑定实例port对应的实例类型
  --vnic.port_id
    optional    string    query    绑定实例port的uuid
  --vnic.private_ip_address
    optional    string    query    绑定实例的ip地址
  --vnic.vpc_id
    optional    string    query    绑定实例所在的vpcid
```

## 请求示例

1. 执行 `hcloud EIP ListProjectGeipBindings/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud EIP ListProjectGeipBindings/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "fields": [
      "value1"
    ],
    "gcbandwidth.admin_status": "value",
    "gcbandwidth.dscp": 1,
    "gcbandwidth.id": "value",
    "gcbandwidth.size": 1,
    "gcbandwidth.sla_level": "value",
    "geip_id": "value",
    "geip_ip_address": "value",
    "instance_id": "value",
    "instance_type": "value",
    "instance_vpc_id": "value",
    "limit": 1,
    "marker": "value",
    "offset": 1,
    "public_border_group": "value",
    "sort_dir": "value",
    "sort_key": "value",
    "vnic.device_id": "value",
    "vnic.device_owner": "value",
    "vnic.device_owner_prefixlike": "value",
    "vnic.instance_id": "value",
    "vnic.instance_type": "value",
    "vnic.port_id": "value",
    "vnic.private_ip_address": "value",
    "vnic.vpc_id": "value"
  }
}
```

```bash
hcloud EIP ListProjectGeipBindings/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  geip_bindings.[N].geip_id
    string    GEIP的uuid
  geip_bindings.[N].geip_ip_address
    string    GEIP的ip地址
  geip_bindings.[N].public_border_group
    string    中心站点or边缘站点，默认展示
  geip_bindings.[N].created_at
    string    创建时间
  geip_bindings.[N].updated_at
    string    更新时间
  geip_bindings.[N].instance_type
    string    绑定实例的类型
  geip_bindings.[N].instance_id
    string    绑定实例的id
  geip_bindings.[N].version
        GEIP的版本号
  geip_bindings.[N].gcbandwidth.id
    string    骨干带宽的uuid
  geip_bindings.[N].gcbandwidth.admin_status
    string    骨干带宽的状态
  geip_bindings.[N].gcbandwidth.size
    integer    骨干带宽的大小
  geip_bindings.[N].gcbandwidth.short_id
    string    骨干带宽的short_id
  geip_bindings.[N].gcbandwidth.sla_level
    string    描述网络等级，从高到低分为铂金、金、银、铜
  geip_bindings.[N].gcbandwidth.dscp
    integer    线路质量金银铜对应的DSCP值
  geip_bindings.[N].vnic.private_ip_address
    string    实例port的ip地址
  geip_bindings.[N].vnic.device_id
    string    port的device_id
  geip_bindings.[N].vnic.device_owner
    string    port的device_owner
  geip_bindings.[N].vnic.vpc_id
    string    port的vpc_id
  geip_bindings.[N].vnic.port_id
    string    port的uuid
  geip_bindings.[N].vnic.mac
    string    port的mac地址
  geip_bindings.[N].vnic.vtep
    string    port的vtep地址
  geip_bindings.[N].vnic.vni
    string    port的vni
  geip_bindings.[N].vnic.instance_id
    string    port的实例id
  geip_bindings.[N].vnic.instance_type
    string    port的实例类型
  geip_bindings.[N].vnic.port_profile
    string    port的profile
  geip_bindings.[N].vn_list.[N].id
    string    virtualnexthop的uuid
  geip_bindings.[N].vn_list.[N].owner
    string    virtualnexthop的所有者
  geip_bindings.[N].vn_list.[N].location
    string    标识网关所在位置POD、AZ、REGION、GLOBAL
  geip_bindings.[N].vn_list.[N].forward_mode
    string    功能说明：nexthops的转发模式
     取值范围：'ACTIVE-ACTIVE'多活模式、'ACTIVE-STANDBY'主备模式
  geip_bindings.[N].vn_list.[N].cluster_id
    string    功能说明：网关所在集群信息，可为空
     取值范围：0-36长度的字符串
  geip_bindings.[N].vn_list.[N].hash_mode
    string    功能说明：nexthops在底层的负载均衡策略
     取值范围：'2_TUPLE'二元组、'3_TUPLE'三元组、'5_TUPLE'五元组
  geip_bindings.[N].vn_list.[N].type
    string    功能说明：下一跳所属网络类型
     取值范围：'VXLAN'、'VLAN'
  geip_bindings.[N].vn_list.[N].vni
    integer    功能说明：网络id标识，与type组合使用
     取值范围：type=VXLAN时取值0-16777215,type=VLAN时取值0-4095
  geip_bindings.[N].vn_list.[N].nexthops.[N].ip_address
    string    功能说明：下一跳的实际地址
     约束：同一virtualnexthop中的nexthops列表，不同下一跳之间的地址不允许重复
  geip_bindings.[N].vn_list.[N].nexthops.[N].mode
    string    功能说明：标识主备模式，与virtualnexthop的forward_mode配合使用
     取值范围：'ACTIVE'主、'STANDBY'备
  geip_bindings.[N].vn_list.[N].created_at
    string    功能说明：VirtualNexthop对象创建时间，UTC格式
  geip_bindings.[N].vn_list.[N].updated_at
    string    功能说明：VirtualNexthop对象更新时间，UTC格式
  request_id
    string    本次请求编号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "geip_bindings": [
    {
      "created_at": "2021-07-07T13:10:19",
      "gcbandwidth": {
        "admin_status": "active",
        "dscp": 0,
        "id": "45866d83-e3eb-4380-b58d-525a47031435",
        "short_id": "45866d83",
        "size": 100,
        "sla_level": "Ag"
      },
      "geip_id": "33866d83-e3eb-4380-b58d-525a47031435",
      "geip_ip_address": "15.12.10.45",
      "instance_id": "c88b8567-bd23-4e75-9257-b3052bd51bc1",
      "instance_type": "PORT",
      "public_border_group": "center",
      "updated_at": "2021-07-07T13:10:19",
      "version": 1637893479433,
      "vn_list": [
        {
          "cluster_id": "br-iaas-odin1b",
          "created_at": "2021-07-15T09:44:40Z",
          "forward_mode": "ACTIVE-STANDBY",
          "hash_mode": "5_TUPLE",
          "id": "7cc3ccb1-877f-46bf-9225-ce1df80288cf",
          "location": "br-iaas-odin1b",
          "nexthops": [
            {
              "ip_address": "18.9.203.100",
              "mode": "ACTIVE"
            }
          ],
          "owner": "br2gw",
          "type": "VXLAN",
          "updated_at": "2021-07-15T09:44:40Z",
          "vni": 4000
        }
      ],
      "vnic": {
        "device_id": "aa4c1bb3-7a61-4f1b-a828-bd41b742d4f4",
        "device_owner": "compute:br-iaas-odin1a",
        "instance_id": "",
        "instance_type": "",
        "mac": "fa:16:3e:25:db:02",
        "port_id": "b52eec78-271d-48fa-a6df-fc9761416f56",
        "port_profile": null,
        "private_ip_address": "172.16.1.49",
        "vni": null,
        "vpc_id": "4ec81e96-7d45-488b-833f-792c8f1e679a",
        "vtep": null
      }
    }
  ],
  "request_id": "6d81f3f0-1c4a-4fba-aaca-1b9e762125d4"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
