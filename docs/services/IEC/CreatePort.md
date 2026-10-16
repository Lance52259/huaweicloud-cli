# CreatePort

创建端口。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/ports`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --port.device_owner
    required    string    body    端口设备所属。
    
    取值范围：目前只支持指定"neutron:VIP_PORT"，neutron:VIP_PORT表示创建的是VIP
  --port.network_id
    required    string    body    端口所属网络的ID。
    
    约束：必须是存在的网络ID。
  --port.fixed_ips.[N].ip_address
    optional    string    body    端口IP地址
  --port.fixed_ips.[N].subnet_id
    optional    string    body    所属子网ID
```

## 请求示例

1. 执行 `hcloud IEC CreatePort --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC CreatePort --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "port": {
      "device_owner": "value",
      "fixed_ips": [
        {
          "ip_address": "value",
          "subnet_id": "value"
        }
      ],
      "network_id": "value"
    }
  }
}
```

```bash
hcloud IEC CreatePort --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  port.id
    string    端口唯一标识
  port.name
    string    端口名称
    
    取值：默认为空，最大长度不超过255
  port.status
    string    端口状态，Hana硬直通虚拟机端口状态总为DOWN
    
    取值范围：ACTIVE、BUILD、DOWN
  port.admin_state_up
    boolean    管理状态
    
    约束：只支持true，默认为true
  port.fixed_ips.[N].subnet_id
    string    所属子网ID
  port.fixed_ips.[N].ip_address
    string    端口IP地址
  port.mac_address
    string    端口MAC地址
    
    约束：由系统分配，不支持指定
  port.network_id
    string    端口所属网络的ID
    
    约束：必须是存在的网络ID
  port.device_id
    string    端口所属设备ID
    
    约束：不支持设置和更新，由系统自动维护
  port.device_owner
    string    设备所属（DHCP/Router/ lb/Nova）
    
    约束：不支持设置和更新，由系统自动维护
  port.security_groups.[N]
    array<string>    安全组的UUID(扩展属性)
  port.extra_dhcp_opts.[N].opt_name
    string    Option名称
  port.extra_dhcp_opts.[N].opt_value
    string    Option值
  port.allowed_address_pairs.[N].ip_address
    string    - 功能说明：IP地址
    - 约束：
        IP地址不支持“0.0.0.0/0”
        如果allowed_address_pairs配置地址池较大的CIDR（掩码小于24位），建议为该port配置一个单独的安全组。
        如果allowed_address_pairs的IP地址为“1.1.1.1/0”，表示关闭源目地址检查开关。
  port.allowed_address_pairs.[N].mac_address
    string    MAC地址
  port.site_id
    string    站点ID
  port.dns_assignment.[N].fqdn
    string    端口内网fqdn
  port.dns_assignment.[N].hostname
    string    端口hostname
  port.dns_assignment.[N].ip_address
    string    端口IP地址
  port.dns_name
    string    主网卡默认内网DNS名称
    
    约束：不支持设置和更新，由系统自动维护
  port.ipv6_bandwidth_id
    string    IPv6带宽ID
  port.binding:profile
    object    功能说明：提供用户设置自定义信息(扩展属性)
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "port": {
    "admin_state_up": true,
    "allowed_address_pairs": [],
    "device_id": "",
    "device_owner": "neutron:VIP_PORT",
    "dns_assignment": [],
    "dns_name": "",
    "extra_dhcp_opts": [],
    "fixed_ips": [
      {
        "ip_address": "172.16.0.188",
        "subnet_id": "3e361542-55aa-470c-a8a7-a438fa154f7d"
      }
    ],
    "id": "dcbd71e9-c325-4e10-b1c2-57136daf413f",
    "mac_address": "fa:16:3e:2d:3f:61",
    "name": "",
    "network_id": "56071e5f-3e97-44d1-822d-bcb76906e9a7",
    "security_groups": [],
    "site_id": "",
    "status": "DOWN"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
