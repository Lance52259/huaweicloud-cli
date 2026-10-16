# CreateSubnet

根据用户的请求内容，创建子网。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/subnets`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --subnet.cidr
    required    string    body    子网的网段
    
    取值范围：必须在vpc对应cidr范围内
    
    约束：必须是cidr格式。掩码长度不能大于28
  --subnet.gateway_ip
    required    string    body    子网的网关
    
    取值范围：子网网段中的IP地址
    
    约束：必须是ip格式
  --subnet.name
    required    string    body    子网名称
    
    约束：由中文字符、字母、数字、中划线和下划线和点组成，长度为1~64个字符
  --subnet.site_id
    required    string    body    子网归属的站点ID,从站点信息列表中获取。
  --subnet.vpc_id
    required    string    body    子网所在VPC的ID。
  --subnet.dhcp_enable
    optional    boolean    body    子网是否开启dhcp功能
    
    取值范围：true（开启），false（关闭）
    
    约束：不填时默认为true。当设置为false时，会导致新创建的ECS无法获取IP地址，cloudinit无法注入账号密码，请谨慎操作。
  --subnet.dnsList.[N]
    optional    array<string>    body    子网dns服务器地址的集合；如果想使用两个以上dns服务器，请使用该字段
    
    约束：是子网dns服务器地址1跟子网dns服务器地址2的合集的父集，不支持IPv6地址。
  --subnet.primary_dns
    optional    string    body    子网dns服务器地址1
    
    约束：ip格式，不支持IPv6地址
  --subnet.secondary_dns
    optional    string    body    子网dns服务器地址2
    
    约束：ip格式，不支持IPv6地址
```

## 请求示例

1. 执行 `hcloud IEC CreateSubnet --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC CreateSubnet --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "subnet": {
      "cidr": "value",
      "dhcp_enable": true,
      "dnsList": [
        {}
      ],
      "gateway_ip": "value",
      "name": "value",
      "primary_dns": "value",
      "secondary_dns": "value",
      "site_id": "value",
      "vpc_id": "value"
    }
  }
}
```

```bash
hcloud IEC CreateSubnet --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnet.id
    string    子网的ID。
  subnet.name
    string    子网名称
    
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  subnet.cidr
    string    子网的网段
    
    取值范围：必须在vpc对应cidr范围内
    
    约束：必须是cidr格式。掩码长度不能大于28
  subnet.dnsList.[N]
    array<string>    子网dns服务器地址列表
  subnet.gateway_ip
    string    子网的网关
    
    取值范围：子网网段中的IP地址
    
    约束：必须是ip格式
  subnet.dhcp_enable
    boolean    子网是否开启dhcp功能
  subnet.primary_dns
    string    子网dns服务器地址1
  subnet.secondary_dns
    string    子网dns服务器地址2
  subnet.status
    string    子网的状态
    
    取值范围：
    - ACTIVE：表示子网已挂载到ROUTER上
    - UNKNOWN：表示子网还未挂载到ROUTER上
    - ERROR：表示子网状态故障
  subnet.vpc_id
    string    虚拟私有云ID。
  subnet.site_id
    string    子网所属的站点ID。
  subnet.site_info
    string    子网所属的站点信息。
  subnet.neutron_network_id
    string    对应网络（OpenStack Neutron接口） id。
  subnet.neutron_subnet_id
    string    对应子网（OpenStack Neutron接口） id。
  subnet.cidr_v6
    string    IPv6子网的网段，如果子网为IPv4子网，则不返回此参数
  subnet.ipv6_enable
    boolean    是否是IPv6子网
    
    取值范围：true，false
  subnet.pool_id
    string    IPv6线路ID，如果子网为IPv4子网，则不返回此参数。
  subnet.neutron_subnet_id_v6
    string    对应IPv6子网（OpenStack Neutron接口）id，如果子网为IPv4子网，则不返回此参数。
  subnet.gateway_ip_v6
    string    IPv6子网的网关，如果子网为IPv4子网，则不返回此参数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnet": {
    "cidr": "10.1.0.0/8",
    "dhcp_enable": false,
    "dnsList": [],
    "gateway_ip": "10.1.1.1",
    "id": "7958af28-bf1a-4e8d-a6a3-67f836d60272",
    "name": "test-subnet",
    "neutron_network_id": "7958af28-bf1a-4e8d-a6a3-67f836d60272",
    "neutron_subnet_id": "de247b44-26d2-4cb2-9ba0-f62aac73ff1d",
    "site_id": "6813be76-7322-11ea-9ce0-286ed488d287",
    "site_info": "中国/华南地区/广东/中山市",
    "status": "UNKNOWN",
    "vpc_id": "1016972d-357e-4a2a-912b-cf2ab9673790"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
