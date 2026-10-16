# ListSecurityGroups

根据特定查询条件，获取安全组的列表信息。

- 云服务：IEC（IEC）
- 接口版本：v1
- 请求方式：`GET /v1/security-groups`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    查询返回边缘安全组列表数量。取值范围：0~1000。
  --offset
    optional    integer    query    查询的偏移量。
```

## 请求示例

```bash
hcloud IEC ListSecurityGroups --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_groups.[N].id
    string    安全组的ID。UUID
  security_groups.[N].name
    string    安全组的名称。
  security_groups.[N].description
    string    安全组的描述。
  security_groups.[N].security_group_rules.[N].id
    string    安全组规则的ID。
  security_groups.[N].security_group_rules.[N].description
    string    安全组规则描述信息。
  security_groups.[N].security_group_rules.[N].security_group_id
    string    安全组ID。
  security_groups.[N].security_group_rules.[N].direction
    string    出入控制方向。
    
    取值范围：
     - egress：出方向
     - ingress：入方向
  security_groups.[N].security_group_rules.[N].ethertype
    string    IP协议类型。
    
    取值范围：IPv4，IPv6
    
    约束：不填默认值为IPv4
  security_groups.[N].security_group_rules.[N].protocol
    string    协议类型。
    
    取值范围：icmp、tcp、udp、icmpv6等
    
    约束：为空表示支持所有协议
  security_groups.[N].security_group_rules.[N].port_range_min
    string    起始端口值。
    
    取值范围：1~65535
    
    约束：取值不能大于port_range_max的值，为空表示所有端口
  security_groups.[N].security_group_rules.[N].port_range_max
    string    结束端口值。
    
    取值范围：1~65535
    
    约束：取值不能小于port_range_min的值，为空表示所有端口。
  security_groups.[N].security_group_rules.[N].remote_group_id
    string    对端安全组ID。
    
    约束：和remote_ip_prefix互斥 ，remote_group_id与remote_ip_prefix必须存在一个
  security_groups.[N].security_group_rules.[N].remote_ip_prefix
    string    远端IP地址，当direction是egress时为虚拟机访问端的地址，当direction是ingress时为访问虚拟机的地址。
    
    取值范围：IP地址，或者cidr格式
    
    约束：和remote_group_id互斥
  security_groups.[N].security_group_rules.[N].action
    string    安全组规则生效策略 
    取值范围：allow 允许，deny 拒绝 
    约束：默认值为allow
  security_groups.[N].security_group_rules.[N].priority
    integer    规则在安全组中的优先级
    取值范围：1~100，1代表最高优先级
     约束：默认值为1
  count
    integer    安全组的列表总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 10,
  "security_groups": [
    {
      "description": "用于test",
      "id": "99d9d709-8478-4b46-9f3f-2206b1023fd3",
      "name": "sg002",
      "security_group_rules": [
        {
          "description": "for test",
          "direction": "egress",
          "ethertype": "IPv4",
          "id": "99d9d709-8478-4b46-9f3f-2206b1023fd3",
          "port_range_max": 300,
          "port_range_min": 30,
          "protocol": "TCP",
          "remote_group_id": null,
          "remote_ip_prefix": null,
          "security_group_id": null
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
