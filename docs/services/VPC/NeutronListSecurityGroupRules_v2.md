# NeutronListSecurityGroupRules

查询提交请求的租户有权限查看的所有安全组规则。单次查询最多返回2000条数据，超过2000后会返回分页标记。分页查询请参考分页查询

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v2.0/security-group-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --description
    optional    string    query    按照安全组规则的描述过滤查询结果
  --direction
    optional    string    query    按照安全组规则的方向过滤查询结果，支持ingress和egress进行过滤
  --ethertype
    optional    string    query    按照网络类型过滤查询结果，支持IPv4或者IPv6
  --id
    optional    string    query    按照安全组规则对应的id过滤查询结果
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --port_range_max
    optional    string    query    按照最大端口过滤查询结果
  --port_range_min
    optional    string    query    按照最小端口过滤查询结果
  --protocol
    optional    string    query    按照安全组规则的IP协议过滤查询结果
  --remote_group_id
    optional    string    query    按照与此安全组规则关联的远端安全组ID过滤查询结果
  --remote_ip_prefix
    optional    string    query    按照与此安全组规则匹配的远端IP网段过滤查询结果
  --security_group_id
    optional    string    query    按照与此安全组规则所属的安全组ID过滤查询结果
  --tenant_id
    optional    string    query    按照安全组规则所属的项目ID过滤查询结果
```

## 请求示例

1. 执行 `hcloud VPC NeutronListSecurityGroupRules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC NeutronListSecurityGroupRules/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "description": "value",
    "direction": "value",
    "ethertype": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "port_range_max": "value",
    "port_range_min": "value",
    "protocol": "value",
    "remote_group_id": "value",
    "remote_ip_prefix": "value",
    "security_group_id": "value",
    "tenant_id": "value"
  }
}
```

```bash
hcloud VPC NeutronListSecurityGroupRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group_rules.[N].description
    string    安全组规则描述
  security_group_rules.[N].direction
    string    功能说明：规则方向
    取值范围：ingress、egress
  security_group_rules.[N].ethertype
    string    功能说明：网络类型
    取值范围：IPv4、IPv6
  security_group_rules.[N].id
    string    安全组规则ID，查询安全组规则非必选
  security_group_rules.[N].port_range_max
    integer    功能说明：最大端口
    取值范围：当协议类型为ICMP时，该值表示ICMP的code
  security_group_rules.[N].port_range_min
    integer    功能说明：最小端口
    当协议类型为ICMP时，该值表示ICMP的type。protocol为tcp和udp时，port_range_max和port_range_min必须同时输入，且port_range_max应大于等于port_range_min。protocol为icmp时，指定ICMP code（port_range_max）时，必须同时指定ICMP type（port_range_min）。
  security_group_rules.[N].protocol
    string    功能说明：tcp/udp/icmp/icmpv6或IP协议编号（0~255）
    约束：协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  security_group_rules.[N].remote_group_id
    string    所属安全组的对端ID
  security_group_rules.[N].remote_ip_prefix
    string    对端ip网段
  security_group_rules.[N].remote_address_group_id
    string    功能说明：远端IP地址组ID
    约束：和remote_ip_prefix，remote_group_id互斥
  security_group_rules.[N].security_group_id
    string    所属安全组ID
  security_group_rules.[N].tenant_id
    string    项目ID
  security_group_rules.[N].project_id
    string    项目ID
  security_group_rules.[N].created_at
    string    功能说明：资源创建UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  security_group_rules.[N].updated_at
    string    功能说明：资源更新UTC时间
    格式：yyyy-MM-ddTHH:mm:ss
  security_group_rules_links.[N].href
    string    API链接
  security_group_rules_links.[N].rel
    string    API链接与该API版本的关系
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group_rules": [
    {
      "created_at": "2018-09-20T02:15:34",
      "description": null,
      "direction": "ingress",
      "ethertype": "IPv6",
      "id": "07adc044-3f21-4eeb-bd57-5e5eb6024b7f",
      "port_range_max": null,
      "port_range_min": null,
      "project_id": "6c9298ec8c874f7f99688489ab65f90e",
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "1d8b19c7-7c56-48f7-a99b-4b40eb390967",
      "remote_ip_prefix": null,
      "security_group_id": "1d8b19c7-7c56-48f7-a99b-4b40eb390967",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e",
      "updated_at": "2018-09-20T02:15:34"
    },
    {
      "created_at": "2018-09-20T02:15:34",
      "description": null,
      "direction": "egress",
      "ethertype": "IPv6",
      "id": "09358f83-f4a5-4386-9563-a1e3c373d655",
      "port_range_max": null,
      "port_range_min": null,
      "project_id": "6c9298ec8c874f7f99688489ab65f90e",
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": null,
      "security_group_id": "328fb454-a2ee-4a11-bdb1-ee19bbdfde43",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e",
      "updated_at": "2018-09-20T02:15:34"
    },
    {
      "created_at": "2018-09-20T02:15:34",
      "description": null,
      "direction": "ingress",
      "ethertype": "IPv6",
      "id": "219a6f56-1069-458b-bec0-df9270e7a074",
      "port_range_max": null,
      "port_range_min": null,
      "project_id": "6c9298ec8c874f7f99688489ab65f90e",
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "4c763030-366e-428c-be2b-d48f6baf5297",
      "remote_ip_prefix": null,
      "security_group_id": "4c763030-366e-428c-be2b-d48f6baf5297",
      "tenant_id": "6c9298ec8c874f7f99688489ab65f90e",
      "updated_at": "2018-09-20T02:15:34"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
