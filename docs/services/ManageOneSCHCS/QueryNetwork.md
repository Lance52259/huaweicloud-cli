# QueryNetwork

根据条件查询指定项目下对应的网络列表。


- 云服务：ManageOneSCHCS（ManageOneSCHCS）
- 接口版本：v1
- 请求方式：`POST /rest/orchestration/v3.0/fcvpc/networks/query-network`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --X-Language
    optional    string    header    语言信息。
  --cloud_infra_id
    required    string    body    云资源池ID。
  --dvs_urns.[N]
    optional    array<string>    body    DVS标识列表，可选。表示根据DVS 标识列表查询网络列表。一次查询DVS 标识列表总数量最大值为100。
  --id
    optional    string    body    网络ID，支持根据网络ID进行模糊搜索，可选。
  --ipv4_primary_dns
    optional    string    body    IPv4协议的首选DNS服务器地址。
  --ipv4_second_dns
    optional    string    body    IPv4协议的备选DNS服务器地址。
  --ipv4_subnet.allocation_pools.[N].end
    optional    string    body    结束IP地址。
  --ipv4_subnet.allocation_pools.[N].start
    optional    string    body    起始IP地址。
  --ipv4_subnet.cidr
    optional    string    body    子网/掩码。
  --ipv4_subnet.gateway_ip
    optional    string    body    网关。
  --ipv4_subnet.ip_allocation_policy
    optional    integer    body    IP地址分配方式：1表示静态注入，2表示手动。
  --ipv4_subnet.subnet_id
    optional    string    body    子网ID。
  --ipv6_primary_dns
    optional    string    body    IPv6协议的首选DNS服务器地址。
  --ipv6_second_dns
    optional    string    body    IPv6协议的备选DNS服务器地址。
  --ipv6_subnet.allocation_pools.[N].end
    optional    string    body    结束IP地址。
  --ipv6_subnet.allocation_pools.[N].start
    optional    string    body    起始IP地址。
  --ipv6_subnet.cidr
    optional    string    body    子网/掩码。
  --ipv6_subnet.gateway_ip
    optional    string    body    网关。
  --ipv6_subnet.ip_allocation_policy
    optional    integer    body    IP地址分配方式：1表示静态注入，2表示手动。
  --ipv6_subnet.subnet_id
    optional    string    body    子网ID。
  --limit
    optional    string    body    单页查询量，最大为100，可选。
  --name
    optional    string    body    网络名称，支持通过网络名称进行模糊搜索，可选。
  --order
    optional    string    body    排序字段，支持create_time,name，默认为（create_time），可选。
  --order_type
    optional    string    body    排序方式，升序（asc）或降序（desc），默认为降序（desc），可选。
  --pg_urns.[N]
    optional    array<string>    body    内部网络标识列表，可选。通过内部网络标识列表查询网络列表。一次查询内部网络总数量最大值为100。
  --start
    optional    string    body    分页查询的起始位置，必须是非负整型数，可选。
  --status
    optional    string    body    内部网络状态，取值范围：ACTIVE-正常，UNKNOWN-未知。
  --type
    optional    string    body    网络类型，取值为INTERNAL或EXTERNAL，运营管理侧调用必须为EXTERNAL，租户侧查询type为EXTERNAL需要传vdc_id。
  --vdc_id
    optional    string    body    VDC ID,传入VDC ID时，网络类型必须为EXTERNAL。
  --vpc_id
    optional    string    body    VPC ID。
```

## 请求示例

1. 执行 `hcloud ManageOneSCHCS QueryNetwork --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ManageOneSCHCS QueryNetwork --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "cloud_infra_id": "value",
    "dvs_urns": [
      {}
    ],
    "id": "value",
    "ipv4_primary_dns": "value",
    "ipv4_second_dns": "value",
    "ipv4_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ],
      "cidr": "value",
      "gateway_ip": "value",
      "ip_allocation_policy": 1,
      "subnet_id": "value"
    },
    "ipv6_primary_dns": "value",
    "ipv6_second_dns": "value",
    "ipv6_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ],
      "cidr": "value",
      "gateway_ip": "value",
      "ip_allocation_policy": 1,
      "subnet_id": "value"
    },
    "limit": "value",
    "name": "value",
    "order": "value",
    "order_type": "value",
    "pg_urns": [
      {}
    ],
    "start": "value",
    "status": "value",
    "type": "value",
    "vdc_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS QueryNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "networks": [
    {
      "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
      "create_time": "1548724046413",
      "description": "29hao",
      "dvs_id": "1",
      "dvs_name": "ManagementDVS",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
      "id": "4c267bbd-5be6-4905-a03c-de9990dcbe02",
      "ip_bcst_suppress": 0,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "name": "abc123",
      "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:94",
      "qos": null,
      "type": "INTERNAL",
      "vlan_id": "0",
      "vlan_range": null,
      "vpc_id": "bb1a824a-79a8-467d-a3b5-99b767c8cc35",
      "vsp_num": 0
    },
    {
      "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
      "create_time": "1548724105880",
      "description": "29hao",
      "dvs_id": "1",
      "dvs_name": "ManagementDVS",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
      "id": "8bb0fd8e-edb6-4e80-9418-a0617d4f761b",
      "ip_bcst_suppress": 0,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "name": "abc123",
      "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:95",
      "qos": null,
      "type": "INTERNAL",
      "vlan_id": "0",
      "vlan_range": null,
      "vpc_id": "bb1a824a-79a8-467d-a3b5-99b767c8cc35",
      "vsp_num": 0
    }
  ],
  "total": 2
}
```

## 常见错误码

该云服务暂无内置错误码数据。
