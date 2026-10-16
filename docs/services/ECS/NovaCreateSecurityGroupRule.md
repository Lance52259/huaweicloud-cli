# NovaCreateSecurityGroupRule

创建安全组规则

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-security-group-rules`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_group_rule.from_port
    required    integer    body    起始端口，范围1-65535，且不大于to_port(icmp时，表示type，范围是0-255)。
  --security_group_rule.ip_protocol
    required    string    body    IP协议：icmp，tcp，或者udp。
  --security_group_rule.parent_group_id
    required    string    body    相关联的安全组ID，UUID格式。
  --security_group_rule.to_port
    required    integer    body    终止端口，范围1-65535，且不小于from_port(icmp时，表示code，范围是0-255，且如果from_port为-1，to_port为-1表示任意ICMP报文)。
  --security_group_rule.cidr
    optional    string    body    地址范围，CIDR格式，比如：“192.168.0.0/24”。
  --security_group_rule.group_id
    optional    string    body    源安全组ID
    
    若同时指定group_id和cidr，则以group_id为准。
```

## 请求示例

1. 执行 `hcloud ECS NovaCreateSecurityGroupRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateSecurityGroupRule --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "security_group_rule": {
      "cidr": "value",
      "from_port": 1,
      "group_id": "value",
      "ip_protocol": "value",
      "parent_group_id": "value",
      "to_port": 1
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud ECS NovaCreateSecurityGroupRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group_rule.from_port
    integer    起始端口，范围1-65535，且不大于to_port 。当协议类型为icmp时，from_port为icmp协议的type，范围是0-255。
  security_group_rule.group
    object    固定返回空字典。
  security_group_rule.id
    string    安全组规则ID
  security_group_rule.ip_protocol
    string    IP协议：icmp，tcp，或者udp
  security_group_rule.ip_range.cidr
    string    对端IP网段，cidr格式。
  security_group_rule.parent_group_id
    string    相关联的安全组ID
  security_group_rule.to_port
    integer    终止端口，范围1-65535。当协议类型为icmp时，to_port为icmp协议的code，范围是0-255。如果from_port为-1，且to_port为-1时，表示任意ICMP报文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group_rule": {
    "from_port": 443,
    "group": {},
    "id": "F4966B29-D21D-B211-B6B4-0018E1C5D866",
    "ip_protocol": "tcp",
    "ip_range": {
      "cidr": "0.0.0.0/0"
    },
    "parent_group_id": "48700ff3-30b8-4e63-845f-a79c9633e9fb",
    "to_port": 443
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
