# ListSecurityGroupRules

查询安全组规则列表

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/security-group-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    optional    string    query    功能说明：安全组规则生效策略。
    取值范围：allow表示允许，deny表示拒绝。
  --description
    optional    array<string>    query    功能说明：安全组规则的描述，支持多个描述同时过滤
  --direction
    optional    string    query    功能说明：安全组规则方向
  --enabled
    optional    boolean    query    功能说明：是否启用安全组规则，不支持多值过滤。
    取值范围：true, false。
  --ethertype
    optional    array<string>    query    功能说明：IP协议类型，支持多条过滤。
    取值范围：IPv4,IPv6,ipv4,ipv6
  --id
    optional    array<string>    query    功能说明：安全组规则ID，支持多个ID过滤
  --limit
    optional    integer    query    功能说明：每页返回个数
    取值范围：0-2000
  --marker
    optional    string    query    分页查询起始的资源ID，为空时查询第一页
  --priority
    optional    array<integer>    query    功能说明：优先级，支持多条过滤。
  --protocol
    optional    array<string>    query    功能说明：安全组规则协议，支持多条过滤
  --remote_address_group_id
    optional    array<string>    query    功能说明：远端IP地址组ID，支持多ID过滤。
  --remote_group_id
    optional    array<string>    query    功能说明：远端安全组ID，支持多ID过滤
  --remote_ip_prefix
    optional    string    query    功能说明：远端IP地址
    取值范围：cidr格式
  --security_group_id
    optional    array<string>    query    功能说明：安全组规则所属安全组ID，支持多个ID过滤
```

## 请求示例

1. 执行 `hcloud VPC ListSecurityGroupRules/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC ListSecurityGroupRules/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "description": [
      "value1"
    ],
    "direction": "value",
    "enabled": true,
    "ethertype": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "priority": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "remote_address_group_id": [
      "value1"
    ],
    "remote_group_id": [
      "value1"
    ],
    "remote_ip_prefix": "value",
    "security_group_id": [
      "value1"
    ]
  }
}
```

```bash
hcloud VPC ListSecurityGroupRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  security_group_rules.[N].id
    string    功能描述：安全组规则对应的唯一标识
    取值范围：带“-”的标准UUID格式
  security_group_rules.[N].description
    string    功能说明：安全组的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  security_group_rules.[N].security_group_id
    string    功能说明：安全组规则所属的安全组ID
  security_group_rules.[N].direction
    string    功能说明：安全组规则的出入控制方向
    取值范围：ingress 表示入方向；egress 表示出方向
  security_group_rules.[N].protocol
    string    功能说明：协议类型
    取值范围：icmp、tcp、udp、icmpv6或IP协议号
    约束：为空表示支持所有协议。协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  security_group_rules.[N].ethertype
    string    功能说明：IP地址协议类型
    取值范围：IPv4，IPv6
    约束：不填默认值为IPv4
  security_group_rules.[N].multiport
    string    功能说明：端口取值范围
    取值范围：支持单端口(80)，连续端口(1-30)以及不连续端口(22,3389,80)
  security_group_rules.[N].action
    string    功能说明：安全组规则生效策略
    取值范围：allow 允许，deny 拒绝
    约束：默认值为deny
  security_group_rules.[N].priority
    integer    功能说明：优先级
    取值范围：1~100，1代表最高优先级
  security_group_rules.[N].remote_group_id
    string    功能说明：远端安全组ID，表示该安全组内的流量允许或拒绝
    取值范围：租户下存在的安全组ID
    约束：与remote_ip_prefix，remote_address_group_id功能互斥
  security_group_rules.[N].remote_ip_prefix
    string    功能说明：远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：与remote_group_id、remote_address_group_id互斥
  security_group_rules.[N].remote_address_group_id
    string    功能说明：远端地址组ID
    取值范围：租户下存在的地址组ID
    约束：与remote_ip_prefix，remote_group_id功能互斥
  security_group_rules.[N].created_at
    string    功能说明：安全组规则创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group_rules.[N].updated_at
    string    功能说明：安全组规则更新时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group_rules.[N].project_id
    string    功能说明：安全组规则所属项目ID
  security_group_rules.[N].enabled
    boolean    功能说明：是否启用安全组规则。
    取值范围：true, false。
    约束：默认值为true。
  page_info.previous_marker
    string    当前页第一条记录
  page_info.current_count
    integer    当前页总数
  page_info.next_marker
    string    当前页最后一条记录，最后一页时无next_marker字段
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "80747d36e3376c0894ba8f9a9156355d",
  "security_group_rules": [
    {
      "action": "allow",
      "created_at": "2020-08-13T07:12:36Z",
      "description": "security group rule description",
      "direction": "ingress",
      "enabled": true,
      "ethertype": "IPv4",
      "id": "f626eb24-d8bd-4d26-ae0b-c16bb65730cb",
      "multiport": "333",
      "priority": 1,
      "project_id": "060576782980d5762f9ec014dd2f1148",
      "protocol": "tcp",
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": "10.10.0.0/16",
      "security_group_id": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3",
      "updated_at": "2020-08-13T07:12:36Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
