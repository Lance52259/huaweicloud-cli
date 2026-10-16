# NeutronShowSecurityGroup

查询安全组详情

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/security-groups/{{security_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --security_group_id
    required    string    path    安全组ID
```

## 请求示例

```bash
hcloud VPC NeutronShowSecurityGroup/v2 --cli-profile=profileName --security_group_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group.description
    string    功能说明：安全组描述
    取值范围：0-255个字符
  security_group.id
    string    安全组ID
  security_group.name
    string    功能说明：安全组名称
    取值范围：0-255个字符
  security_group.security_group_rules.[N].description
    string    安全组规则描述
  security_group.security_group_rules.[N].direction
    string    功能说明：规则方向
    取值范围：ingress、egress
  security_group.security_group_rules.[N].ethertype
    string    功能说明：网络类型
    取值范围：IPv4、IPv6
  security_group.security_group_rules.[N].id
    string    安全组规则ID，查询安全组规则非必选
  security_group.security_group_rules.[N].port_range_max
    integer    功能说明：最大端口
    取值范围：当协议类型为ICMP时，该值表示ICMP的code
  security_group.security_group_rules.[N].port_range_min
    integer    功能说明：最小端口
    当协议类型为ICMP时，该值表示ICMP的type。protocol为tcp和udp时，port_range_max和port_range_min必须同时输入，且port_range_max应大于等于port_range_min。protocol为icmp时，指定ICMP code（port_range_max）时，必须同时指定ICMP type（port_range_min）。
  security_group.security_group_rules.[N].protocol
    string    功能说明：tcp/udp/icmp/icmpv6或IP协议编号（0~255）
    约束：协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  security_group.security_group_rules.[N].remote_group_id
    string    所属安全组的对端ID
  security_group.security_group_rules.[N].remote_ip_prefix
    string    对端ip网段
  security_group.security_group_rules.[N].remote_address_group_id
    string    功能说明：远端IP地址组ID
    约束：和remote_ip_prefix，remote_group_id互斥
  security_group.security_group_rules.[N].security_group_id
    string    所属安全组ID
  security_group.security_group_rules.[N].tenant_id
    string    项目ID
  security_group.security_group_rules.[N].project_id
    string    项目ID
  security_group.security_group_rules.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  security_group.security_group_rules.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  security_group.tenant_id
    string    项目ID
  security_group.project_id
    string    项目ID
  security_group.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  security_group.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group": {
    "created_at": "2018-09-12T08:24:14",
    "description": "",
    "id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
    "name": "sg-ad3f",
    "project_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
    "security_group_rules": [
      {
        "description": null,
        "direction": "ingress",
        "ethertype": "IPv4",
        "id": "d90e55ba-23bd-4d97-b722-8cb6fb485d69",
        "port_range_max": null,
        "port_range_min": null,
        "protocol": null,
        "remote_group_id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
        "remote_ip_prefix": null,
        "security_group_id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
        "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
      },
      {
        "description": null,
        "direction": "egress",
        "ethertype": "IPv4",
        "id": "aecff4d4-9ce9-489c-86a3-803aedec65f7",
        "port_range_max": null,
        "port_range_min": null,
        "protocol": null,
        "remote_group_id": null,
        "remote_ip_prefix": null,
        "security_group_id": "0431c9c5-1660-42e0-8a00-134bec7f03e2",
        "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c"
      }
    ],
    "tenant_id": "bbfe8c41dd034a07bebd592bf03b4b0c",
    "updated_at": "2018-09-12T08:24:14"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
