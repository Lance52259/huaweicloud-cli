# NovaCreateSecurityGroupRule

创建安全组规则

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`POST /v2.1/{{project_id}}/os-security-group-rules`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud ECS NovaCreateSecurityGroupRule --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ECS NovaCreateSecurityGroupRule --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "security_group_rule": {
      "cidr": "192.168.0.0/24",
      "from_port": 40,
      "group_id": "48700ff3-30b8-4e63-845f-a79c9633e9fb",
      "ip_protocol": "tcp",
      "parent_group_id": "48700ff3-30b8-4e63-845f-a79c9633e9fb",
      "to_port": 20
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ECS NovaCreateSecurityGroupRule --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
