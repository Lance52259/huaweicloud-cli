# NeutronShowSubnet

查询子网详情

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/subnets/{{subnet_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --subnet_id
    required    string    path    子网ID
```

## 请求示例

```bash
hcloud VPC NeutronShowSubnet/v2 --cli-profile=profileName --subnet_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnet.allocation_pools.[N].end
    string    网络池结束IP
  subnet.allocation_pools.[N].start
    string    网络池起始IP
  subnet.cidr
    string    功能说明：子网网段
    取值范围：CIDR格式，只支持10.0.0.0/8,172.16.0.0/12,192.168.0.0/16三个网段内的地址，掩码长度不能大于28
    约束：当ip_version=6时，该字段不支持设置
  subnet.dns_nameservers.[N]
    array<string>    功能说明：子网关联的DNS名称服务器列表
    取值范围：IP地址格式例如："dns_nameservers": ["8.xx.xx.8","8.xx.xx.4"]；
    默认值：不填时为空，无法使用云内网DNS功能
  subnet.enable_dhcp
    boolean    功能说明：是否启动dhcp
    取值范围：只支持true
  subnet.gateway_ip
    string    功能说明：子网网关IP 
    取值范围：本子网网段内的可用IP 
    约束：不允许和allocation_pools地址块冲突；ip_version=6时该字段不支持设置
    默认值：本子网网段内第一个可用IP
  subnet.host_routes.[N].destination
    string    路由目的子网
  subnet.host_routes.[N].nexthop
    string    路由下一跳IP
  subnet.id
    string    子网ID
  subnet.ip_version
    integer    功能说明：IP协议版本
    取值范围：4或6(支持后)
  subnet.ipv6_address_mode
    string    功能说明：IPv6寻址模式
    取值范围：dhcpv6-stateful
  subnet.ipv6_ra_mode
    string    功能说明：IPv6路由广播模式
    取值范围：dhcpv6-stateful
  subnet.name
    string    功能说明：子网的名称
    取值范围：0-255个字符
  subnet.network_id
    string    所属网络的ID
  subnet.tenant_id
    string    项目ID
  subnet.project_id
    string    项目ID
  subnet.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  subnet.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  subnet.subnetpool_id
    string    子网池id
    【使用说明】目前IPv4不支持，IPv6支持
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnet": {
    "allocation_pools": [
      {
        "end": "172.16.2.252",
        "start": "172.16.2.2"
      }
    ],
    "cidr": "172.16.2.0/24",
    "created_at": "2019-05-08T02:20:04",
    "dns_nameservers": [],
    "enable_dhcp": true,
    "gateway_ip": "172.16.2.1",
    "host_routes": [],
    "id": "66ef9989-4c38-4249-bd6e-86277aa954ca",
    "ip_version": 4,
    "name": "subnet-test",
    "network_id": "7b1ff976-bb29-4718-b348-2c4c2da54b75",
    "project_id": "6e9dfd51d1124e8d8498dce894923a0d",
    "tenant_id": "6e9dfd51d1124e8d8498dce894923a0d",
    "updated_at": "2019-05-08T02:20:04"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
