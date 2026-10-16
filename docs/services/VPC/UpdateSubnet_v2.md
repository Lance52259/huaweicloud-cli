# UpdateSubnet

更新子网。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`PUT /v1/{{project_id}}/vpcs/{{vpc_id}}/subnets/{{subnet_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --subnet_id
    required    string    path    子网ID
  --vpc_id
    required    string    path    子网对应的vpc_id
  --subnet.name
    required    string    body    功能说明：子网名称
    取值范围：1-64，支持数字、字母、中文、_(下划线)、-（中划线）、.（点）
  --subnet.description
    optional    string    body    功能说明：子网描述
    取值范围：0-255个字符，不能包含“<”和“>”。
  --subnet.dhcp_enable
    optional    boolean    body    功能说明：子网是否开启dhcp功能
    取值范围：true（开启），false（关闭）
    约束：不填时默认为true。当设置为false时，会导致新创建的ECS无法获取IP地址，cloudinit无法注入账号密码，请谨慎操作。
  --subnet.dnsList.[N]
    optional    array<string>    body    功能说明：子网dns服务器地址的集合；如果想使用两个以上dns服务器，请使用该字段。
    约束：是子网dns服务器地址1跟子网dns服务器地址2的合集的父集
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
    optional    boolean    body    功能说明：是否创建ipv6子网
    取值范围：true（开启），false（关闭）
  --subnet.primary_dns
    optional    string    body    功能说明：子网dns服务器地址1
    约束：ip格式
    默认值：不填时为空
    [内网DNS地址请参见](https://support.huaweicloud.com/dns_faq/dns_faq_002.html)
    [通过API获取请参见](https://support.huaweicloud.com/api-dns/dns_api_69001.html)
  --subnet.secondary_dns
    optional    string    body    功能说明：子网dns服务器地址2
    约束：ip格式
    默认值：不填时为空
    [内网DNS地址请参见](https://support.huaweicloud.com/dns_faq/dns_faq_002.html)
    [通过API获取请参见](https://support.huaweicloud.com/api-dns/dns_api_69001.html)
```

## 请求示例

1. 执行 `hcloud VPC UpdateSubnet/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC UpdateSubnet/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "subnet": {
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
      "ipv6_enable": true,
      "name": "value",
      "primary_dns": "value",
      "secondary_dns": "value"
    }
  },
  "path": {
    "project_id": "value",
    "subnet_id": "value",
    "vpc_id": "value"
  }
}
```

```bash
hcloud VPC UpdateSubnet/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  subnet.id
    string    uuid形式的一个资源标识。
  subnet.status
    string    功能说明：子网的状态。  
    取值范围：ACTIVE,UNKNOWN,ERROR  
        ACTIVE表示子网已挂载到ROUTER上  
        UNKNOWN表示子网还未挂载到ROUTER上  
        ERROR表示子网状态故障
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "subnet": {
    "availability_zone": "aa-bb-cc",
    "cidr": "192.168.20.0/24",
    "description": "",
    "dhcp_enable": false,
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
    "name": "subnet02",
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
