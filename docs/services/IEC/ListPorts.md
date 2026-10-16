# ListPorts

查询端口的列表信息

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/ports`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --admin_state_up
    optional    boolean    query    按照admin_state_up进行过滤
    
    约束：只支持true
  --device_id
    optional    string    query    根据设备ID查询端口。
  --device_owner
    optional    string    query    根据设备主查询端口。
  --fixed_ips
    optional    array<string>    query    根据绑定的IP查询端口。按照fixed_ips=ip_address或者fixed_ips=subnet_id过滤查询，示例：fixed_ips=ip_address=xxx&fixed_ips=subnet_id=xxxx
  --id
    optional    string    query    按照端口ID过滤查询
  --limit
    optional    integer    query    查询返回端口列表数量。取值范围：0~1000。
  --mac_address
    optional    string    query    根据网卡的mac地址查询端口。
  --name
    optional    string    query    按照name过滤查询
    
    取值范围：最大长度不超过255
  --network_id
    optional    string    query    子网的neutron的network的ID。
  --offset
    optional    integer    query    查询的偏移量。
  --security_groups
    optional    string    query    根据安全组信息ID查询端口。
  --status
    optional    string    query    按照status过滤查询
    
    取值范围：ACTIVE、BUILD、DOWN
```

## 请求示例

1. 执行 `hcloud IEC ListPorts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListPorts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "admin_state_up": true,
    "device_id": "value",
    "device_owner": "value",
    "fixed_ips": [
      "value1"
    ],
    "id": "value",
    "limit": 1,
    "mac_address": "value",
    "name": "value",
    "network_id": "value",
    "offset": 1,
    "security_groups": "value",
    "status": "value"
  }
}
```

```bash
hcloud IEC ListPorts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  ports.[N].id
    string    端口唯一标识
  ports.[N].name
    string    端口名称
    
    取值：默认为空，最大长度不超过255
  ports.[N].status
    string    端口状态，Hana硬直通虚拟机端口状态总为DOWN
    
    取值范围：ACTIVE、BUILD、DOWN
  ports.[N].admin_state_up
    boolean    管理状态
    
    约束：只支持true，默认为true
  ports.[N].fixed_ips.[N].subnet_id
    string    所属子网ID
  ports.[N].fixed_ips.[N].ip_address
    string    端口IP地址
  ports.[N].mac_address
    string    端口MAC地址
    
    约束：由系统分配，不支持指定
  ports.[N].network_id
    string    端口所属网络的ID
    
    约束：必须是存在的网络ID
  ports.[N].device_id
    string    端口所属设备ID
    
    约束：不支持设置和更新，由系统自动维护
  ports.[N].device_owner
    string    设备所属（DHCP/Router/ lb/Nova）
    
    约束：不支持设置和更新，由系统自动维护
  ports.[N].security_groups.[N]
    array<string>    安全组的UUID(扩展属性)
  ports.[N].extra_dhcp_opts.[N].opt_name
    string    Option名称
  ports.[N].extra_dhcp_opts.[N].opt_value
    string    Option值
  ports.[N].allowed_address_pairs.[N].ip_address
    string    - 功能说明：IP地址
    - 约束：
        IP地址不支持“0.0.0.0/0”
        如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
        如果allowed_address_pairs的IP地址为“1.1.1.1/0”，表示关闭源目地址检查开关。
  ports.[N].allowed_address_pairs.[N].mac_address
    string    MAC地址
  ports.[N].site_id
    string    站点ID
  ports.[N].dns_assignment.[N].fqdn
    string    端口内网fqdn
  ports.[N].dns_assignment.[N].hostname
    string    端口hostname
  ports.[N].dns_assignment.[N].ip_address
    string    端口IP地址
  ports.[N].dns_name
    string    主网卡默认内网DNS名称
    
    约束：不支持设置和更新，由系统自动维护
  ports.[N].ipv6_bandwidth_id
    string    IPv6带宽ID
  ports.[N].binding:profile
    object    功能说明：提供用户设置自定义信息(扩展属性)
  count
    integer    端口数目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "ports": [
    {
      "admin_state_up": true,
      "allowed_address_pairs": [],
      "device_id": "cf47d861-f407-4cd9-aa56-11d97201539d",
      "device_owner": "network:router_interface_distributed",
      "dns_assignment": [],
      "dns_name": "",
      "extra_dhcp_opts": [],
      "fixed_ips": [
        {
          "ip_address": "172.16.0.1",
          "subnet_id": "671ff701-3dea-4a15-8aeb-58eb179af4b7"
        }
      ],
      "id": "0ea06f5f-40dc-4136-aae9-08a0cf8fc356",
      "mac_address": "fa:16:3e:af:fc:8d",
      "name": "671ff701-3dea-4a15-8aeb-58eb179af4b7",
      "network_id": "eef408da-0f0e-4a09-a5f2-9e9c301c0157",
      "security_groups": null,
      "site_id": "74a75ed3-cfb9-11ea-a0c3-fa1640495574",
      "status": "DOWN"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
