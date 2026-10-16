# NovaListServerSecurityGroups

查询指定弹性云服务器的安全组。

- 云服务：ECS（ECS）
- 接口版本：v2
- 请求方式：`GET /v2.1/{{project_id}}/servers/{{server_id}}/os-security-groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --server_id
    required    string    path    云服务器ID。
```

## 请求示例

```bash
hcloud ECS NovaListServerSecurityGroups --cli-profile=profileName --project_id=value --server_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  security_groups.[N].description
    string    安全组描述信息，长度0-255
  security_groups.[N].id
    string    安全组ID，UUID格式
  security_groups.[N].name
    string    安全组名字，长度0-255
  security_groups.[N].tenant_id
    string    租户ID或项目ID
  security_groups.[N].rules.[N].from_port
    integer    起始端口，范围1-65535，且不大于to_port。
    ip_protocol设置为icmp时，from_port表示type，范围是0-255。
  security_groups.[N].rules.[N].group.name
    string    对端安全组的名称
  security_groups.[N].rules.[N].group.tenant_id
    string    对端安全组所属租户的租户ID
  security_groups.[N].rules.[N].id
    string    安全组规则ID，UUID格式。
  security_groups.[N].rules.[N].ip_protocol
    string    协议类型或直接指定IP协议号，取值可为icmp，tcp，udp或IP协议号。
  security_groups.[N].rules.[N].ip_range.cidr
    string    对端IP网段，cidr格式。
  security_groups.[N].rules.[N].parent_group_id
    string    相关联的安全组ID，UUID格式。
  security_groups.[N].rules.[N].to_port
    integer    终止端口，范围1-65535，且不小于from_port。
    ip_protocol设置为icmp时，to_port表示code，范围是0-255，且如果from_port为-1，to_port为-1表示任意ICMP报文。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "security_groups": [
    {
      "description": "default",
      "id": "bc4ac1d1-dc77-4b7d-a97d-af86eb0dc450",
      "name": "default",
      "rules": [
        {
          "from_port": null,
          "group": {
            "name": "default",
            "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
          },
          "id": "bb3cc988-e06a-49f6-b668-600e8bf193ee",
          "ip_protocol": null,
          "ip_range": {},
          "parent_group_id": "bc4ac1d1-dc77-4b7d-a97d-af86eb0dc450",
          "to_port": null
        },
        {
          "from_port": null,
          "group": {
            "name": "default",
            "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
          },
          "id": "f9371051-d7e1-4be4-8748-77b1e0913730",
          "ip_protocol": null,
          "ip_range": {},
          "parent_group_id": "bc4ac1d1-dc77-4b7d-a97d-af86eb0dc450",
          "to_port": null
        }
      ],
      "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
    },
    {
      "description": "desc-sg",
      "id": "b3e4b615-a40f-4e1c-92af-2e0d382141d5",
      "name": "test-sg",
      "rules": [
        {
          "from_port": 200,
          "group": {},
          "id": "3330120d-bbd1-4a73-bda9-0196a84d5670",
          "ip_protocol": "tcp",
          "ip_range": {
            "cidr": "0.0.0.0/0"
          },
          "parent_group_id": "b3e4b615-a40f-4e1c-92af-2e0d382141d5",
          "to_port": 400
        },
        {
          "from_port": 201,
          "group": {},
          "id": "b550c9a6-970a-462d-984e-265e88020818",
          "ip_protocol": "tcp",
          "ip_range": {
            "cidr": "0.0.0.0/0"
          },
          "parent_group_id": "b3e4b615-a40f-4e1c-92af-2e0d382141d5",
          "to_port": 400
        }
      ],
      "tenant_id": "bb1118612ba64af3a6ea63a1bdcaa5ae"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
