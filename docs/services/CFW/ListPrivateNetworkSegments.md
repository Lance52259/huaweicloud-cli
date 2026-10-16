# ListPrivateNetworkSegments

东西向私网网段查询接口

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`GET /v2/{{project_id}}/firewall/{{fw_instance_id}}/east-west/private-network-segments`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --fw_instance_id
    required    string    path    **参数解释**：
    防火墙ID，用户创建防火墙实例后产生的唯一ID，配置后可区分不同防火墙，可通过[防火墙ID获取方式](cfw_02_0028.xml)获取
    **约束限制**：
    不涉及
    **取值范围**：
    32位UUID
    **默认取值**：
    不涉及
```

## 请求示例

```bash
hcloud CFW ListPrivateNetworkSegments --cli-profile=profileName --project_id=value --fw_instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.private_network_list.[N].conf_id
    string    **参数解释**：
    私网网段ID，更新私网网段时需要
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.private_network_list.[N].protect_network
    string    **参数解释**：
    私网网段，格式为：IP/Mask
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.private_network_list.[N].az_info
    string    **参数解释**：
    私网网段的可用区信息，如AZ1
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.private_network_list.[N].subnet_name
    string    **参数解释**：
    子网名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  data.total
    integer    **参数解释**：
    总条数
    **取值范围**：
    不涉及
  data.quota
    integer    **参数解释**：
    私网网段配额
    **取值范围**：
    不涉及
  data.support_az_list.[N]
    array<string>    **参数解释**：
    支持的可用区列表
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "private_network_list": [
      {
        "conf_id": "4",
        "protect_network": "100.64.0.0/10"
      },
      {
        "az_info": "AZ1",
        "conf_id": "1",
        "protect_network": "10.0.0.0/8",
        "subnet_name": "test"
      },
      {
        "conf_id": "2",
        "protect_network": "172.16.0.0/12"
      },
      {
        "conf_id": "3",
        "protect_network": "192.168.0.0/16"
      }
    ],
    "quota": 32,
    "support_az_list": [
      "AZ1",
      "AZ3"
    ],
    "total": 4
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CFW.00000008",
  "error_msg": "系统内部错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
