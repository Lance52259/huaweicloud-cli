# CreateSecurityGroupRule

根据用户的请求内容，创建安全组规则。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`POST /v1/security-group-rules`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --security_group_rule.direction
    required    string    body    出入控制方向。
    
    取值范围：
     - egress：出方向
     - ingress：入方向
  --security_group_rule.security_group_id
    required    string    body    安全组ID。
  --security_group_rule.action
    optional    string    body    安全组规则生效策略
    取值范围：allow 允许，deny 拒绝 
    约束：默认值为allow
  --security_group_rule.description
    optional    string    body    安全组规则描述信息。
  --security_group_rule.ethertype
    optional    string    body    IP协议类型。
    
    取值范围：IPv4,IPv6
  --security_group_rule.port_range_max
    optional    integer    body    结束端口值。
    
    取值范围：1~65535
    
    约束：取值不能小于port_range_min的值，为空表示所有端口。
  --security_group_rule.port_range_min
    optional    integer    body    起始端口值。
    
    取值范围：1~65535
    
    约束：取值不能大于port_range_max的值，为空表示所有端口。
  --security_group_rule.priority
    optional    integer    body    规则在安全组中的优先级 
    取值范围：1~100，1代表最高优先级 
    约束：默认值为1
  --security_group_rule.protocol
    optional    string    body    协议类型。
    
    取值范围：icmp、tcp、udp、icmpv6或IP协议号（0~255）
    
    约束：为空表示支持所有协议
  --security_group_rule.remote_group_id
    optional    string    body    对端安全组id。
    
    约束：和remote_ip_prefix互斥
  --security_group_rule.remote_ip_prefix
    optional    string    body    远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址。
    
    取值范围：IP地址，或者cidr格式
    
    约束：和remote_group_id互斥
```

## 请求示例

1. 执行 `hcloud IEC CreateSecurityGroupRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IEC CreateSecurityGroupRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "security_group_rule": {
      "action": "value",
      "description": "value",
      "direction": "value",
      "ethertype": "value",
      "port_range_max": 1,
      "port_range_min": 1,
      "priority": 1,
      "protocol": "value",
      "remote_group_id": "value",
      "remote_ip_prefix": "value",
      "security_group_id": "value"
    }
  }
}
```

```bash
hcloud IEC CreateSecurityGroupRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group_rule.id
    string    安全组规则的ID。
  security_group_rule.description
    string    安全组规则描述信息。
  security_group_rule.security_group_id
    string    安全组ID。
  security_group_rule.direction
    string    出入控制方向。
    
    取值范围：
     - egress：出方向
     - ingress：入方向
  security_group_rule.ethertype
    string    IP协议类型。
    
    取值范围：IPv4，IPv6
    
    约束：不填默认值为IPv4
  security_group_rule.protocol
    string    协议类型。
    
    取值范围：icmp、tcp、udp、icmpv6等
    
    约束：为空表示支持所有协议
  security_group_rule.port_range_min
    string    起始端口值。
    
    取值范围：1~65535
    
    约束：取值不能大于port_range_max的值，为空表示所有端口
  security_group_rule.port_range_max
    string    结束端口值。
    
    取值范围：1~65535
    
    约束：取值不能小于port_range_min的值，为空表示所有端口。
  security_group_rule.remote_group_id
    string    对端安全组ID。
    
    约束：和remote_ip_prefix互斥 ，remote_group_id与remote_ip_prefix必须存在一个
  security_group_rule.remote_ip_prefix
    string    远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址。
    
    取值范围：IP地址，或者cidr格式
    
    约束：和remote_group_id互斥
  security_group_rule.action
    string    安全组规则生效策略 
    取值范围：allow 允许，deny 拒绝 
    约束：默认值为allow
  security_group_rule.priority
    integer    规则在安全组中的优先级
    取值范围：1~100，1代表最高优先级
     约束：默认值为1
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group_rule": {
    "description": "",
    "direction": "ingress",
    "ethertype": "",
    "id": "d5002101-3d35-4bcd-b13b-56f123686c97",
    "port_range_max": "",
    "port_range_min": "",
    "protocol": "",
    "remote_group_id": "44eee672-43c5-4820-8ab6-afc585972acf",
    "remote_ip_prefix": "",
    "security_group_id": "44eee672-43c5-4820-8ab6-afc585972acf"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
