# BatchCreatePrivateNetworkSegments

添加私网网段的接口，添加私网网段后该网段的流量将引流到VPC防火墙防护

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v2/{{project_id}}/firewall/{{fw_instance_id}}/east-west/private-network-segments/batch-create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CFW BatchCreatePrivateNetworkSegments --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchCreatePrivateNetworkSegments --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "private_network_segments": [
      {
        "az_info": "AZ1",
        "conf_id": "27cde859-11ab-4114-a886-8d4e65f3abce",
        "protect_network": "1.1.1.0/25",
        "subnet_name": "subnet1"
      }
    ]
  },
  "path": {
    "fw_instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CFW BatchCreatePrivateNetworkSegments --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
