# NovaUpdateSecurityGroup

更新安全组

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`PUT /v2.1/{{project_id}}/os-security-groups/{{security_group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --security_group_id
    required    string    path    安全组ID，在URI中指定。
  --security_group.description
    required    string    body    安全组描述。
    
    长度不超过255个字符。
  --security_group.name
    required    string    body    安全组名称。
    
    长度不超过255个字符。
```

## 请求示例

```bash
hcloud ECS NovaUpdateSecurityGroup --cli-profile=profileName --project_id=value --security_group_id=value --security_group.description=value --security_group.name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_group.description
    string    安全组描述信息。
    
    长度不超过255个字符。
  security_group.id
    string    安全组ID，UUID格式。
  security_group.name
    string    安全组名称。
    
    长度不超过255个字符。
  security_group.project_id
    string    租户ID或项目ID。
    
    长度不超过255个字符。
  security_group.rules.[N].from_port
    integer    起始端口，范围1-65535，且不大于to_port。
    ip_protocol设置为icmp时，from_port表示type，范围是0-255。
  security_group.rules.[N].group.name
    string    对端安全组的名称
  security_group.rules.[N].group.tenant_id
    string    对端安全组所属租户的租户ID
  security_group.rules.[N].id
    string    安全组规则ID，UUID格式。
  security_group.rules.[N].ip_protocol
    string    协议类型或直接指定IP协议号，取值可为icmp，tcp，udp或IP协议号。
  security_group.rules.[N].ip_range.cidr
    string    对端IP网段，cidr格式。
  security_group.rules.[N].parent_group_id
    string    相关联的安全组ID，UUID格式。
  security_group.rules.[N].to_port
    integer    终止端口，范围1-65535，且不小于from_port。
    ip_protocol设置为icmp时，to_port表示code，范围是0-255，且如果from_port为-1，to_port为-1表示任意ICMP报文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_group": {
    "description": "description",
    "id": "3d02312d-0764-49c9-8244-2368ddce0045",
    "name": "test",
    "rules": [
      {
        "from_port": null,
        "group": {
          "name": "test",
          "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
        },
        "id": "00dec0b6-8e96-4906-aadf-46cfe54cf5ef",
        "ip_protocol": null,
        "ip_range": {},
        "parent_group_id": "3d02312d-0764-49c9-8244-2368ddce0045",
        "to_port": null
      }
    ],
    "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
