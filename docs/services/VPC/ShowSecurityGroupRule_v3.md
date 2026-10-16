# ShowSecurityGroupRule

查询单个安全组规则

- 云服务：VPC（VPC）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/vpc/security-group-rules/{{security_group_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_group_rule_id
    required    string    path    安全组规则ID
```

## 请求示例

```bash
hcloud VPC ShowSecurityGroupRule/v3 --cli-profile=profileName --project_id=value --security_group_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  request_id
    string    请求ID
  security_group_rule.id
    string    功能描述：安全组规则对应的唯一标识
    取值范围：带“-”的标准UUID格式
  security_group_rule.description
    string    功能说明：安全组的描述信息
    取值范围：0-255个字符，不能包含“<”和“>”
  security_group_rule.security_group_id
    string    功能说明：安全组规则所属的安全组ID
  security_group_rule.direction
    string    功能说明：安全组规则的出入控制方向
    取值范围：ingress 表示入方向；egress 表示出方向
  security_group_rule.protocol
    string    功能说明：协议类型
    取值范围：icmp、tcp、udp、icmpv6或IP协议号
    约束：为空表示支持所有协议。协议为icmpv6时，网络类型应该为IPv6；协议为icmp时，网络类型应该为IPv4
  security_group_rule.ethertype
    string    功能说明：IP地址协议类型
    取值范围：IPv4，IPv6
    约束：不填默认值为IPv4
  security_group_rule.multiport
    string    功能说明：端口取值范围
    取值范围：支持单端口(80)，连续端口(1-30)以及不连续端口(22,3389,80)
  security_group_rule.action
    string    功能说明：安全组规则生效策略
    取值范围：allow 允许，deny 拒绝
    约束：默认值为deny
  security_group_rule.priority
    integer    功能说明：优先级
    取值范围：1~100，1代表最高优先级
  security_group_rule.remote_group_id
    string    功能说明：远端安全组ID，表示该安全组内的流量允许或拒绝
    取值范围：租户下存在的安全组ID
    约束：与remote_ip_prefix，remote_address_group_id功能互斥
  security_group_rule.remote_ip_prefix
    string    功能说明：远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址
    取值范围：IP地址，或者cidr格式
    约束：与remote_group_id、remote_address_group_id互斥
  security_group_rule.remote_address_group_id
    string    功能说明：远端地址组ID
    取值范围：租户下存在的地址组ID
    约束：与remote_ip_prefix，remote_group_id功能互斥
  security_group_rule.created_at
    string    功能说明：安全组规则创建时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group_rule.updated_at
    string    功能说明：安全组规则更新时间
    取值范围：UTC时间格式：yyyy-MM-ddTHH:mm:ss
  security_group_rule.project_id
    string    功能说明：安全组规则所属项目ID
  security_group_rule.enabled
    boolean    功能说明：是否启用安全组规则。
    取值范围：true, false。
    约束：默认值为true。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "request_id": "034c4840bde0b1263a4b2e66fbd74d5f",
  "security_group_rule": {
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
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
