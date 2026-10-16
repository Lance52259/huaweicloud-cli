# BatchCreateIpsWhitelist

批量添加IPS白名单

- 云服务：CFW（CFW）
- 接口版本：v1
- 请求方式：`POST /v1/{{project_id}}/cfw/{{fw_instance_id}}/ips/whitelist/batch-create`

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

1. 执行 `hcloud CFW BatchCreateIpsWhitelist --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CFW BatchCreateIpsWhitelist --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "ips_white_list_dto_list": [
      {
        "description": "value",
        "dest_address": "value",
        "effective_scopes": [
          {}
        ],
        "ip_version": 1,
        "ips_id": "value",
        "name": "value",
        "source_address": "value"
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
hcloud CFW BatchCreateIpsWhitelist --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
