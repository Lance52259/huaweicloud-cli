# ListSubnets

根据查询条件获取子网的列表信息。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/subnets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    查询返回边缘子网列表数量。取值范围：0~1000。
  --offset
    optional    integer    query    查询的偏移量。
  --site_id
    optional    string    query    站点ID。
  --vpc_id
    optional    string    query    虚拟私有云ID。
```

## 请求示例

1. 执行 `hcloud IEC ListSubnets --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC ListSubnets --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "limit": 1,
    "offset": 1,
    "site_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud IEC ListSubnets --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnets.[N].id
    string    子网的ID。
  subnets.[N].name
    string    子网名称
    
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  subnets.[N].cidr
    string    子网的网段
    
    取值范围：必须在vpc对应cidr范围内
    
    约束：必须是cidr格式。掩码长度不能大于28
  subnets.[N].dnsList.[N]
    array<string>    子网dns服务器地址列表
  subnets.[N].gateway_ip
    string    子网的网关
    
    取值范围：子网网段中的IP地址
    
    约束：必须是ip格式
  subnets.[N].dhcp_enable
    boolean    子网是否开启dhcp功能
  subnets.[N].primary_dns
    string    子网dns服务器地址1
  subnets.[N].secondary_dns
    string    子网dns服务器地址2
  subnets.[N].status
    string    子网的状态
    
    取值范围：
    - ACTIVE：表示子网已挂载到ROUTER上
    - UNKNOWN：表示子网还未挂载到ROUTER上
    - ERROR：表示子网状态故障
  subnets.[N].vpc_id
    string    虚拟私有云ID。
  subnets.[N].site_id
    string    子网所属的站点ID。
  subnets.[N].site_info
    string    子网所属的站点信息。
  subnets.[N].neutron_network_id
    string    对应网络（OpenStack Neutron接口） id。
  subnets.[N].neutron_subnet_id
    string    对应子网（OpenStack Neutron接口） id。
  subnets.[N].cidr_v6
    string    IPv6子网的网段，如果子网为IPv4子网，则不返回此参数
  subnets.[N].ipv6_enable
    boolean    是否是IPv6子网
    
    取值范围：true，false
  subnets.[N].pool_id
    string    IPv6线路ID，如果子网为IPv4子网，则不返回此参数。
  subnets.[N].neutron_subnet_id_v6
    string    对应IPv6子网（OpenStack Neutron接口）id，如果子网为IPv4子网，则不返回此参数。
  subnets.[N].gateway_ip_v6
    string    IPv6子网的网关，如果子网为IPv4子网，则不返回此参数。
  count
    integer    子网数目。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "subnets": [
    {
      "cidr": "172.168.1.0/24",
      "dhcp_enable": true,
      "dnsList": [
        "10.2.3.21",
        "10.32.54.2"
      ],
      "gateway_ip": "172.168.1.1",
      "id": "99d9d709-8478-4b46-9f3f-2206b1023fd3",
      "name": "dc1_subnet_001",
      "neutron_network_id": "e3b52316-05be-11ea-bc35-286ed488d287",
      "neutron_subnet_id": "e3b52316-05be-11ea-bc35-286ed488d287",
      "primary_dns": null,
      "secondary_dns": null,
      "site_id": "e3b52316-05be-11ea-bc35-286ed488d287",
      "site_info": "中国/华中地区/湖北/武汉市",
      "status": "ACTIVE",
      "vpc_id": "4a532e51-0649-41b1-b120-49c60c6b0638"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
