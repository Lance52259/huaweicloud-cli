# CreateSubnet

创建子网。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v1/{{project_id}}/subnets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subnet.cidr
    required    string    body    功能说明：子网的网段
    取值范围：必须在vpc对应cidr范围内
    约束：必须是cidr格式。掩码长度不能大于28
  --subnet.gateway_ip
    required    string    body    功能说明：子网的网关
    取值范围：子网网段中的IP地址
    约束：必须是ip格式
  --subnet.name
    required    string    body    功能说明：子网名称
    取值范围：1-64个字符，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --subnet.vpc_id
    required    string    body    子网所在VPC标识
  --subnet.availability_zone
    optional    string    body    功能说明：子网所在的可用分区标识
    约束：系统存在的可用分区标识
  --subnet.description
    optional    string    body    功能说明：子网描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  --subnet.dhcp_enable
    optional    boolean    body    功能说明：子网是否开启dhcp功能
    取值范围：true（开启），false（关闭）
    约束：不填时默认为true。当设置为false时，会导致新创建的ECS无法获取IP地址，cloudinit无法注入账号密码，请谨慎操作。
  --subnet.dnsList.[N]
    optional    array<string>    body    功能说明：子网dns服务器地址的集合；如果想使用两个以上dns服务器，请使用该字段
    约束：是子网dns服务器地址1跟子网dns服务器地址2的合集的父集，不支持IPv6地址。
    默认值：不填时为空，无法使用云内网DNS功能
    [内网DNS地址请参见](https://support.huaweicloud.com/dns_faq/dns_faq_002.html)
    [通过API获取请参见](https://support.huaweicloud.com/api-dns/dns_api_69001.html)
  --subnet.enable_network_address_usage_metrics
    optional    boolean    body    功能说明：是否开启当前子网的IPv4地址使用量指标监控。
    取值范围：
    true：开启
    false：不开启
  --subnet.extra_dhcp_opts.[N].opt_name
    optional    string    body    功能说明：子网配置的NTP地址名称或子网配置的租约到期名称。
    约束：目前只支持字段“ntp”或“addresstime”
  --subnet.extra_dhcp_opts.[N].opt_value
    optional    string    body    功能说明：子网配置的NTP地址或子网配置的租约到期时间。
    约束：opt_name配置为“ntp”，则表示是子网ntp地址，目前只支持IPv4地址，每个IP地址以逗号隔开，IP地址个数不能超过4个，不能存在相同地址。
    该字段为null表示取消该子网NTP的设置，不能为””(空字符串)。
    opt_name配置为“addresstime”，则该值表示是子网租约到期时间，取值格式有两种，取-1，表示无限租约；数字+h，数字范围是1~30000，比如5h。
  --subnet.ipv6_enable
    optional    boolean    body    功能说明：是否创建cidr_v6
    取值范围：true（开启），false（关闭）
    约束：不填时默认为false
    > 说明
    该参数目前仅在“华北-北京四”区域开放，且申请IPv6公测后才可设置。
  --subnet.primary_dns
    optional    string    body    功能说明：子网dns服务器地址1
    约束：ip格式，不支持IPv6地址
    默认值：不填时为空
    [内网DNS地址请参见](https://support.huaweicloud.com/dns_faq/dns_faq_002.html)
    [通过API获取请参见](https://support.huaweicloud.com/api-dns/dns_api_69001.html)
  --subnet.secondary_dns
    optional    string    body    功能说明：子网dns服务器地址2
    约束：ip格式，不支持IPv6地址
    默认值：不填时为空
    [内网DNS地址请参见](https://support.huaweicloud.com/dns_faq/dns_faq_002.html)
    [通过API获取请参见](https://support.huaweicloud.com/api-dns/dns_api_69001.html)
  --subnet.tags.[N]
    optional    array<string>    body    功能说明：子网资源标签。创建子网时，给子网添加资源标签。
    取值范围：最大10个标签, key：标签名称; value：标签值。
    格式：[key*value]，每一个标签的key和value之间用*连接
```

## 请求示例

1. 执行 `hcloud VPC CreateSubnet/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC CreateSubnet/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "subnet": {
      "availability_zone": "value",
      "cidr": "value",
      "description": "value",
      "dhcp_enable": true,
      "dnsList": [
        {}
      ],
      "enable_network_address_usage_metrics": true,
      "extra_dhcp_opts": [
        {
          "opt_name": "value",
          "opt_value": "value"
        }
      ],
      "gateway_ip": "value",
      "ipv6_enable": true,
      "name": "value",
      "primary_dns": "value",
      "secondary_dns": "value",
      "tags": [
        {}
      ],
      "vpc_id": "value"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud VPC CreateSubnet/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
    "cidr_v6": "2001:db8:a583::/64",
    "description": "",
    "dhcp_enable": true,
    "dnsList": [
      "114.xx.xx.114",
      "1114.xx.xx.115"
    ],
    "extra_dhcp_opts": [
      {
        "opt_name": "ntp",
        "opt_value": "10.100.0.33,10.100.0.34"
      }
    ],
    "gateway_ip": "192.168.20.1",
    "gateway_ip_v6": "2001:db8:a583::1",
    "id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "ipv6_enable": true,
    "name": "subnet",
    "neutron_network_id": "4779ab1c-7c1a-44b1-a02e-93dfc361b32d",
    "neutron_subnet_id": "213cb9d-3122-2ac1-1a29-91ffc1231a12",
    "neutron_subnet_id_v6": "e0fa7de1-a6e2-44c9-b052-b9d8cebe93c4",
    "primary_dns": "114.xx.xx.114",
    "secondary_dns": "114.xx.xx.115",
    "status": "UNKNOWN",
    "vpc_id": "3ec3b33f-ac1c-4630-ad1c-7dba1ed79d85"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
