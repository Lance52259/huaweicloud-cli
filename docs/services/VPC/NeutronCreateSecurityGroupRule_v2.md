# NeutronCreateSecurityGroupRule

创建安全组规则

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`POST /v2.0/security-group-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --security_group_rule.direction
    required    string    body    功能说明：安全组规则方向
    取值范围：ingress(入方向)或egress(出方向)
  --security_group_rule.security_group_id
    required    string    body    所属安全组ID
  --security_group_rule.description
    optional    string    body    功能说明：安全组规则描述
    取值范围：0-255个字符
  --security_group_rule.ethertype
    optional    string    body    功能说明：安全组规则网络类型
    取值范围：IPv4或IPv6
  --security_group_rule.port_range_max
    optional    integer    body    最大端口，当协议类型为ICMP时，该值表示ICMP的code
  --security_group_rule.port_range_min
    optional    integer    body    功能说明：最小端口，当协议类型为ICMP时，该值表示ICMP的type
    约束：protocol为tcp和udp时，port_range_max和port_range_min必须同时输入，且port_range_max应大于等于port_range_min。protocol为icmp时，指定ICMP code（port_range_max）时，必须同时指定ICMP type（port_range_min）。
  --security_group_rule.protocol
    optional    string    body    功能说明：tcp/udp/icmp/icmpv6或IP协议编号（0~255）
    约束：协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  --security_group_rule.remote_address_group_id
    optional    string    body    功能说明：远端地址组的ID
  --security_group_rule.remote_group_id
    optional    string    body    功能说明：目的安全组的ID
  --security_group_rule.remote_ip_prefix
    optional    string    body    功能说明：目的端ip网段
    取值范围：cidr格式，如10.10.0.0/16
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud VPC NeutronCreateSecurityGroupRule/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronCreateSecurityGroupRule/v2 --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "security_group_rule": {
      "description": "string",
      "direction": "ingress",
      "ethertype": "IPv4",
      "port_range_max": 0,
      "port_range_min": 0,
      "protocol": "string",
      "remote_address_group_id": "string",
      "remote_group_id": "string",
      "remote_ip_prefix": "string",
      "security_group_id": "string"
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud VPC NeutronCreateSecurityGroupRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

```text
  security_group_rule.description
    string    安全组规则描述
  security_group_rule.direction
    string    功能说明：规则方向
    取值范围：ingress、egress
  security_group_rule.ethertype
    string    功能说明：网络类型
    取值范围：IPv4、IPv6
  security_group_rule.id
    string    安全组规则ID，查询安全组规则非必选
  security_group_rule.port_range_max
    integer    功能说明：最大端口
    取值范围：当协议类型为ICMP时，该值表示ICMP的code
  security_group_rule.port_range_min
    integer    功能说明：最小端口
    当协议类型为ICMP时，该值表示ICMP的type。protocol为tcp和udp时，port_range_max和port_range_min必须同时输入，且port_range_max应大于等于port_range_min。protocol为icmp时，指定ICMP code（port_range_max）时，必须同时指定ICMP type（port_range_min）。
  security_group_rule.protocol
    string    功能说明：tcp/udp/icmp/icmpv6或IP协议编号（0~255）
    约束：协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  security_group_rule.remote_group_id
    string    所属安全组的对端ID
  security_group_rule.remote_ip_prefix
    string    对端ip网段
  security_group_rule.remote_address_group_id
    string    功能说明：远端IP地址组ID
    约束：和remote_ip_prefix，remote_group_id互斥
  security_group_rule.security_group_id
    string    所属安全组ID
  security_group_rule.tenant_id
    string    项目ID
  security_group_rule.project_id
    string    项目ID
  security_group_rule.created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  security_group_rule.updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "security_group_rule": {
    "created_at": "2018-09-20T02:15:34",
    "description": null,
    "direction": "egress",
    "ethertype": "IPv4",
    "id": "7c336b04-1603-4911-a6f4-f2af1d9a0488",
    "port_range_max": null,
    "port_range_min": null,
    "project_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "protocol": "tcp",
    "remote_address_group_id": null,
    "remote_group_id": null,
    "remote_ip_prefix": "10.10.0.0/24",
    "security_group_id": "5cb9c1ee-00e0-4d0f-9623-55463cd26ff8",
    "tenant_id": "6fbe9263116a4b68818cf1edce16bc4f",
    "updated_at": "2018-09-20T02:15:34"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
