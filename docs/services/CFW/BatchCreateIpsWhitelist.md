# BatchCreateIpsWhitelist

批量添加IPS白名单

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/ips/whitelist/batch-create`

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
  --ips_white_list_dto_list.[N].dest_address
    required    string    body    **参数解释**： 
    目的地址 
    **约束限制**： 
    不涉及 
    **取值范围**： 
    不涉及 
    **默认取值**： 
    不涉及
  --ips_white_list_dto_list.[N].effective_scopes.[N]
    required    array<string>    body    **参数解释**： 
    生效范围：NAT EIP VPC HCS场景中还有VGW信息
    **约束限制**： 
    不涉及 
    **取值范围**：
    不涉及 
    **默认取值**： 
    不涉及
  --ips_white_list_dto_list.[N].ip_version
    required    integer    body    **参数解释**： 
    IP类型
    **约束限制**： 
    不涉及 
    **取值范围**： 
    4：表示IP类型为IPv4
    6：表示IP类型为IPv6
    **默认取值**： 
    不涉及
  --ips_white_list_dto_list.[N].name
    required    string    body    **参数解释**： 
    白名单名称 
    **约束限制**： 
    不涉及 
    **取值范围**：
    不涉及 
    **默认取值**： 
    不涉及
  --ips_white_list_dto_list.[N].source_address
    required    string    body    **参数解释**： 
    源地址 
    **约束限制**： 
    不涉及 
    **取值范围**： 
    不涉及 
    **默认取值**： 
    不涉及
  --ips_white_list_dto_list.[N].description
    optional    string    body    **参数解释**： 
    白名单描述
    **约束限制**： 
    不涉及 
    **取值范围**：
    不涉及 
    **默认取值**： 
    不涉及
  --ips_white_list_dto_list.[N].ips_id
    optional    string    body    **参数解释**： 
    IPS规则ID，all代表所有IPS 
    **约束限制**： 
    不涉及 
    **取值范围**：
    不涉及 
    **默认取值**： 
    不涉及
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CFW BatchCreateIpsWhitelist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchCreateIpsWhitelist --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "ips_white_list_dto_list": [
      {
        "description": "string",
        "dest_address": "string",
        "effective_scopes": [
          {}
        ],
        "ip_version": 0,
        "ips_id": "string",
        "name": "string",
        "source_address": "string"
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
hcloud CFW BatchCreateIpsWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.list_ids.[N]
    array<string>    **参数解释**： 
    白名单ID列表
    **取值范围**： 
    不涉及
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "list_ids": [
      "76fad07b-8304-486f-b802-943be05a3122"
    ]
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
