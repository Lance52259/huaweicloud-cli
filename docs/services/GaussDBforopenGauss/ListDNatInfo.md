# ListDNatInfo

查询已绑定的NAT网关列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/dnat`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
```

## 请求示例

```bash
hcloud GaussDBforopenGauss ListDNatInfo --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  dnat_list.[N].node_id
    string    **参数解释**:
    已经绑定NAT网关的节点ID。
    **取值范围**:
    不涉及。
  dnat_list.[N].nat_gateway_id
    string    **参数解释**:
    NAT网关实例的ID。
    **取值范围**:
    不涉及。
  dnat_list.[N].port_id
    string    **参数解释**:
    端口ID。
    **取值范围**:
    不涉及。
  dnat_list.[N].public_ip_id
    string    **参数解释**:
    弹性公网ID。
    **取值范围**:
    不涉及。
  dnat_list.[N].public_ip
    string    **参数解释**:
    弹性公网IP。
    **取值范围**:
    不涉及。
  dnat_list.[N].external_service_port
    integer    **参数解释**:
    对外提供服务的端口号，可通过弹性公网IP加该端口号的方式连接数据库实例。
    **取值范围**:
    不涉及。
  dnat_list.[N].internal_service_port
    integer    **参数解释**:
    GaussDB数据库端口号。
    **取值范围**:
    不涉及。
  dnat_list.[N].private_ip
    string    **参数解释**:
    内网地址。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "dnat_list": [
    {
      "dnat_rule_id": "5e8f0582-a97a-4e3d-9dfd-698d5c677a44",
      "external_service_port": 8000,
      "internal_service_port": 8000,
      "nat_gateway_id": "5e8f0582-a97a-4e3d-9dfd-698d5c677a44",
      "node_id": "0483b6b16e954cb88930a360d2c4e663no14",
      "port_id": "1531e260-bf2a-42bf-b8f4-025ebbf4f62f",
      "private_ip": "192.168.108.154",
      "public_ip": "100.85.117.46",
      "public_ip_id": "5f25430f-d4f1-4aeb-a48c-bc501f4a597e"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
