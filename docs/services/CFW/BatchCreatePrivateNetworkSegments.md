# BatchCreatePrivateNetworkSegments

添加私网网段的接口，添加私网网段后该网段的流量将引流到VPC防火墙防护

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/firewall/{{fw_instance_id}}/east-west/private-network-segments/batch-create`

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
  --private_network_segments.[N].protect_network
    required    string    body    **参数解释**：
    私网网段，格式为：IP/Mask
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --private_network_segments.[N].az_info
    optional    string    body    **参数解释**：
    私网网段的可用区信息，如AZ1
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --private_network_segments.[N].conf_id
    optional    string    body    **参数解释**：
    私网网段ID，更新私网网段时需要
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
  --private_network_segments.[N].subnet_name
    optional    string    body    **参数解释**：
    子网名称
    **约束限制**：
    不涉及
    **取值范围**：
    不涉及
    **默认取值**：
    不涉及
```

## 请求示例

1. 执行 `hcloud CFW BatchCreatePrivateNetworkSegments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchCreatePrivateNetworkSegments --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "private_network_segments": [
      {
        "az_info": "value",
        "conf_id": "value",
        "protect_network": "value",
        "subnet_name": "value"
      }
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud CFW BatchCreatePrivateNetworkSegments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    string    **参数解释**：
    防火墙ID
    **取值范围**：
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": "48e074e4-3b1a-448b-a17f-2fd2a12df1d2"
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
