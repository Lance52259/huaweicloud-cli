# ListSecurityGroupRules

查询安全组规则列表。

- 云服务：VPC（VPC）
- 接口版本：v2
- 请求方式：`GET /v1/{{project_id}}/security-group-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --limit
    optional    integer    query    每页返回的个数
  --marker
    optional    string    query    功能说明：分页查询起始的资源ID，为空时查询第一页
  --remote_ip_prefix
    optional    string    query    功能说明：远端IP地址
    取值范围：cidr格式
  --security_group_id
    optional    string    query    安全组ID
```

## 请求示例

1. 执行 `hcloud VPC ListSecurityGroupRules/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListSecurityGroupRules/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "marker": "value",
    "remote_ip_prefix": "value",
    "security_group_id": "value"
  }
}
```

```bash
hcloud VPC ListSecurityGroupRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group_rules.[N].id
    string    安全组规则ID
  security_group_rules.[N].description
    string    功能说明：安全组规则描述
    取值范围：0-255个字符，支持数字、字母、中文字符
  security_group_rules.[N].security_group_id
    string    安全组ID
  security_group_rules.[N].direction
    string    功能说明：出入控制方向
    取值范围：
    - egress：出方向
    - ingress：入方向
  security_group_rules.[N].ethertype
    string    功能说明：IP协议类型
    取值范围：IPv4,IPv6
  security_group_rules.[N].protocol
    string    功能说明：协议类型
    取值范围：tcp、udp、icmp或IP协议编号（0~255）
    约束：为空表示支持所有协议
  security_group_rules.[N].port_range_min
    integer    功能说明：起始端口值
    取值范围：1~65535
    约束：不能大于port_range_max的值，为空表示所有端口，如果协议是icmp类型，取值范围请参见 [安全组规则icmp协议名称对应关系表](https://support.huaweicloud.com/api-vpc/vpc_api_0009.html)
  security_group_rules.[N].port_range_max
    integer    功能说明：结束端口值
    取值范围：1~65535
    约束：取值不能小于port_range_min的值，为空表示所有端口，如果协议是icmp类型，取值范围请参见 [安全组规则icmp协议名称对应关系表](https://support.huaweicloud.com/api-vpc/vpc_api_0009.html)
  security_group_rules.[N].remote_ip_prefix
    string    功能说明：远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：和remote_group_id，remote_address_group_id互斥
  security_group_rules.[N].remote_group_id
    string    功能说明：对端安全组ID
    约束：和remote_ip_prefix，remote_address_group_id互斥
  security_group_rules.[N].remote_address_group_id
    string    功能说明：远端IP地址组ID
    约束：和remote_ip_prefix，remote_group_id互斥
  security_group_rules.[N].tenant_id
    string    安全组所属项目ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group_rules": [
    {
      "description": "",
      "direction": "egress",
      "ethertype": "IPv6",
      "id": "3c0e45ff-adaf-4124-b083-bf390e5482ff",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    },
    {
      "description": "",
      "direction": "egress",
      "ethertype": "IPv4",
      "id": "93aa42e5-80db-4581-9391-3a608bd0e448",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    },
    {
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv6",
      "id": "c0b09f00-1d49-4e64-a0a7-8a186d928138",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    },
    {
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv4",
      "id": "f7d45c89-008e-4bab-88ad-d6811724c51c",
      "port_range_max": null,
      "port_range_min": null,
      "protocol": null,
      "remote_address_group_id": null,
      "remote_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "remote_ip_prefix": null,
      "security_group_id": "85cc3048-abc3-43cc-89b3-377341426ac5",
      "tenant_id": "e4f50856753b4dc6afee5fa6b9b6c550"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
