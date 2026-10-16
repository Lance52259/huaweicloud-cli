# ShowSubnet

查询子网详情。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/subnets/{{subnet_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subnet_id
    required    string    path    子网ID
```

## 请求示例

```bash
hcloud VPC ShowSubnet/v2 --cli-profile=profileName --project_id=value --subnet_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnet.id
    string    子网ID
  subnet.name
    string    功能说明：子网名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  subnet.description
    string    功能说明：子网描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  subnet.cidr
    string    功能说明：子网的网段
    取值范围：必须在vpc对应cidr范围内
    约束：必须是cidr格式。掩码长度不能大于28
  subnet.gateway_ip
    string    功能说明：子网的网关
    取值范围：子网网段中的IP地址
    约束：必须是ip格式
  subnet.ipv6_enable
    boolean    功能说明：是否创建cidr_v6
    取值范围：true（开启），false（关闭）
  subnet.cidr_v6
    string    IPv6子网的网段，如果子网为IPv4子网，则不返回此参数
  subnet.gateway_ip_v6
    string    IPv6子网的网关，如果子网为IPv4子网，则不返回此参数
  subnet.dhcp_enable
    boolean    子网是否开启dhcp功能
  subnet.primary_dns
    string    子网dns服务器地址1
  subnet.secondary_dns
    string    子网dns服务器地址2
  subnet.dnsList.[N]
    array<string>    子网dns服务器地址列表
  subnet.availability_zone
    string    子网所在的可用区标识
  subnet.vpc_id
    string    子网所在VPC标识
  subnet.status
    string    功能说明：子网的状态
    取值范围：
    - ACTIVE：表示子网已挂载到ROUTER上
    - UNKNOWN：表示子网还未挂载到ROUTER上
    - ERROR：表示子网状态故障
  subnet.neutron_network_id
    string    对应网络（OpenStack Neutron接口）id
  subnet.neutron_subnet_id
    string    对应子网（OpenStack Neutron接口）id
  subnet.neutron_subnet_id_v6
    string    对应IPv6子网（OpenStack Neutron接口）id，如果子网为IPv4子网，则不返回此参数
  subnet.extra_dhcp_opts.[N].opt_name
    string    功能说明：子网配置的NTP地址名称或子网配置的租约到期名称。
    约束：目前只支持字段“ntp”或“addresstime”
  subnet.extra_dhcp_opts.[N].opt_value
    string    功能说明：子网配置的NTP地址或子网配置的租约到期时间。
    约束：opt_name配置为“ntp”，则表示是子网ntp地址，目前只支持IPv4地址，每个IP地址以逗号隔开，IP地址个数不能超过4个，不能存在相同地址。
    该字段为null表示取消该子网NTP的设置，不能为””(空字符串)。
    opt_name配置为“addresstime”，则该值表示是子网租约到期时间，取值格式有两种，取-1，表示无限租约；数字+h，数字范围是1~30000，比如5h。
  subnet.scope
    string    功能说明：子网作用域
    取值范围：center-表示作用域为中心；{azId}表示作用域为具体的AZ
  subnet.tenant_id
    string    项目ID
  subnet.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  subnet.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  subnet.enable_network_address_usage_metrics
    boolean    功能说明：是否开启当前子网的IPv4地址使用量指标监控。
    取值范围：
    true：开启
    false：不开启
  subnet.available_ip_address_count
    integer    功能说明：子网内剩余可用的IPv4地址数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnet": {
    "availability_zone": "aa-bb-cc",
    "cidr": "192.168.20.0/24",
    "description": "",
    "dhcp_enable": true,
    "dnsList": [
      "114.xx.xx.114",
      "114.xx.xx.115"
    ],
    "extra_dhcp_opts": [
      {
        "opt_name": "ntp",
        "opt_value": "10.100.0.33,10.100.0.34"
      }
    ],
    "gateway_ip": "192.168.20.1",
    "id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "ipv6_enable": false,
    "name": "subnet",
    "neutron_network_id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "neutron_subnet_id": "213cb9d-3122-2ac1-1a29-91ffc1231a12",
    "primary_dns": "114.xx.xx.114",
    "secondary_dns": "114.xx.xx.115",
    "status": "ACTIVE",
    "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
