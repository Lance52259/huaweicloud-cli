# ShowBatchCreateRecordSetsTask

查询批量创建记录集任务，分页返回失败条目。

- 云服务：DNS（DNS）
- 接口版本：v2
- 请求方式：`GET /v2.1/zones/{{zone_id}}/recordsets/batch-create-task`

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
  --error_item_limit
    optional    integer    query    **参数解释：**
    分页查询时配置每页返回的失败条目个数。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~2000。
    **默认取值：**
    2000
  --error_item_offset
    optional    integer    query    **参数解释：**
    分页查询起始偏移量，表示从偏移量的下一个失败条目开始查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~2000。
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud DNS ShowBatchCreateRecordSetsTask --cli-profile=profileName --zone_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  task_id
    string    **参数解释：**
    批量创建记录集任务的ID。
    **取值范围：**
    不涉及。
  status
    string    **参数解释：**
    任务状态。
    **取值范围：**
    - PENDING：处理中
    - DONE：已完成
  created_at
    string    **参数解释：**
    任务的创建时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  updated_at
    string    **参数解释：**
    任务的更新时间。
    格式：yyyy-MM-dd'T'HH:mm:ss.SSS。
    **取值范围：**
    不涉及。
  total_count
    integer    **参数解释：**
    批量创建记录集的总数。
    **取值范围：**
    不涉及。
  success_count
    integer    **参数解释：**
    记录集创建成功的数量。
    **取值范围：**
    不涉及。
  error_count
    integer    **参数解释：**
    记录集创建失败的数量。
    **取值范围：**
    不涉及。
  error_items.[N].name
    string    **参数解释：**
    域名。
    **取值范围：**
    不涉及。
  error_items.[N].type
    string    **参数解释：**
    记录集的类型。
    **取值范围：**
    - A：将域名解析到指定的IPv4地址。
    - AAAA：将域名解析到指定的IPv6地址。
    - MX：指定域名对应的邮件服务器。
    - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。
    - TXT：用于对域名进行标识和说明。
    - SRV：用于记录某台服务器对外提供了哪些服务。
    - NS：指定域名的权威DNS服务器，当前接口仅支持公网域名解析。
    - REDIRECT_URL：显性URL转发，仅支持公网域名解析。
    - FORWARD_URL：隐性URL转发，仅支持公网域名解析。
    - CAA：指定为域名颁发HTTPS证书的授权CA机构，仅支持公网域名解析。
    - PTR：指定IP地址反向解析记录，仅支持内网域名解析。
  error_items.[N].line
    string    **参数解释：**
    解析线路ID。
    **取值范围：**
    不涉及。
  error_items.[N].ttl
    integer    **参数解释：**
    解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。
    **取值范围：**
    1~2147483647。
  error_items.[N].weight
    integer    **参数解释：**
    解析记录的权重。
    **取值范围：**
    0~1000。
  error_items.[N].records.[N]
    array<string>    **参数解释：**
    域名解析后的值。
    **取值范围：**
    不涉及。
  error_items.[N].status
    string    **参数解释：**
    记录集状态。
    **取值范围：**
    - ERROR：失败
  error_items.[N].error_code
    string    **参数解释：**
    错误码。
    **取值范围：**
    不涉及。
  error_items.[N].error_message
    string    **参数解释：**
    错误信息。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2025-06-17T13:09:15.214",
  "error_count": 1,
  "error_items": [
    {
      "error_code": "DNS.0312",
      "error_message": "Duplicate record set exists. (name: www.example.com., type: A, records: 192.168.10.1, 192.168.10.2).",
      "line": "default_view",
      "name": "www.example.com.",
      "records": [
        "192.168.10.1",
        "192.168.10.2"
      ],
      "status": "ERROR",
      "ttl": 300,
      "type": "A",
      "weight": 1
    }
  ],
  "status": "DONE",
  "success_count": 1,
  "task_id": "9a186e66977dd48f01977e021c480cac",
  "total_count": 2,
  "updated_at": "2025-06-17T13:11:26.968"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
