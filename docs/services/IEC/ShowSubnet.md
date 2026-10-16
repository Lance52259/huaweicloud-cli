# ShowSubnet

根据子网的ID，获取子网的详细信息。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/subnets/{{subnet_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --subnet_id
    required    string    path    子网ID。
```

## 请求示例

```bash
hcloud IEC ShowSubnet --cli-profile=profileName --subnet_id=value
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
    "cidr": "10.0.0.0/24",
    "dhcp_enable": true,
    "dnsList": [
      "114.114.114.114",
      "8.8.8.8"
    ],
    "gateway_ip": "10.0.0.1",
    "id": "a5ac27e5-d69e-44be-809f-1393438046ce",
    "name": "subnet-kcps",
    "neutron_network_id": "a5ac27e5-d69e-44be-809f-1393438046ce",
    "neutron_subnet_id": "d2bc9af1-bbee-4fb0-8d0e-fe07339fab7a",
    "primary_dns": "114.114.114.114",
    "secondary_dns": "8.8.8.8",
    "site_id": "705da43d-fa20-11ea-9fb2-fa1640495574",
    "site_info": "China/华中地区/湖南/长沙市",
    "status": "ACTIVE",
    "vpc_id": "1016972d-357e-4a2a-912b-cf2ab9673790"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
