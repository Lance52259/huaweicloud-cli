# BatchCreateSecurityGroupRules

在特定安全组下批量创建安全组规则

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/vpc/security-groups/{{security_group_id}}/security-group-rules/batch-create`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_group_id
    required    string    path    安全组ID
  --security_group_rules.[N].direction
    required    string    body    功能说明：安全组规则的出入控制方向
    取值范围：ingress 表示入方向；egress 表示出方向
  --dry_run
    optional    boolean    body    功能说明：是否只预检此次请求
    取值范围：
    -true：发送检查请求，不会创建安全组规则。检查项包括是否填写了必需参数、请求格式、业务限制。如果检查不通过，则返回对应错误。如果检查通过，则返回响应码202。
    -false（默认值）：发送正常请求，并直接创建安全组规则。
  --ignore_duplicate
    optional    boolean    body    创建时是否忽略重复的安全组规则
    默认为false
  --security_group_rules.[N].action
    optional    string    body    功能说明：安全组规则生效策略
    取值范围：allow 允许，deny 拒绝
    约束：默认值为allow
  --security_group_rules.[N].description
    optional    string    body    功能说明：安全组的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  --security_group_rules.[N].enabled
    optional    boolean    body    功能说明：是否启用安全组规则。
    取值范围：true, false。
    约束：默认值为true。
  --security_group_rules.[N].ethertype
    optional    string    body    功能说明：IP地址协议类型
    取值范围：IPv4，IPv6
    约束：不填默认值为IPv4
  --security_group_rules.[N].multiport
    optional    string    body    功能说明：端口取值范围
    取值范围：支持单端口(80)，连续端口(1-30)以及不连续端口(22,3389,80)
    约束：端口值的范围1~65535
  --security_group_rules.[N].priority
    optional    integer    body    功能说明：规则在安全组中的优先级
    取值范围：1~100，1代表最高优先级
    约束：默认值为1
  --security_group_rules.[N].protocol
    optional    string    body    功能说明：协议类型
    取值范围：icmp、tcp、udp、icmpv6或IP协议号(0~255)
    约束：为空表示支持所有协议。协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  --security_group_rules.[N].remote_address_group_id
    optional    string    body    功能说明：远端地址组ID
    取值范围：租户下存在的地址组ID
    约束：与remote_ip_prefix，remote_group_id功能互斥
  --security_group_rules.[N].remote_group_id
    optional    string    body    功能说明：远端安全组ID，表示该安全组内的流量允许或拒绝
    取值范围：租户下存在的安全组ID
    约束：与remote_ip_prefix，remote_address_group_id功能互斥
  --security_group_rules.[N].remote_ip_prefix
    optional    string    body    功能说明：远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：与remote_group_id、remote_address_group_id互斥
```

## 请求示例

1. 执行 `hcloud VPC BatchCreateSecurityGroupRules/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud VPC BatchCreateSecurityGroupRules/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dry_run": true,
    "ignore_duplicate": true,
    "security_group_rules": [
      {
        "action": "value",
        "description": "value",
        "direction": "value",
        "enabled": true,
        "ethertype": "value",
        "multiport": "value",
        "priority": 1,
        "protocol": "value",
        "remote_address_group_id": "value",
        "remote_group_id": "value",
        "remote_ip_prefix": "value"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "security_group_id": "value"
  }
}
```

```bash
hcloud VPC BatchCreateSecurityGroupRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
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
  request_id
    string    请求ID
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "request_id": "f1ae2c6f9e94babf077cd3b3e1570c81",
  "security_group_rules": [
    {
      "action": "allow",
      "created_at": "2023-04-28T04:08:52Z",
      "description": "",
      "direction": "ingress",
      "enabled": true,
      "ethertype": "IPv4",
      "id": "abef369b-d646-4b8a-9f44-fcd248a6c421",
      "multiport": "22",
      "priority": 1,
      "project_id": "5f6387106c2048b589b369d96c2f23a2",
      "protocol": "tcp",
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": "117.78.12.122/32",
      "security_group_id": "15457509-18f9-4387-bae6-d4ed1898b301",
      "updated_at": "2023-04-28T04:08:52Z"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
