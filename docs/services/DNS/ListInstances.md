# ListInstances

批量查询DNS解析量统计相关的资源。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`POST /v2.1/batch-query-instances`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dim_name.[N]
    required    array<string>    body    **参数解释：**
    DNS批量查询接口支持查询的维度。
    **约束限制：**
    不涉及。
    **取值范围：**
    - dns_public_zone_id：公网域名ID
    - dns_public_recordset_id：公网记录集ID，需与dns_public_zone_id组合使用
    - dns_private_zone_id：内网域名ID
    - vpc_id：VPC ID，需与dns_private_zone_id组合使用
    **默认取值：**
    不涉及。
  --ids.[N].[N]
    required    array<string>    body    DNS上报资源ID，可包含域名ID、记录集ID、VPC ID。
```

## 请求示例

1. 执行 `hcloud DNS ListInstances --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS ListInstances --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "dim_name": [
      {}
    ],
    "ids": [
      {}
    ]
  }
}
```

```bash
hcloud DNS ListInstances --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  instances.[N].dns_public_zone_id.id
    string    **参数解释：**
    域名ID。
    **取值范围：**
    不涉及。
  instances.[N].dns_public_zone_id.name
    string    **参数解释：**
    域名。
    **取值范围：**
    不涉及。
  instances.[N].dns_public_zone_id.status
    string    **参数解释：**
    域名状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - PENDING_DISABLE：暂停中
    - DISABLE：暂停
    - ERROR：失败
  instances.[N].dns_public_zone_id.region
    string    **参数解释：**
    域名所属的区域。
    **取值范围：**
    不涉及。
  instances.[N].dns_public_zone_id.enterprise_project_id
    string    **参数解释：**
    企业项目ID。
    **取值范围：**
    不涉及。
  instances.[N].dns_public_recordset_id.id
    string    **参数解释：**
    记录集ID。
    **取值范围：**
    不涉及。
  instances.[N].dns_public_recordset_id.name
    string    **参数解释：**
    记录集域名。
    **取值范围：**
    不涉及。
  instances.[N].dns_public_recordset_id.status
    string    **参数解释：**
    记录集状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - PENDING_DISABLE：暂停中
    - DISABLE：暂停
    - ERROR：失败
  instances.[N].dns_public_recordset_id.type
    string    **参数解释：**
    记录集类型。
    **取值范围：**
    - A：将域名解析到指定的IPv4地址。
    - AAAA：将域名解析到指定的IPv6地址。
    - MX：指定域名对应的邮件服务器。
    - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。
    - TXT：用于对域名进行标识和说明。
    - SRV：用于记录某台服务器对外提供了哪些服务。
    - NS：指定域名的权威DNS服务器。
    - SOA：提供域名的基本信息和权威服务器的详细信息。
    - CAA：指定为域名颁发HTTPS证书的授权CA机构，仅支持公网域名解析。
    - PTR：指定IP地址反向解析记录，仅支持内网域名解析。
  instances.[N].dns_private_zone_id.id
    string    **参数解释：**
    域名ID。
    **取值范围：**
    不涉及。
  instances.[N].dns_private_zone_id.name
    string    **参数解释：**
    域名。
    **取值范围：**
    不涉及。
  instances.[N].dns_private_zone_id.status
    string    **参数解释：**
    域名状态。
    **取值范围：**
    - ACTIVE：正常
    - PENDING_CREATE：创建中
    - PENDING_UPDATE：更新中
    - PENDING_DELETE：删除中
    - PENDING_FREEZE：冻结中
    - FREEZE：冻结
    - ILLEGAL：违规冻结
    - POLICE：公安冻结
    - PENDING_DISABLE：暂停中
    - DISABLE：暂停
    - ERROR：失败
  instances.[N].dns_private_zone_id.region
    string    **参数解释：**
    域名所属的区域。
    **取值范围：**
    不涉及。
  instances.[N].dns_private_zone_id.enterprise_project_id
    string    **参数解释：**
    企业项目ID。
    **取值范围：**
    不涉及。
  instances.[N].vpc_id.id
    string    **参数解释：**
    VPC ID。
    **取值范围：**
    不涉及。
  instances.[N].vpc_id.name
    string    **参数解释：**
    VPC名称。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "instances": [
    {
      "dns_public_recordset_id": [
        {
          "id": "9a186e6689ce017c0189cfff487966cb",
          "name": "www.example.com."
        }
      ],
      "dns_public_zone_id": [
        {
          "enterprise_project_id": "0",
          "id": "9a175b9787bcc2710187c5ae33ad2670",
          "name": "example.com.",
          "region": "global"
        }
      ]
    },
    {
      "dns_public_recordset_id": [
        {
          "id": "9a175b9784c34a960184c35e4243000b",
          "name": "www.example.cn."
        }
      ],
      "dns_public_zone_id": [
        {
          "enterprise_project_id": "50b6a13d-4b22-4122-a100-e9915b9c1cff",
          "id": "9a175b9785770684018577afafe900dc",
          "name": "example.cn.",
          "region": "global"
        }
      ]
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
