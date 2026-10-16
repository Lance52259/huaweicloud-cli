# BatchDeleteRecordSetWithLine

批量删除域名下的记录集，当删除的资源不存在时，则默认删除成功。
响应结果中只包含本次实际删除的资源。
支持公网域名和内网域名。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`DELETE /v2.1/zones/{{zone_id}}/recordsets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --zone_id
    required    string    path    **参数解释：**
    域名ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --recordset_ids.[N]
    required    array<string>    body    **参数解释：**
    记录集ID列表。
    **约束限制：**
    最多支持100个。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud DNS BatchDeleteRecordSetWithLine --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DNS BatchDeleteRecordSetWithLine --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "recordset_ids": [
      {}
    ]
  },
  "path": {
    "zone_id": "value"
  }
}
```

```bash
hcloud DNS BatchDeleteRecordSetWithLine --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 202）字段：

```text
  links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  recordsets.[N].id
    string    **参数解释：**
    记录集的ID。
    **取值范围：**
    不涉及。
  recordsets.[N].name
    string    **参数解释：**
    记录集的名称。
    **取值范围：**
    不涉及。
  recordsets.[N].description
    string    **参数解释：**
    记录集的描述信息。
    **取值范围：**
    长度不超过255个字符。
  recordsets.[N].zone_id
    string    **参数解释：**
    托管该记录的域名ID。
    **取值范围：**
    不涉及。
  recordsets.[N].zone_name
    string    **参数解释：**
    托管该记录的域名。
    **取值范围：**
    不涉及。
  recordsets.[N].type
    string    **参数解释：**
    记录类型。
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
  recordsets.[N].ttl
    integer    **参数解释：**
    解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
    **取值范围：**
    1~2147483647。
  recordsets.[N].records.[N]
    array<string>    **参数解释：**
    域名解析后的值。
    **取值范围：**
    不涉及。
  recordsets.[N].created_at
    string    **参数解释：**
    记录集的创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  recordsets.[N].updated_at
    string    **参数解释：**
    记录集的最近一次修改时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  recordsets.[N].status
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
  recordsets.[N].default
    boolean    **参数解释：**
    标识是否由系统默认生成，系统默认生成的记录集不能删除。
    **取值范围：**
    不涉及。
  recordsets.[N].project_id
    string    **参数解释：**
    该记录集所属的项目ID。
    **取值范围：**
    不涉及。
  recordsets.[N].links.self
    string    **参数解释：**
    当前页面的链接。
    **取值范围：**
    不涉及。
  recordsets.[N].links.next
    string    **参数解释：**
    下一页的链接。
    **取值范围：**
    不涉及。
  recordsets.[N].line
    string    **参数解释：**
    解析线路ID。
    **取值范围：**
    不涉及。
  recordsets.[N].weight
    integer    **参数解释：**
    解析记录的权重。
    **取值范围：**
    0~1000。
  recordsets.[N].health_check_id
    string    **参数解释：**
    健康检查ID。
    **取值范围：**
    不涉及。
  recordsets.[N].alias_target.resource_type
    string    **参数解释：**
    资源服务类型，支持别名记录的服务。
    **约束限制：**
    不涉及。
    **取值范围：**
    - cloudsite：企业门户
    - waf：Web应用防火墙
    
    **默认取值：**
    不涉及。
  recordsets.[N].alias_target.resource_domain_name
    string    **参数解释：**
    对应服务下的域名，由各服务提供。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  recordsets.[N].bundle
    string    **参数解释：**
    规格，默认规格，保留字段。
    **取值范围：**
    不涉及。
  metadata.total_count
    integer    **参数解释：**
    满足查询条件的资源总数，不受分页（即limit、offset参数）影响。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "links": {
    "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets"
  },
  "metadata": {
    "total_count": 2
  },
  "recordsets": [
    {
      "created_at": "2016-11-17T11:56:03.439",
      "default": false,
      "id": "2c9eb155587194ec01587224c9f9014a",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014a"
      },
      "name": "example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "1.1.1.1"
      ],
      "set_id": null,
      "status": "PENDING_DELETE",
      "ttl": 300,
      "type": "A",
      "updated_at": "2016-11-17T11:56:06.439",
      "weight": null,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    },
    {
      "created_at": "2016-11-17T11:56:03.439",
      "default": false,
      "id": "2c9eb155587194ec01587224c9f9014c",
      "line": "default_view",
      "links": {
        "self": "https://Endpoint/v2.1/zones/2c9eb155587194ec01587224c9f90149/recordsets/2c9eb155587194ec01587224c9f9014c"
      },
      "name": "1.example.com.",
      "project_id": "e55c6f3dc4e34c9f86353b664ae0e70c",
      "records": [
        "2.2.2.2"
      ],
      "set_id": null,
      "status": "PENDING_DELETE",
      "ttl": 172800,
      "type": "A",
      "updated_at": "2016-11-17T11:56:06.439",
      "weight": null,
      "zone_id": "2c9eb155587194ec01587224c9f90149",
      "zone_name": "example.com."
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
