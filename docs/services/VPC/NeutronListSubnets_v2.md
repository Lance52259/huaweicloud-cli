# NeutronListSubnets

查询提交请求租户的所有子网，单次查询最多返回2000条数据，超过2000后会返回分页标记。分页查询请参考分页查询 。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/subnets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --cidr
    optional    string    query    按照子网的cidr过滤查询
  --enable_dhcp
    optional    boolean    query    按照子网是否开启dhcp过滤查询，取值范围：true or false
  --gateway_ip
    optional    string    query    按照子网的网关IP过滤查询
  --id
    optional    string    query    按照子网对应的ID过滤查询
  --ip_version
    optional    integer    query    按照子网的IP协议版本过滤查询
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --name
    optional    string    query    按照子网的名称过滤查询
  --network_id
    optional    string    query    按照子网所属network_id过滤查询
  --tenant_id
    optional    string    query    按照子网所属的项目ID过滤查询
```

## 请求示例

1. 执行 `hcloud VPC NeutronListSubnets/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListSubnets/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "cidr": "value",
    "enable_dhcp": true,
    "gateway_ip": "value",
    "id": "value",
    "ip_version": 1,
    "limit": 1,
    "marker": "value",
    "name": "value",
    "network_id": "value",
    "tenant_id": "value"
  }
}
```

```bash
hcloud VPC NeutronListSubnets/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnets.[N].allocation_pools.[N].end
    string    网络池结束IP
  subnets.[N].allocation_pools.[N].start
    string    网络池起始IP
  subnets.[N].cidr
    string    功能说明：子网网段
    取值范围：CIDR格式，只支持10.0.0.0/8,172.16.0.0/12,192.168.0.0/16三个网段内的地址，掩码长度不能大于28
    约束：当ip_version=6时，该字段不支持设置
  subnets.[N].dns_nameservers.[N]
    array<string>    功能说明：子网关联的DNS名称服务器列表
    取值范围：IP地址格式例如："dns_nameservers": ["8.xx.xx.8","8.xx.xx.4"]；
    默认值：不填时为空，无法使用云内网DNS功能
  subnets.[N].enable_dhcp
    boolean    功能说明：是否启动dhcp
    取值范围：只支持true
  subnets.[N].gateway_ip
    string    功能说明：子网网关IP 
    取值范围：本子网网段内的可用IP 
    约束：不允许和allocation_pools地址块冲突；ip_version=6时该字段不支持设置
    默认值：本子网网段内第一个可用IP
  subnets.[N].host_routes.[N].destination
    string    路由目的子网
  subnets.[N].host_routes.[N].nexthop
    string    路由下一跳IP
  subnets.[N].id
    string    子网ID
  subnets.[N].ip_version
    integer    功能说明：IP协议版本
    取值范围：4或6(支持后)
  subnets.[N].ipv6_address_mode
    string    功能说明：IPv6寻址模式
    取值范围：dhcpv6-stateful
  subnets.[N].ipv6_ra_mode
    string    功能说明：IPv6路由广播模式
    取值范围：dhcpv6-stateful
  subnets.[N].name
    string    功能说明：子网的名称
    取值范围：0-255个字符
  subnets.[N].network_id
    string    所属网络的ID
  subnets.[N].tenant_id
    string    项目ID
  subnets.[N].project_id
    string    项目ID
  subnets.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  subnets.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  subnets.[N].subnetpool_id
    string    子网池id
    【使用说明】目前IPv4不支持，IPv6支持
  subnets_links.[N].href
    string    API链接
  subnets_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnets": [
    {
      "allocation_pools": [
        {
          "end": "172.16.236.251",
          "start": "172.16.236.2"
        }
      ],
      "cidr": "172.16.236.0/24",
      "created_at": "2018-03-26T08:23:43",
      "dns_nameservers": [],
      "enable_dhcp": true,
      "gateway_ip": "172.16.236.1",
      "host_routes": [],
      "id": "011fc878-5521-4654-a1ad-f5b0b5820302",
      "ip_version": 4,
      "name": "kesmdemeet",
      "network_id": "48efad0c-079d-4cc8-ace0-dce35d584124",
      "project_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
      "updated_at": "2018-03-26T08:23:44"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
